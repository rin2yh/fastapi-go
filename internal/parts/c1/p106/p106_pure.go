//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p105"
	"unsafe"
)

func Fn292(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97589)
	return b
}
func Fn1183(m *base.Module) int32 {
	a := m.M
	var am, b, G, c, p, an, ao, ap, aq, ar, as, H, d, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, I, q, aH, aI, aJ int32
	var aK, aL, aM, J, j, aN, aO, aP, aQ, aR, aS, aT, K, x, aU, aV int32
	var aW, aX, aY, L, r, aZ, a0, a1, a2, a3, a4, N, s, a5, a6, a7 int32
	var a8, a9, ba, O, k, bb, bc, bd, be, bf, bg, bh, P, e, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, Q, l, bu, bv, bw, bx int32
	var by, bz, bA, R, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ, S, y int32
	var bK, bL, bM, bN, T, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var U, z, bY, bZ, b0, b1, b2, V, A, b3, b4, b5, b6, b7, W, B int32
	var b8, b9, ca, cb, cc, X, t, cd, ce, cf, cg, ch, Y, u, ci, cj int32
	var ck, cl, cm, cn, Z, v, co, cp, cq, cr, cs, ct, aa, C, cu, cv int32
	var cw, cx, cy, ab, h, cz, cA, cB, cC, cD, cE, cF, cG, ac, n, cH int32
	var cI, cJ, cK, cL, cM, cN, ad, i, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var ae, o, cW, cX, cY, cZ, c0, c1, c2, af, w, c3, c4, c5, c6, c7 int32
	var c8, ag, ah, ai, E, aj, F, ak, al, D int32
	var c9, da, db, dc int64
	am = m.G0
	b = am - 176
	m.G0 = b
	G = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		D = G
		goto b
	}
	p = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	H = Fn1194(m, b+108, b+112, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	I = Fn1194(m, b+104, b+112, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	J = Fn1194(m, b+100, b+112, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	K = Fn1194(m, b+96, b+112, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = K
	if K == 0 {
		goto a
	}
	x = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	L = Fn1194(m, b+92, b+112, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[36]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	N = Fn1194(m, b+88, b+112, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	O = Fn1194(m, b+84, b+112, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	P = Fn1194(m, b+80, b+112, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53]))) = P
	if P == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	Q = Fn1194(m, b+76, b+112, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = Q
	if Q == 0 {
		goto a
	}
	l = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	R = Fn1194(m, b+72, b+112, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	S = Fn1194(m, b+68, b+112, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	db = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(db, int64(32))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	T = Fn1194(m, b+64, b+112, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83]))) = T
	if T == 0 {
		goto a
	}
	f = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	U = Fn1194(m, b+60, b+112, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = U
	if U == 0 {
		goto a
	}
	z = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	V = Fn1194(m, b+56, b+112, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95]))) = V
	if V == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	W = Fn1194(m, b+52, b+112, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[98]))) = W
	if W == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	X = Fn1194(m, b+48, b+112, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	dc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dc
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	Y = Fn1194(m, b+44, b+112, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	Z = Fn1194(m, b+40, b+112, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	aa = Fn1194(m, b+36, b+112, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	ab = Fn1194(m, b+32, b+112, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[118]))) = ab
	if ab == 0 {
		goto a
	}
	h = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	ac = Fn1194(m, b+28, b+112, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))) = ac
	if ac == 0 {
		goto a
	}
	n = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	ad = Fn1194(m, b+24, b+112, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	ae = Fn1194(m, b+20, b+112, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133]))) = ae
	if ae == 0 {
		goto a
	}
	o = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	af = Fn1194(m, b+16, b+112, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))) = af
	if af == 0 {
		goto a
	}
	w = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141])))
	ag = Fn1194(m, b+12, b+112, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		D = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	E = 0
	if ai == E {
		al = E
		goto c
	}
	D = E
b:
	m.G0 = b + 176
	return D
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		D = G
		goto b
	}
	F = -1
	ak = aj + F
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		D = F
		goto b
	}
	al = F
	goto c
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bg, b, bh, C, D, N, bi, bj, k, w, bk, bl, bm, x, O int32
	var l, q, y, bn, bo, bp, P, Q, R, S, bq, T, br, E, bs, r int32
	var U, V, bt, bu, bv, W, bw, bx, f, X, by, bz, c, Y, Z, d int32
	var aa, bA, z, bB, bC, bD, ab, bE, ac, ad, bF, bG, bH, bI, ae, af int32
	var bJ, ag, ah, bK, ai, bL, aj, bM, ak, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, F, bX, al, am, bY, an, ao, bZ, b0, b1, ap, b2, aq int32
	var ar, b3, b4, as, b5, b6, b7, at, au, b8, av, b9, aw, ca, ax, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, g, ay, az, aA, G, n, aB int32
	var aC, aD, aE, j, aF, aG, aH, aI, h, cl, aJ, cm, aK, cn, co, e int32
	var aL, aM, aN, aO, aP, cp, cq, cr, cs, ct, cu, cv, o, cw, cx, s int32
	var aQ, aR, cy, cz, H, I, aS, aT, aU, aV, t, p, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, A, a5, a6, a7, a8, a9, ba, u, bb, i, B int32
	var bc, bd, v int32
	var cA int64
	var cB, cC, be, J, cD, bf, K, cE float64
	_, _, _, _, _ = bm, bp, bV, cj, ct
	L = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	bh = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	if l3 == L {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 78
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 106951
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+106331, b+48)
	a = m.M
b:
	ba = m.G1
	Fn1193(m, ba+61, 192, ba+2429)
	a = m.M
	v = 0
f:
	m.G0 = b + 112
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		v = i
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		v = i
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = i
	goto f
t:
	i = 0
	goto c
d:
	bb = m.G1
	Fn1193(m, bb+61, u, bb+2429)
	a = m.M
	goto t
M:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto u
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bq = m.G5
	if q != bq {
		goto N
	}
	T = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[145])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[146])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if r == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		h = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	h = r
v:
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[147])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aK == 0 {
		goto P
	}
	cn = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, h, aJ)
	a = m.M
	e = cn
Q:
	if e == 0 {
		A = h
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aO == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP != 0 {
		goto S
	}
R:
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = m.G1
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+71358, b)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a9 = m.G1
	Fn1193(m, a9+61, 196, a9+2429)
	a = m.M
	goto t
T:
	if k == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	q = Fn1235(m, l, 9, 0)
	a = m.M
	if q != 0 {
		goto M
	}
	u = 194
	goto d
r:
	if l2 != 1 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	l = x
	goto l
s:
	bi = m.G1
	bj = Fn1234(m, l3, l1+l2<<2, b+104, b+100, l2, C, bi+78)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj < 0 {
		goto T
	}
	if l2 != 0 {
		l = k
		goto l
	}
	if k != 0 {
		l = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w + 78
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w + 106951
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+106331, b+80)
	a = m.M
	goto b
K:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto s
N:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[27])))
	f = Fn1186(m, bx)
	a = m.M
	if f != 0 {
		goto W
	}
	u = 199
	goto d
O:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto z
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, V, bu)
	a = m.M
	if bv != 0 {
		goto X
	}
	u = 196
	goto d
z:
	W = Fn1199(m, E)
	a = m.M
	if W != 0 {
		h = W
		goto v
	}
	u = 196
	goto d
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
W:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+104, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if c != 0 {
		goto Z
	}
	aD = 201
aa:
	aE = m.G1
	Fn1193(m, aE+61, aD, aE+2429)
	a = m.M
	j = 0
g:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if c == 0 {
		i = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		i = j
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = j
	goto c
Z:
	d = Fn1235(m, l, 9, 0)
	a = m.M
	if d == 0 {
		aD = 202
		goto aa
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G25
	if aa != bA {
		goto ab
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = m.G25
	if z != bB {
		goto ac
	}
	cB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.Env.PyFloat_FromDouble(m, base.F64_sub(cB, cC))
	a = m.M
	g = bC
a:
	if g != 0 {
		n = g
		goto e
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aA = m.G1
	Fn1193(m, aA+61, 202, aA+2429)
	a = m.M
	j = 0
	goto g
e:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		j = n
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		j = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = n
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	n = c
	goto e
ab:
	bW = m.G27
	if aa != bW {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G27
	if F != bX {
		goto ae
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(al) {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(am) {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bY * (1 - am&3)
	if an != 0 {
		goto ag
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ao {
		n = c
		goto e
	}
	G = ao
	goto m
ac:
	bD = m.G27
	if z != bD {
		goto ah
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = bE * (1 - ab&3)
	if ac != 0 {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad < 1073741824 {
		G = ad
		goto m
	}
	n = c
	goto e
ah:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bH&1 == 0 {
		goto n
	}
	bI = m.G25
	ae = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto n
	}
	bJ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = bJ
	goto a
o:
	cD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_sub(cD, J))
	a = m.M
	g = bG
	goto a
ai:
	be = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(be, float64(-1)) != 0 {
		J = be
		goto o
	}
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		goto h
	}
	J = float64(-1)
	goto o
aj:
	J = base.F64_convert_i32_s(ac)
	goto o
n:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if ag == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto i
	}
	bK = m.G39
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if bK != ai {
		g = ai
		goto a
	}
	bL = m.G39
	aj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aj {
		goto i
	}
	bM = m.G39
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak
	if ak != 0 {
		goto i
	}
	bN = m.G39
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 104
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+106731, b+16)
	a = m.M
	goto h
ad:
	ck = m.Env.PyNumber_Subtract(m, c, d)
	a = m.M
	g = ck
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if at == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto j
	}
	b8 = m.G39
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b8 != av {
		g = av
		goto a
	}
	b9 = m.G39
	aw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aw {
		goto j
	}
	ca = m.G39
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ax
	if ax != 0 {
		goto j
	}
	cb = m.G39
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 104
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, cg+106731, b+32)
	a = m.M
	goto h
ae:
	b4 = m.G25
	if F != b4 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(as) {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.F64_convert_i32_s(b5 * (1 - as&3))
E:
	cE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_sub(K, cE))
	a = m.M
	g = b7
	goto a
D:
	b2 = m.G27
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aq == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto p
	}
	b3 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = b3
	goto a
af:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b1&1 == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap < 1073741824 {
		G = ap
		goto m
	}
	n = c
	goto e
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.Env.PyLong_FromSsize_t(m, bZ*(1-al&3)-an)
	a = m.M
	g = b0
	goto a
ak:
	bf = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bf, float64(-1)) != 0 {
		K = bf
		goto E
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		goto h
	}
	K = float64(-1)
	goto E
P:
	co = m.Env.PyObject_GetAttr(m, h, aJ)
	a = m.M
	e = co
	goto Q
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if e == 0 {
		goto k
	}
	goto y
S:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[148])))
	o = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	if o == 0 {
		goto y
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[149])))
	s = m.Env.PyNumber_Add(m, o, cx)
	a = m.M
	if s == 0 {
		A = o
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto G
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G32
	if cy == cz {
		goto al
	}
	t = e
	p = 0
	aW = b + 108
	aX = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	aY = Fn1200(m, t, aW, aX)
	a = m.M
	if p == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	if aY != 0 {
		i = aY
		goto c
	}
	u = 196
	goto d
al:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	t = H
	p = I
	aW = b + 104
	aX = 2
	goto am
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bP, b, bQ, S, T, ao, bR, bS, s, J, bT, bU, bV, K, ap int32
	var e, aq, bW, bX, t, L, bY, bZ, b0, ar, as, at, b1, b2, c, au int32
	var av, aw, ax, ay, b3, az, b4, aA, b5, b6, b7, aB, b8, aC, aD, U int32
	var aE, n, b9, V, u, ca, aF, W, aG, X, aH, cb, v, d, f, aI int32
	var aJ, cc, cd, x, aK, aL, ce, aM, aN, aO, Y, cf, cg, ch, aP, aQ int32
	var aR, aS, aT, aU, aV, ci, aW, cj, Z, aa, ab, w, o, ck, aX, cl int32
	var cm, cn, co, cp, ac, cq, aY, ad, aZ, cr, a0, ae, a1, cs, ct, af int32
	var cu, h, a2, a3, cv, a4, g, a5, i, a6, a7, a8, a9, E, ba, bb int32
	var bc, bd, j, k, l, be, bf, ag, cw, cx, cy, bg, bh, bi, bj, bk int32
	var bl, bm, N, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ah, ai, aj int32
	var bx, y, z, A, B, C, by, O, bz, bA, bB, bC, bD, bE, bF, bG int32
	var p, D, q, F, G, bH, bI, bJ, bK, cz, ak, P, H, cA, al, Q int32
	var am, bL, r, R, bM, bN, bO, I int32
	var cB int64
	_, _ = bV, b0
	an = 0
	bP = m.G0
	b = bP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bQ = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == an {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 12228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 106951
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, L+106331, b)
	a = m.M
b:
	bO = m.G1
	Fn1773(m, bO+12213, 47, bO+1457)
	a = m.M
	I = 0
f:
	m.G0 = b + 64
	return I
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		I = r
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		I = r
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		I = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	I = r
	goto f
A:
	if 1073741823 < al {
		r = Q
		goto c
	}
	bL = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bL
	if bL != 0 {
		r = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	r = Q
	goto c
g:
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	al = cA
	Q = P
	am = H
	goto A
d:
	if q == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cz = m.G1
	Fn1773(m, cz+12213, G, F)
	a = m.M
	ak = 0
	if D == ak {
		r = ak
		goto c
	}
	P = ak
	H = D
	goto g
O:
	b4 = m.G5
	if c != b4 {
		goto P
	}
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[151])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[152])))
	b7 = m.Env.PyObject_SetItem(m, e, b5, b6)
	a = m.M
	if -1 < b7 {
		goto Q
	}
	aB = m.G1
	Fn1773(m, aB+12213, 52, aB+1457)
	a = m.M
	b8 = m.G5
	P = 0
	H = b8
	goto g
B:
	b3 = m.G1
	az = 0
	p = az
	D = az
	q = ay
	F = b3 + 1457
	G = 49
	goto d
R:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
S:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[153])))
	c = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), t)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto D
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c != 0 {
		goto O
	}
	ay = 0
	goto B
T:
	if s == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
k:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	bW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bX = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[154])))
	if t != 0 {
		goto R
	}
	ay = e
	goto B
y:
	if l2 != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	e = K
	goto k
z:
	bR = m.G1
	bS = Fn1813(m, l3, l1+l2<<2, b+56, b+52, l2, S, bR+12228)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS < 0 {
		goto T
	}
	if l2 != 0 {
		e = s
		goto k
	}
	if s != 0 {
		e = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 12228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 106951
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+106331, b+32)
	a = m.M
	goto b
M:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
P:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	V = b9
X:
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	if u == 0 {
		goto Y
	}
	ca = m.G5
	if u != ca {
		goto Z
	}
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aF != 0 {
		V = aF
		goto X
	}
	W = 0
	v = W
	d = W
	f = W
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ab:
	aJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, cd, b+56, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	ce = m.G1
	if x == 0 {
		goto ac
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	aO = 0
	Y = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[151])))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[152])))
	ch = m.Env.PyObject_SetItem(m, e, cf, cg)
	a = m.M
	if aO <= ch {
		goto ad
	}
	ah = Y + 1457
	ai = 61
	aj = aO
G:
	bx = 0
	y = bx
	z = bx
	A = ah
	B = ai
	C = aj
H:
	by = *(*int32)(unsafe.Add(a, uint32(n)+92))
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = v
	if O == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if C == 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = y
	D = c
	q = z
	F = A
	G = B
	goto d
Q:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		r = aC
		goto c
	}
	U = m.G5
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	al = aE
	Q = U
	am = U
	goto A
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
ae:
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
af:
	cb = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	d = X
	f = cb
	goto aa
I:
	bw = 0
	y = bw
	z = bw
	A = ab
	B = aa
	C = Z
	goto H
a:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		P = bt
		H = c
		goto g
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	P = bv
	H = c
	goto g
o:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
ac:
	aV = 57
	ci = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+88))
	cj = m.G56
	Z = 0
	if aW != 0 {
		goto ag
	}
	ah = ci + 1457
	ai = aV
	aj = Z
	goto G
ad:
	if d == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		goto o
	}
	goto a
ag:
	if x != 0 {
		goto ah
	}
	aa = 57
ai:
	if x != 0 {
		goto aj
	}
	ab = ce + 1457
ak:
	w = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	if w == o {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	if aX&67108864 == 0 {
		goto al
	}
	cl = Fn1822(m, w, o)
	a = m.M
	af = cl
J:
	if af == 0 {
		goto I
	}
r:
	cu = m.G1
	Fn1773(m, cu+12213, aa, ab)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(n)+88))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a2
	if h != 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	j = a4
	k = a2
	l = cv
e:
	if l == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ag = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[151])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[157])))
	cy = m.Env.PyObject_SetItem(m, e, cw, cx)
	a = m.M
	if 0 <= cy {
		goto an
	}
	y = h
	z = j
	A = ag + 1457
	B = 59
	C = k
	goto H
ah:
	aa = 0
	goto ai
aj:
	ab = 0
	goto ak
al:
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+84))
	if -1 < cn {
		goto h
	}
	if -1 < aX {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if co&1073741824 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cp&64 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if ac == 0 {
		goto ao
	}
	cq = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 1 <= aY {
		goto ap
	}
	ah = cq + 1457
	ai = aV
	aj = Z
	goto G
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	af = ct
	goto J
ao:
	ae = w
aq:
	if ae == 0 {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a1 != o {
		ae = a1
		goto aq
	}
	goto r
ap:
	ad = ac + 16
	aZ = aY
as:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cr == o {
		goto r
	}
	a0 = aZ + -1
	if a0 != 0 {
		ad = ad + 4
		aZ = a0
		goto as
	}
	goto I
ar:
	cs = m.G23
	af = base.B2i32(o == cs)
	goto J
am:
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
at:
	i = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if i == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = h
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		j = 0
		k = g
		l = E
		goto e
	}
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		j = i
		k = g
		l = E
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		j = i
		k = g
		l = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = g
	l = E
	goto e
L:
	if i != 0 {
		goto aw
	}
	j = 0
	k = g
	l = E
	goto e
an:
	if k == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	if N == 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto w
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bN, b, bO, af, ag, av, ah, bP, bQ, l, J, bR, bS, bT, K int32
	var aw, k, bU, bV, ax, ay, L, bW, bX, bY, az, aA, ai, bZ, N, aj int32
	var h, aB, b0, b1, aC, f, aD, ak, aE, aF, aG, aH, aI, aJ, b2, b3 int32
	var aK, b4, b5, b6, b7, b8, E, b9, ca, cb, cc, al, aL, aM, aN, cd int32
	var ce, cf, c, aO, e, aP, d, aQ, aR, aS, aT, cg, ch, aU, ci, cj int32
	var aV, ck, cl, cm, cn, co, r, cp, am, cq, aW, cr, an, cs, ct, cu int32
	var cv, cw, cx, cy, cz, F, cA, aX, aY, cB, cC, cD, aZ, cE, a0, i int32
	var a1, cF, a2, cG, cH, cI, cJ, O, cK, a3, cL, cM, cN, s, cO, ao int32
	var cP, a4, cQ, ap, cR, cS, cT, cU, cV, cW, cX, cY, G, cZ, a5, a6 int32
	var c0, c1, c2, a7, c3, a8, g, a9, c4, ba, c5, c6, c7, c8, c9, t int32
	var da, aq, db, bb, dc, ar, dd, de, df, dg, dh, di, dj, dk, H, dl int32
	var bc, bd, dm, dn, do, be, dp, bf, j, bg, dq, bh, dr, ds, dt, du int32
	var P, bi, bj, bk, as, bl, dv, dw, dx, dy, bm, bn, bo, bp, bq, br int32
	var u, dz, dA, dB, dC, bs, Q, R, S, at, T, U, V, W, X, Y int32
	var bt, bu, bv, bw, bx, by, bz, bA, v, w, x, y, z, Z, aa, ab int32
	var ac, ad, bB, bC, n, o, p, q, bD, A, B, C, D, bE, bF, bG int32
	var bH, bI, bJ, ae, bK, bL, bM, I int32
	var dD int64
	_, _, _, _, _, _, _, _, _ = bT, bY, b7, cc, cf, cJ, c8, du, dy
	au = 0
	bN = m.G0
	b = bN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	bO = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	if l3 == au {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L + 51852
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L + 106951
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, L+106331, b+112)
	a = m.M
b:
	bM = m.G1
	Fn2591(m, bM+51838, 29, bM+2886)
	a = m.M
	I = 0
f:
	m.G0 = b + 176
	return I
h:
	if B == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ae == 0 {
		I = C
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bK {
		I = C
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL
	if bL != 0 {
		I = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = C
	goto f
a:
	bD = m.G1
	Fn2591(m, bD+51838, p, bD+2886)
	a = m.M
	A = n
	B = o
	C = 0
	D = q
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = m.G13
	if aJ == b2 {
		goto G
	}
	b3 = m.G5
	if f == b3 {
		goto s
	}
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 70117
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aK+28805, b+96)
	a = m.M
H:
	Q = 0
	R = f
	S = 34
l:
	at = 0
	T = at
	U = Q
	V = R
	W = S
	X = at
	Y = at
I:
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		v = T
		w = U
		x = W
		y = X
		z = Y
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		v = T
		w = U
		x = W
		y = X
		z = Y
		goto g
	}
	bv = T
	bw = U
	bx = V
	by = W
	bz = X
	bA = Y
J:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	v = bv
	w = bw
	x = by
	y = bz
	z = bA
g:
	if z == 0 {
		n = v
		o = w
		p = x
		q = y
		goto a
	}
	Z = v
	aa = w
	ab = x
	ac = y
	ad = z
K:
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		n = Z
		o = aa
		p = ab
		q = ac
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	if bC != 0 {
		n = Z
		o = aa
		p = ab
		q = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	n = Z
	o = aa
	p = ab
	q = ac
	goto a
t:
	aI = 0
	n = aI
	o = aI
	p = 34
	q = aH
	goto a
m:
	aB = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	aC = 0
	f = m.Env.PyObject_VectorcallMethod(m, b1, b+168, int32(-2147483646), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto n
	}
	ak = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		aF = ak
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE
L:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if f != 0 {
		goto F
	}
	aH = aC
	goto t
u:
	if 1073741823 < aj {
		h = N
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
	h = N
	goto m
M:
	ai = m.Env.PyObject_Str(m, k)
	a = m.M
	if ai != 0 {
		goto N
	}
	aH = 0
	goto t
O:
	if l == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G33
	if bU != bV {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		h = k
		goto m
	}
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	N = k
	aj = ay
	goto u
q:
	if l2 != 1 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	k = K
	goto o
r:
	ah = 0
	bP = m.G1
	bQ = Fn2694(m, l3, l1+l2<<2, b+168, ah, b+164, l2, af, bP+51852, ah)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bQ < ah {
		goto O
	}
	if l2 != 0 {
		k = l
		goto o
	}
	if l != 0 {
		k = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J + 51852
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J + 106951
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+106331, b+144)
	a = m.M
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ag
	goto r
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	N = ai
	aj = bZ
	goto u
v:
	bs = 0
	v = bo
	w = bs
	x = 34
	y = bs
	z = d
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = g
	A = e
	B = c
	C = P
	D = d
	goto h
s:
	dz = m.G1
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+71133)
	a = m.M
	dC = m.G5
	Q = 0
	R = dC
	S = 34
	goto l
S:
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
T:
	e = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
U:
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
V:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G33
	if aT == cg {
		goto W
	}
	ch = m.G5
	if c != ch {
		as = aT
		goto p
	}
W:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G33
	if aU == ci {
		goto X
	}
	cj = m.G5
	if e != cj {
		as = aU
		goto p
	}
X:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G33
	if aV == ck {
		goto Y
	}
	cl = m.G5
	if d != cl {
		as = aV
		goto p
	}
Y:
	cm = m.G5
	if e == cm {
		goto Z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn != 0 {
		goto aa
	}
Z:
	co = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[161])))
	if r == 0 {
		goto x
	}
	cp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[162])))
	if am == 4 {
		goto ab
	}
	switch am + -128 {
	case 0:
		goto ac
	case 1:
		goto x
	case 2:
		goto ad
	default:
	}
	switch am + -1 {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	}
x:
	cz = m.G0
	F = cz - 16
	m.G0 = F
	cA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[163])))
	if aX != 0 {
		aZ = aX
		goto ag
	}
	aY = 0
	cB = Fn2701(m)
	a = m.M
	if cB < aY {
		a0 = aY
		goto ah
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[163])))
	aZ = cD
ag:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	cE = Fn2583(m, aZ, F+12, -2147483647)
	a = m.M
	a0 = cE
ah:
	m.G0 = F + 16
	i = a0
c:
	if i != 0 {
		goto ai
	}
	n = e
	o = c
	p = 36
	q = d
	goto a
aj:
	al = 0
	aL = 34
	if E < al {
		Q = al
		R = f
		S = aL
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	aM = m.G1
	if E == 1 {
		goto ak
	}
	aN = 29040
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + aN
	cd = m.G34
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aM+55460, b+80)
	a = m.M
	Q = al
	R = f
	S = aL
	goto l
G:
	b8 = m.G5
	if f == b8 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == 3 {
		goto S
	}
	if E < 4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	b9 = m.G1
	ca = m.G34
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, b9+106415, b+64)
	a = m.M
	goto H
ak:
	aN = 106951
	goto al
p:
	bl = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, bl+28805, b+48)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bo = 0
	if c == bo {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	br = 34
	u = 0
	if bq != 0 {
		v = u
		w = u
		x = br
		y = u
		z = d
		goto g
	}
	bv = u
	bw = u
	bx = c
	by = br
	bz = u
	bA = d
	goto J
z:
	T = e
	U = c
	V = bi
	W = bj
	X = d
	Y = bk
	goto I
aa:
	cN = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[161])))
	if s == 0 {
		goto A
	}
	cO = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[162])))
	if ao == 4 {
		goto am
	}
	switch ao + -128 {
	case 0:
		goto an
	case 1:
		goto A
	case 2:
		goto ao
	default:
	}
	switch ao + -1 {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
A:
	cY = m.G0
	G = cY - 16
	m.G0 = G
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[163])))
	if a5 != 0 {
		a7 = a5
		goto ar
	}
	a6 = 0
	c0 = Fn2701(m)
	a = m.M
	if c0 < a6 {
		a8 = a6
		goto as
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[163])))
	a7 = c2
ar:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	c3 = Fn2583(m, a7, G+12, -2147483647)
	a = m.M
	a8 = c3
as:
	m.G0 = G + 16
	g = a8
d:
	if g != 0 {
		goto at
	}
	n = e
	o = c
	p = 37
	q = d
	goto a
ae:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[164])))
	cy = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	i = cy
	goto c
af:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[164])))
	cv = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, 0)
	a = m.M
	i = cv
	goto c
ad:
	an = 0
	cs = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, an, an, an)
	a = m.M
	i = cs
	goto c
ac:
	aW = 0
	cr = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aW)
	a = m.M
	i = cr
	goto c
ab:
	cq = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	i = cq
	goto c
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cF = m.G33
	if a1 == cF {
		goto au
	}
	a2 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, a2+28805, b)
	a = m.M
av:
	bi = i
	bj = 36
	bk = 0
	goto z
aw:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = i
	cK = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < a3 {
		goto ax
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = a3 + 1
ax:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = cM
	A = e
	B = c
	C = O
	D = d
	goto h
au:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto aw
	}
	goto av
ap:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[164])))
	cX = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	g = cX
	goto d
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[164])))
	cU = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, 0)
	a = m.M
	g = cU
	goto d
ao:
	ap = 0
	cR = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, ap, ap, ap)
	a = m.M
	g = cR
	goto d
an:
	a4 = 0
	cQ = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, a4)
	a = m.M
	g = cQ
	goto d
am:
	cP = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	g = cP
	goto d
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = m.G33
	if a9 == c4 {
		goto ay
	}
	ba = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c5
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ba+28805, b+32)
	a = m.M
az:
	Z = e
	aa = c
	ab = 37
	ac = d
	ad = g
	goto K
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dq = m.G33
	if bg == dq {
		goto aB
	}
	bh = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bh+28805, b+16)
	a = m.M
B:
	bi = j
	bj = 37
	bk = g
	goto z
ay:
	c9 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[161])))
	if t == 0 {
		goto C
	}
	da = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[162])))
	if aq == 4 {
		goto aC
	}
	switch aq + -128 {
	case 0:
		goto aD
	case 1:
		goto C
	case 2:
		goto aE
	default:
	}
	switch aq + -1 {
	case 0:
		goto aF
	default:
	case 2:
		goto aG
	}
C:
	dk = m.G0
	H = dk - 16
	m.G0 = H
	dl = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[163])))
	if bc != 0 {
		be = bc
		goto aH
	}
	bd = 0
	dm = Fn2701(m)
	a = m.M
	if dm < bd {
		bf = bd
		goto aI
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[163])))
	be = do
aH:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	dp = Fn2583(m, be, H+12, -2147483647)
	a = m.M
	bf = dp
aI:
	m.G0 = H + 16
	j = bf
e:
	if j != 0 {
		goto aA
	}
	goto az
aF:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[164])))
	dj = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	j = dj
	goto e
aG:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[164])))
	dg = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, df, 0)
	a = m.M
	j = dg
	goto e
aE:
	ar = 0
	dd = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ar, ar, ar)
	a = m.M
	j = dd
	goto e
aD:
	bb = 0
	dc = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, bb, bb)
	a = m.M
	j = dc
	goto e
aC:
	db = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	j = db
	goto e
aB:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto R
	}
	goto B
	goto B
}
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bF, b, bG, S, T, ai, bH, bI, p, J, bJ, bK, bL, K, aj int32
	var x, ak, bM, U, bN, y, al, L, bO, bP, bQ, am, an, ao, bR, bS int32
	var bT, ap, aq, g, ar, bU, V, bV, z, as, at, bW, bX, bY, au, q int32
	var av, bZ, W, b0, A, aw, ax, b1, b2, b3, ay, t, az, b4, X, b5 int32
	var B, aA, aB, b6, b7, b8, aC, N, j, b9, ca, Y, Z, aD, aE, aF int32
	var aG, C, aH, u, aI, c, aJ, aK, aL, aM, aN, aO, cb, cc, cd, ce int32
	var aP, aQ, r, aR, aS, cf, aa, cg, D, aT, aU, ch, ci, cj, aV, h int32
	var ck, cl, ab, ac, aW, aX, aY, aZ, v, E, a0, a1, d, a2, a3, a4 int32
	var a5, cm, cn, co, cp, a6, a7, s, a8, a9, cq, ad, cr, F, ba, bb int32
	var cs, ct, cu, bc, i, cv, cw, ae, af, bd, be, bf, bg, w, G, bh int32
	var bi, k, bj, bk, bl, bm, H, O, P, Q, bn, bo, bp, ag, l, n int32
	var o, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, e, bC, f int32
	var R, bD, bE, I int32
	var cx int64
	_, _ = bL, bQ
	ah = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bG = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == ah {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 5101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 106951
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, L+106331, b)
	a = m.M
c:
	aq = m.G1
	Fn3396(m, aq+5078, 84, aq+2957)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		I = f
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		I = f
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		I = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	I = f
	goto e
a:
	bC = m.G1
	Fn3396(m, bC+5078, e, bC+2957)
	a = m.M
	f = 0
	goto b
f:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[166])))
	V = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[168])))
	bV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bU, V, bV)
	a = m.M
	if z == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		q = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
	q = z
p:
	av = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[166])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[169])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, W, b0)
	a = m.M
	if A == 0 {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		t = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aw + 1
	t = A
q:
	az = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[166])))
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[170])))
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b4, X, b5)
	a = m.M
	if B == 0 {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		N = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
	N = B
r:
	j = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if j == 0 {
		l = N
		n = q
		o = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = m.G32
	if b9 == ca {
		goto T
	}
	C = g
	aH = b + 68
	u = 0
	aI = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = Fn3393(m, C, aH, aI)
	a = m.M
	if u == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if c != 0 {
		goto V
	}
	e = 86
	goto a
W:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bR = m.G20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ao, bS)
	a = m.M
	if bT != 0 {
		goto X
	}
	e = 86
	goto a
Y:
	if p == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
h:
	ak = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[166])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, U, bN)
	a = m.M
	if y == 0 {
		goto W
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		g = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
	g = y
	goto f
n:
	if l2 != 1 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	x = K
	goto h
o:
	bH = m.G1
	bI = Fn3498(m, l3, l1+l2<<2, b+64, b+60, l2, S, bH+5101)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI < 0 {
		goto Y
	}
	if l2 != 0 {
		x = p
		goto h
	}
	if p != 0 {
		x = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 5101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 106951
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, J+106331, b+32)
	a = m.M
	goto c
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto o
u:
	ap = Fn3399(m, U)
	a = m.M
	if ap != 0 {
		g = ap
		goto f
	}
	e = 86
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	e = bA
	goto a
d:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bw = 86
	if l == 0 {
		e = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		e = bw
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	bz = 86
	if by != 0 {
		e = bz
		goto a
	}
	bA = bz
	bB = l
	goto v
x:
	ag = 0
	l = ag
	n = ag
	o = ag
	goto d
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto ab
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, at, bX)
	a = m.M
	if bY == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	au = Fn3399(m, V)
	a = m.M
	if au == 0 {
		goto x
	}
	q = au
	goto p
y:
	bp = 0
	l = bp
	n = q
	o = bp
	goto d
R:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto ac
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, ax, b2)
	a = m.M
	if b3 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ay = Fn3399(m, W)
	a = m.M
	if ay == 0 {
		goto y
	}
	t = ay
	goto q
S:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto z
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aB, b7)
	a = m.M
	if b8 != 0 {
		goto ad
	}
	l = 0
	n = q
	o = t
	goto d
z:
	aC = Fn3399(m, X)
	a = m.M
	if aC != 0 {
		N = aC
		goto r
	}
	l = 0
	n = q
	o = t
	goto d
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
T:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
af:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	C = Y
	aH = b + 64
	u = Z
	aI = 3
	goto U
V:
	cb = m.G26
	if c == cb {
		goto B
	}
	cc = m.G14
	if c == cc {
		goto B
	}
	cd = m.G5
	if c != cd {
		goto ag
	}
B:
	ce = m.G26
	aQ = base.B2i32(c == ce)
ah:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ != 0 {
		goto ai
	}
	if 1073741823 < r {
		goto C
	}
	aR = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aS = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[166])))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[171])))
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cf, aa, cg)
	a = m.M
	if D == 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		h = D
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aT + 1
	h = D
D:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G32
	if ck == cl {
		goto ak
	}
	v = 0
	E = h
	a0 = b + 68
	a1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	d = Fn3393(m, E, a0, a1)
	a = m.M
	if v == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	if d != 0 {
		goto am
	}
	e = 87
	goto a
F:
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		e = P
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		e = P
		goto a
	}
	bA = P
	bB = Q
	goto v
ag:
	aP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto ah
	}
	P = 86
	Q = c
	goto F
l:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = O
	goto b
ai:
	if 1073741823 < r {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r == 0 {
		O = c
		goto l
	}
	f = c
	goto b
aj:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto G
	}
	ch = m.G20
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aU, ci)
	a = m.M
	if cj != 0 {
		goto an
	}
	e = 87
	goto a
G:
	aV = Fn3399(m, aa)
	a = m.M
	if aV != 0 {
		h = aV
		goto D
	}
	e = 87
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + 1
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	v = ac
	E = ab
	a0 = b + 64
	a1 = 2
	goto al
am:
	cm = m.G26
	if d == cm {
		goto I
	}
	cn = m.G14
	if d == cn {
		goto I
	}
	co = m.G5
	if d != co {
		goto aq
	}
I:
	cp = m.G26
	a7 = base.B2i32(d == cp)
ar:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 != 0 {
		goto as
	}
	if 1073741823 < s {
		goto J
	}
	a8 = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	a9 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[166])))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[172])))
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ad, cr)
	a = m.M
	if F == 0 {
		goto at
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		i = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
	i = F
K:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cw = m.G32
	if cv == cw {
		goto au
	}
	w = 0
	G = i
	bh = b + 68
	bi = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	k = Fn3393(m, G, bh, bi)
	a = m.M
	if w == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if k != 0 {
		goto aw
	}
	e = 88
	goto a
aq:
	a6 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto ar
	}
	P = 87
	Q = d
	goto F
as:
	if 1073741823 < s {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	if s == 1073741823 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		O = d
		goto l
	}
	f = d
	goto b
at:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto M
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, bb, ct)
	a = m.M
	if cu != 0 {
		goto ax
	}
	e = 88
	goto a
M:
	bc = Fn3399(m, ad)
	a = m.M
	if bc != 0 {
		i = bc
		goto K
	}
	e = 88
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
au:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
ay:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
az:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	w = af
	G = ae
	bh = b + 64
	bi = 2
	goto av
aw:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		f = k
		goto b
	}
	O = k
	goto l
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bU, b, e, U, V, al, W, am, bV, bW, an, bX, p, ao, q int32
	var ap, bY, aq, bZ, ar, r, as, b0, at, b1, au, s, av, b2, aw, b3 int32
	var ax, t, ay, b4, az, b5, aA, u, aB, b6, aC, b7, aD, v, aE, b8 int32
	var aF, b9, aG, w, ca, X, cb, Y, aH, Z, aI, aJ, cc, x, aK, aa int32
	var aL, cd, aM, ce, aN, ab, aO, cf, aP, cg, aQ, ac, aR, ch, aS, ci int32
	var aT, ad, aU, cj, aV, ck, aW, ae, aX, cl, aY, cm, aZ, af, a0, cn int32
	var a1, co, a2, y, cp, cq, cr, f, g, h, i, j, k, l, cs, a3 int32
	var ct, ag, cu, a4, cv, cw, c, ah, a5, ai, cx, d, a6, cy, cz, a7 int32
	var a8, a9, ba, bb, bc, bd, aj, be, bf, bg, bh, n, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, F, bu int32
	var bv, G, bw, bx, H, by, bz, bA, I, cA, cB, cC, J, bB, bC, K int32
	var bD, bE, L, bF, bG, N, bH, bI, O, bJ, bK, P, bL, bM, Q, bN int32
	var bO, R, bP, bQ, S, bR, bS, bT, o int32
	var T, cD, cE, cF, cG, cH int64
	_, _ = cr, cC
	ak = 0
	bU = m.G0
	b = bU - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	e = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == ak {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 59512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29040
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, y+106331, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if N == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if S == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	bT = m.G1
	Fn3552(m, bT+59482, 193, bT+3459)
	a = m.M
	o = 0
d:
	m.G0 = b + 160
	return o
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 59512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29040
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+106331, b+32)
	a = m.M
	goto e
b:
	cs = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[179])))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a4 == 0 {
		goto E
	}
	cv = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, ag, a3)
	a = m.M
	c = cv
F:
	if c == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		ai = ah
		goto G
	}
	a5 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ai = a5
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cx = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[180])))
	if d == 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
I:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[181])))
	a7 = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), d)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if a7 == 0 {
		goto a
	}
	n = a7
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if E == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if F == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto t
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if G == 0 {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	H = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if H == 0 {
		o = n
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		o = n
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = n
	goto d
v:
	if l2 != 2 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ != 0 {
		aa = aJ
		goto M
	}
	cc = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[178])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	aa = x
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aL != 0 {
		ab = aL
		goto O
	}
	cd = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aM {
		goto P
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM + 1
P:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	ab = aN
O:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO != 0 {
		ac = aO
		goto Q
	}
	cf = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aP {
		goto R
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aP + 1
R:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	ac = aQ
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aR != 0 {
		ad = aR
		goto S
	}
	ch = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aS {
		goto T
	}
	ci = m.G26
	*(*int32)(unsafe.Add(a, uint32(ci))) = aS + 1
T:
	aT = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	ad = aT
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU != 0 {
		ae = aU
		goto U
	}
	cj = m.G14
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aV {
		goto V
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV + 1
V:
	aW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	ae = aW
U:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX != 0 {
		af = aX
		goto W
	}
	cl = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aY {
		goto X
	}
	cm = m.G14
	*(*int32)(unsafe.Add(a, uint32(cm))) = aY + 1
X:
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	af = aZ
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a0 != 0 {
		f = ab
		g = aa
		h = ac
		i = ad
		j = ae
		k = af
		l = a0
		goto b
	}
	cn = m.G14
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a1 {
		goto Y
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = a1 + 1
Y:
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	f = ab
	g = aa
	h = ac
	i = ad
	j = ae
	k = af
	l = a2
	goto b
w:
	bV = m.G1
	bW = Fn3650(m, l3, l1+l2<<2, b+64, b+112, l2, U, bV+59512)
	a = m.M
	if bW < 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an != 0 {
		q = an
		goto Z
	}
	bX = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[178])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	q = p
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap != 0 {
		r = ap
		goto ab
	}
	bY = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aq {
		goto ac
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	r = ar
ab:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 0 {
		s = as
		goto ad
	}
	b0 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto ae
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
ae:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	s = au
ad:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		t = av
		goto af
	}
	b2 = m.G26
	aw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aw {
		goto ag
	}
	b3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b3))) = aw + 1
ag:
	ax = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	t = ax
af:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		u = ay
		goto ah
	}
	b4 = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < az {
		goto ai
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = az + 1
ai:
	aA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	u = aA
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB != 0 {
		v = aB
		goto aj
	}
	b6 = m.G14
	aC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aC {
		goto ak
	}
	b7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC + 1
ak:
	aD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	v = aD
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE != 0 {
		w = aE
		goto al
	}
	b8 = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aF {
		goto am
	}
	b9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b9))) = aF + 1
am:
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aG
	w = aG
al:
	if 1 < uint32(l2) {
		f = r
		g = q
		h = s
		i = t
		j = u
		k = v
		l = w
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if ca == 0 {
		bA = l2
		goto y
	}
	X = l2 + 1
	if X == 2 {
		f = r
		g = q
		h = s
		i = t
		j = u
		k = v
		l = w
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+112+X<<2)))
	if cb == 0 {
		bA = X
		goto y
	}
	f = r
	g = q
	h = s
	i = t
	j = u
	k = v
	l = w
	goto b
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	goto w
C:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	goto x
E:
	cw = m.Env.PyObject_GetAttr(m, ag, a3)
	a = m.M
	c = cw
	goto F
a:
	bh = m.G1
	Fn3552(m, bh+59482, 207, bh+3459)
	a = m.M
	n = 0
	goto J
H:
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		bf = aj
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto a
	}
	bf = be
ap:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, bN, b, e, bO, bP, ao, Q, bQ, bR, bS, bT, ap, R, bU, aq int32
	var bV, bW, j, ar, z, bX, as, bY, at, bZ, b0, h, E, au, b1, av int32
	var b2, aw, S, b3, b4, T, ax, b5, b6, b7, b8, ay, az, k, aA, aB int32
	var aC, aD, b9, ca, F, aE, aF, U, aG, aH, aI, cb, G, aJ, cc, cd int32
	var ce, cf, aK, cg, aL, ch, ci, t, cj, aM, V, aN, aO, ck, H, aP int32
	var cl, cm, cn, co, aQ, cp, aR, cq, cr, q, I, cs, ct, cu, cv, aS int32
	var aT, W, aU, cw, cx, aV, X, aW, aX, aY, cy, Y, cz, A, aZ, a0 int32
	var cA, cB, cC, a1, f, cD, J, cE, a2, cF, a3, cG, cH, g, a4, Z int32
	var cI, a5, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, K, a6, a7 int32
	var cU, cV, i, aa, a8, a9, cW, L, cX, ba, cY, bb, cZ, c0, ab, c1 int32
	var N, c2, bc, c3, bd, c4, c5, r, c6, c7, ac, ad, be, bf, bg, bh int32
	var bi, s, u, bj, c8, c9, da, db, v, bk, bl, bm, bn, bo, bp, ae int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, af, ag, ah, O, ai, bz, bA int32
	var bB, aj, ak, bC, dc, dd, de, l, n, o, p, bD, bE, B, C, D int32
	var w, x, y, bF, bG, d, c, P, bH, bI, bJ, bK, al, df, bL, am int32
	var bM int32
	_, _, _ = ce, cn, de
	an = 0
	bN = m.G0
	b = bN - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bO != 0 {
		bM = an
		goto G
	}
	bP = m.G5
	if l2 == bP {
		goto H
	}
	ao = 1170
	Q = 0
	if l2 == Q {
		d = ao
		c = Q
		goto a
	}
	bQ = m.G1
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+67988)
	a = m.M
	d = ao
	c = Q
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	al = 0
	df = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if df == al {
		am = al
		goto l
	}
	bL = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, bL+52831, d, bL+1634)
	a = m.M
	am = al
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	bM = am
G:
	m.G0 = b + 80
	return bM
H:
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[182])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto I
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, R, ap)
	a = m.M
	j = bV
J:
	ar = 1171
	z = 0
	if j == z {
		W = z
		goto h
	}
	bX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[183])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if at == 0 {
		goto K
	}
	bZ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, j, as)
	a = m.M
	h = bZ
L:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto M
	}
	if 1073741823 < E {
		goto m
	}
	au = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[184])))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+64))
	if aw == 0 {
		goto N
	}
	S = 1171
	b3 = m.G1
	b4 = m.Env.Py_EnterRecursiveCall(m, b3+14034)
	a = m.M
	if b4 == 0 {
		goto O
	}
	w = h
	x = S
	y = 0
c:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		d = x
		c = y
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		d = x
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	c = y
	goto a
I:
	bW = m.Env.PyObject_GetAttr(m, R, ap)
	a = m.M
	j = bW
	goto J
d:
	if B == 0 {
		d = C
		c = D
		goto a
	}
	w = B
	x = C
	y = D
	goto c
b:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		B = l
		C = n
		D = o
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		B = l
		C = n
		D = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = l
	C = n
	D = o
	goto d
i:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 59139
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, bC+67398, b+32)
	a = m.M
	l = aj
	n = ak
	o = 0
	p = f
	goto b
n:
	bB = 0
	l = bB
	n = a4
	o = bB
	p = f
	goto b
o:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if ai == 0 {
		B = af
		C = ag
		D = ah
		goto d
	}
	l = af
	n = ag
	o = ah
	p = ai
	goto b
q:
	if aU == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = Fn3997(m, cw, cx)
	a = m.M
	if aV != 0 {
		goto P
	}
	d = 1175
	c = I
	goto a
h:
	d = 1171
	c = W
	goto a
K:
	b0 = m.Env.PyObject_GetAttr(m, j, as)
	a = m.M
	h = b0
	goto L
M:
	if 1073741823 < E {
		d = ar
		c = z
		goto a
	}
	aT = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		d = ar
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = z
	goto h
r:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
Q:
	aD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	F = 0
	aE = m.Env.PyObject_VectorcallMethod(m, ca, b+48, int32(-2147483646), F)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto j
	}
	U = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		aH = U
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG
R:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if aE == 0 {
		W = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aE
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if G != 0 {
		goto S
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 59139
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aJ+67398, b)
	a = m.M
	d = 1172
	c = F
	goto a
N:
	ay = 0
	az = m.Env.PyObject_Call(m, h, av, ay)
	a = m.M
	if az != 0 {
		k = az
		goto r
	}
	w = h
	x = 1171
	y = ay
	goto c
O:
	T = 0
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, h, av, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		k = ax
		goto r
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 != 0 {
		w = h
		x = S
		y = T
		goto c
	}
	b6 = m.G1
	b7 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+53150)
	a = m.M
	w = h
	x = S
	y = T
	goto c
S:
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[187])))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aL == 0 {
		goto T
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, G, aK)
	a = m.M
	t = ch
U:
	if t != 0 {
		goto V
	}
	d = 1172
	c = F
	goto a
T:
	ci = m.Env.PyObject_GetAttr(m, G, aK)
	a = m.M
	t = ci
	goto U
V:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = Fn3997(m, cj, t)
	a = m.M
	if aM == 0 {
		V = 0
		af = V
		ag = 1172
		ah = V
		O = t
		ai = V
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aM
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if H == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 59139
		cl = m.G17
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aP+67398, b+16)
		a = m.M
		d = 1173
		c = 0
		goto a
	}
	co = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[188])))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aR == 0 {
		goto W
	}
	cq = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, H, aQ)
	a = m.M
	q = cq
X:
	I = 0
	if q != 0 {
		goto Y
	}
	d = 1173
	c = I
	goto a
W:
	cr = m.Env.PyObject_GetAttr(m, H, aQ)
	a = m.M
	q = cr
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	cs = m.G26
	if q == cs {
		goto u
	}
	ct = m.G14
	if q == ct {
		goto u
	}
	cu = m.G5
	if q != cu {
		goto Z
	}
u:
	cv = m.G26
	aU = base.B2i32(q == cv)
	goto q
Z:
	aS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aS {
		aU = aS
		goto q
	}
	d = 1174
	c = 0
	goto a
e:
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[189])))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[190])))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cy, Y, cz)
	a = m.M
	if A == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		f = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
	f = A
v:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if J != 0 {
		goto ab
	}
	aj = 0
	ak = 1178
	goto i
P:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
aa:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto w
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a0, cB)
	a = m.M
	if cC != 0 {
		goto ac
	}
	d = 1176
	c = I
	goto a
w:
	a1 = Fn3814(m, Y)
	a = m.M
	if a1 != 0 {
		f = a1
		goto v
	}
	d = 1176
	c = I
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	cE = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[191])))
	cF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a3 == 0 {
		goto ad
	}
	cG = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, J, a2)
	a = m.M
	g = cG
ae:
	a4 = 1178
	if g == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G33
	if Z != cI {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[192])))
	i = Fn3998(m, b+76, cV)
	a = m.M
	if i == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if L != 0 {
		goto ai
	}
	aj = i
	ak = 1180
	goto i
ad:
	cH = m.Env.PyObject_GetAttr(m, J, a2)
	a = m.M
	g = cH
	goto ae
af:
	cJ = m.G27
	if Z != cJ {
		goto aj
	}
	cK = m.G27
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	K = cM
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K != 0 {
		goto ah
	}
	l = g
	n = a4
	o = 0
	p = f
	goto b
aj:
	cN = m.G25
	if Z == cN {
		cO = m.G25
		cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
		cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		K = cQ
		goto z
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[193])))
	cT = m.Env.PyObject_Format(m, g, cS)
	a = m.M
	K = cT
	goto z
ai:
	cX = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[194])))
	cY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bb == 0 {
		goto ak
	}
	cZ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, L, ba)
	a = m.M
	ab = cZ
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		goto am
	}
	l = i
	n = 1180
	o = 0
	p = f
	goto b
ak:
	c0 = m.Env.PyObject_GetAttr(m, L, ba)
	a = m.M
	ab = c0
	goto al
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if N == 0 {
		aj = i
		ak = 1181
		goto i
	}
	c2 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[195])))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bd == 0 {
		goto an
	}
	c4 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, N, bc)
	a = m.M
	r = c4
ao:
	if r != 0 {
		goto ap
	}
	l = i
	n = 1181
	o = 0
	p = f
	goto b
an:
	c5 = m.Env.PyObject_GetAttr(m, N, bc)
	a = m.M
	r = c5
	goto ao
ap:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = m.G32
	if c6 == c7 {
		goto aq
	}
	bi = b + 48 | 4
	s = 0
	u = f
	bj = -2147483648
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	da = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	db = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[196])))
	if v == 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bk + 1
at:
	bl = m.Env.PyObject_Vectorcall(m, u, bi, bj, v)
	a = m.M
	if s == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bl != 0 {
		am = bl
		goto l
	}
	d = 1176
	c = 0
	goto a
aq:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf + 1
av:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bi = b + 48
	s = ad
	u = ac
	bj = 1
	goto ar
as:
	by = 1176
	if s == 0 {
		l = i
		n = by
		o = r
		p = u
		goto b
	}
	af = i
	ag = by
	ah = r
	O = s
	ai = u
	goto o
}
func Fn5706(m *base.Module) int32 {
	a := m.M
	var S, b, u, f, o, T, U, V, W, X, v, p, Y, Z, aa, ab int32
	var ac, w, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, x, ao int32
	var ap, aq, ar, y, h, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, z, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, A int32
	var i, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, B, l, bi int32
	var bj, bk, bl, bm, bn, bo, C, n, bp, bq, br, bs, bt, bu, D, k int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, E, c, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl, cm, cn, co, cp, G, H, cq, cr int32
	var cs, ct, I, q, cu, cv, cw, cx, cy, J, j, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, K, d, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, L int32
	var N, O, s, P, t, Q, R, r int32
	var dn, do int64
	S = m.G0
	b = S - 288
	m.G0 = b
	u = -1
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		r = u
		goto b
	}
	o = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	v = Fn5721(m, b+60, b+64, V, W, X, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202]))) = v
	if v == 0 {
		goto a
	}
	p = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	w = Fn5721(m, b+56, b+64, aa, ab, ac, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	y = Fn5721(m, b+52, b+64, ap, aq, ar, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	z = Fn5721(m, b+48, b+64, aF, aG, aH, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	A = Fn5721(m, b+44, b+64, a4, a3, a2, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	dn = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	B = Fn5721(m, b+40, b+64, bf, bg, bh, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	C = Fn5721(m, b+36, b+64, bm, bn, bo, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	D = Fn5721(m, b+32, b+64, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	E = Fn5721(m, b+28, b+64, bD, bE, bF, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	do = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = do
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct
	I = Fn5721(m, b+24, b+64, cs, cr, cq, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[328])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[329])))
	J = Fn5721(m, b+20, b+64, cw, cx, cy, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[330]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	K = Fn5721(m, b+16, b+64, cJ, cK, cL, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	L = Fn5721(m, b+12, b+64, dl, dk, dj, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		r = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	s = 0
	if O == s {
		R = s
		goto c
	}
	r = s
b:
	m.G0 = b + 288
	return r
c:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		r = u
		goto b
	}
	t = -1
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		r = t
		goto b
	}
	R = t
	goto c
}
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, u, bL, K, L, ak, N, al, O, am, P, an, Q, ao, R int32
	var ap, S, bM, bN, aq, bO, ar, bP, as, n, at, bQ, au, bR, av, o int32
	var aw, bS, ax, bT, ay, p, bU, T, bV, U, bW, i, v, az, aA, w int32
	var aB, aC, aD, x, aE, V, W, X, Y, aF, Z, aG, aa, aH, bX, aI int32
	var bY, aJ, ab, bZ, aK, b0, aL, ac, b1, aM, b2, aN, q, b3, aO, aP int32
	var b4, b5, b6, e, j, k, r, s, d, f, b7, b8, b9, aQ, aR, aS int32
	var y, ad, ca, cb, cc, aT, aU, cd, ce, c, aV, aW, ae, aX, af, cf int32
	var g, aY, cg, ch, z, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, ci int32
	var cj, A, a9, ba, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, bk, ah int32
	var l, bl, bm, h, bn, bo, bp, bq, br, bs, B, bt, bu, C, bv, bw int32
	var ai, D, ck, cl, cm, E, bx, by, F, bz, bA, G, bB, bC, H, bD int32
	var bE, I, bF, bG, J, bH, bI, bJ, t int32
	var aj, cn, co, cp int64
	_, _, _ = b3, b6, cm
	bK = m.G0
	b = bK - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	u = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 62242
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	b3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto L
	}
	aO = q + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 3 {
		goto N
	}
	aP = 6
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, q+106331, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bJ = m.G1
	Fn6255(m, bJ+62216, 3063, bJ+2714)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 62242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29040
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, D+106331, b+32)
	a = m.M
	goto e
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto P
	}
	b7 = m.G1
	b8 = m.G6
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+52997)
	a = m.M
b:
	bk = m.G1
	Fn6255(m, bk+62216, 3071, bk+2714)
	a = m.M
	ah = 0
	if d == ah {
		h = ah
		goto l
	}
	l = ah
m:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		h = l
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		h = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
l:
	if s == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		t = h
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		t = h
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		t = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = h
	goto d
q:
	i = 0
	switch l2 + -3 {
	case 0:
		V = i
		W = i
		X = i
		goto y
	case 1:
		aC = i
		aD = i
		goto z
	case 2:
		aA = i
		goto A
	case 3:
		goto Q
	default:
		goto K
	}
r:
	S = 0
	bM = m.G1
	bN = Fn6687(m, l3, l1+l2<<2, b+64, S, b+96, l2, K, bM+62242, S)
	a = m.M
	if bN < S {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq != 0 {
		n = aq
		goto R
	}
	bO = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ar {
		goto S
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ar + 1
S:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	n = as
R:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		o = at
		goto T
	}
	bQ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < au {
		goto U
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = au + 1
U:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	o = av
T:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		p = aw
		goto V
	}
	bS = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto W
	}
	bT = m.G26
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
W:
	ay = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	p = ay
V:
	if 2 < uint32(l2) {
		e = n
		j = o
		k = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU != 0 {
		goto X
	}
	ai = l2
	goto k
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto v
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	goto w
X:
	T = l2 + 1
	if T == 3 {
		e = n
		j = o
		k = p
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bV == 0 {
		ai = T
		goto k
	}
	U = l2 + 2
	if U == 3 {
		e = n
		j = o
		k = p
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bW == 0 {
		ai = U
		goto k
	}
	e = n
	j = o
	k = p
	goto a
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if V != 0 {
		ab = V
		goto ah
	}
	bX = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aI {
		goto ai
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aI + 1
ai:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	ab = aJ
ah:
	if W != 0 {
		ac = W
		goto aj
	}
	bZ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aK {
		goto ak
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aK + 1
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	ac = aL
aj:
	if X != 0 {
		e = ab
		j = ac
		k = X
		goto a
	}
	b1 = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aM {
		goto al
	}
	b2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
al:
	aN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	e = ab
	j = ac
	k = aN
	goto a
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	V = x
	W = aC
	X = aD
	goto y
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aC = w
	aD = aA
	goto z
Q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	aA = v
	goto A
L:
	aO = q + 8377
	goto M
N:
	aP = 3
	goto O
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aR = b + 68
	aS = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[372])))
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[373])))
	if ad != ca {
		goto aq
	}
	aT = 24
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(y+aT)))
	if aU == 0 {
		goto B
	}
	cd = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aR, -2147483646, 0)
	a = m.M
	c = cd
as:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if c == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		af = ae
		goto at
	}
	aX = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	af = aX
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cf = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[374])))
	if g == 0 {
		goto au
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
av:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[375])))
	z = m.Env.PyObject_VectorcallMethod(m, ch, b+64, int32(-2147483645), g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if z == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aw:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	A = m.Env.PyObject_VectorcallMethod(m, cj, b+64, int32(-2147483647), a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if A != 0 {
		goto ax
	}
	bb = m.G1
	Fn6255(m, bb+62216, 3078, bb+2714)
	a = m.M
	l = 0
	goto m
B:
	ce = m.Env.PyObject_VectorcallDict(m, y, aR, int32(-2147483646), int32(0))
	a = m.M
	c = ce
	goto as
aq:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cb&8 == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aT = cc
	goto ar
au:
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		bi = ag
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh
ay:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		l = be
		goto m
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	l = bg
	goto m
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aQ, b, aR, q, r, v, s, aS, aT, g, k, aU, aV, aW, l int32
	var w, e, d, f, x, aX, aY, aZ, n, a0, a1, a2, y, z, A, B int32
	var C, a3, a4, a5, D, E, a6, a7, a8, F, G, a9, ba, bb, H, I int32
	var bc, bd, be, J, K, bf, bg, bh, L, N, bi, bj, bk, O, P, bl int32
	var bm, bn, Q, R, bo, bp, bq, S, T, br, bs, bt, U, V, bu, bv int32
	var bw, W, X, bx, by, bz, Y, Z, bA, bB, bC, aa, ab, bD, bE, bF int32
	var ac, ad, bG, bH, bI, ae, af, bJ, bK, bL, ag, ah, bM, bN, bO, ai int32
	var aj, bP, bQ, bR, ak, al, bS, bT, bU, am, an, bV, bW, bX, ao, ap int32
	var bY, bZ, b0, aq, ar, b1, b2, b3, as, at, b4, b5, b6, au, av, b7 int32
	var b8, b9, aw, ax, ca, cb, cc, ay, az, cd, ce, cf, aA, aB, cg, ch int32
	var ci, cj, h, aC, ck, cl, o, aD, aE, aF, aG, aH, aI, aJ, aK, c int32
	var aL, aM, j, aN, cm, t, p, aO, aP, i int32
	var cn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aW, aZ, a2, a5, a8, bb, be, bh, bk, bn, bq, bt, bw, bz, bC, bF
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bL, bO, bR, bU, bX, b0, b3, b6, b9, cc, cf, ci
	u = 0
	aQ = m.G0
	b = aQ - 608
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = u
	aR = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cn
	if l3 == u {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+448))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = n + 38207
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = n + 106951
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+106331, b+432)
	a = m.M
b:
	aP = m.G1
	Fn6255(m, aP+38030, 3569, aP+2714)
	a = m.M
	i = 0
c:
	m.G0 = b + 608
	return i
h:
	if 1073741823 < t {
		i = p
		goto c
	}
	aO = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		i = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = p
	goto c
d:
	aN = m.G1
	Fn6255(m, aN+38030, j, aN+2714)
	a = m.M
	if e != 0 {
		goto n
	}
	i = 0
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 56936
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, C+67398, b+16)
	a = m.M
	c = 3571
a:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		j = c
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = c
	goto d
r:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if f != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59139
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, x+67398, b)
	a = m.M
	j = 3570
	goto d
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = l
	e = l
	goto e
g:
	s = 0
	aS = m.G1
	aT = Fn6687(m, l3, l1+l2<<2, b+496, s, b+492, l2, q, aS+38207, s)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if aT < s {
		goto r
	}
	if l2 != 0 {
		e = g
		goto e
	}
	if g != 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+480))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k + 38207
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k + 106951
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, k+106331, b+464)
	a = m.M
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 53700
		a6 = m.G17
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
		a8 = m.Env.PyErr_Format(m, a7, E+67398, b+32)
		a = m.M
		c = 3573
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 73343
		a9 = m.G17
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = m.Env.PyErr_Format(m, ba, G+67398, b+48)
		a = m.M
		c = 3574
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if H == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 23336
		bc = m.G17
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		be = m.Env.PyErr_Format(m, bd, I+67398, b+64)
		a = m.M
		c = 3575
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 26908
		bf = m.G17
		bg = *(*int32)(unsafe.Add(a, uint32(bf)))
		bh = m.Env.PyErr_Format(m, bg, K+67398, b+80)
		a = m.M
		c = 3576
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if L == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = N + 659
		bi = m.G17
		bj = *(*int32)(unsafe.Add(a, uint32(bi)))
		bk = m.Env.PyErr_Format(m, bj, N+67398, b+96)
		a = m.M
		c = 3577
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if O == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = P + 47866
		bl = m.G17
		bm = *(*int32)(unsafe.Add(a, uint32(bl)))
		bn = m.Env.PyErr_Format(m, bm, P+67398, b+112)
		a = m.M
		c = 3578
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if Q == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = R + 47857
		bo = m.G17
		bp = *(*int32)(unsafe.Add(a, uint32(bo)))
		bq = m.Env.PyErr_Format(m, bp, R+67398, b+128)
		a = m.M
		c = 3579
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if S == 0 {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = T + 25150
		br = m.G17
		bs = *(*int32)(unsafe.Add(a, uint32(br)))
		bt = m.Env.PyErr_Format(m, bs, T+67398, b+144)
		a = m.M
		c = 3580
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = V + 76991
		bu = m.G17
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		bw = m.Env.PyErr_Format(m, bv, V+67398, b+160)
		a = m.M
		c = 3581
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if W == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = X + 27611
		bx = m.G17
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		bz = m.Env.PyErr_Format(m, by, X+67398, b+176)
		a = m.M
		c = 3582
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if Y == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z + 76243
		bA = m.G17
		bB = *(*int32)(unsafe.Add(a, uint32(bA)))
		bC = m.Env.PyErr_Format(m, bB, Z+67398, b+192)
		a = m.M
		c = 3583
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if aa == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = ab + 72588
		bD = m.G17
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, ab+67398, b+208)
		a = m.M
		c = 3584
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if ac == 0 {
		ad = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = ad + 72515
		bG = m.G17
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, ad+67398, b+224)
		a = m.M
		c = 3585
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ae == 0 {
		af = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = af + 28449
		bJ = m.G17
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, af+67398, b+240)
		a = m.M
		c = 3586
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ag == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = ah + 12627
		bM = m.G17
		bN = *(*int32)(unsafe.Add(a, uint32(bM)))
		bO = m.Env.PyErr_Format(m, bN, ah+67398, b+256)
		a = m.M
		c = 3587
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ai == 0 {
		aj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = aj + 17553
		bP = m.G17
		bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
		bR = m.Env.PyErr_Format(m, bQ, aj+67398, b+272)
		a = m.M
		c = 3588
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ak == 0 {
		al = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = al + 67643
		bS = m.G17
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, al+67398, b+288)
		a = m.M
		c = 3589
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am == 0 {
		an = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = an + 80740
		bV = m.G17
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, an+67398, b+304)
		a = m.M
		c = 3590
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ao == 0 {
		ap = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = ap + 18636
		bY = m.G17
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
		b0 = m.Env.PyErr_Format(m, bZ, ap+67398, b+320)
		a = m.M
		c = 3591
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aq == 0 {
		ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = ar + 69896
		b1 = m.G17
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
		b3 = m.Env.PyErr_Format(m, b2, ar+67398, b+336)
		a = m.M
		c = 3592
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = at + 22396
		b4 = m.G17
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
		b6 = m.Env.PyErr_Format(m, b5, at+67398, b+352)
		a = m.M
		c = 3593
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if au == 0 {
		av = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = av + 80624
		b7 = m.G17
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, av+67398, b+368)
		a = m.M
		c = 3594
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw == 0 {
		ax = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = ax + 48548
		ca = m.G17
		cb = *(*int32)(unsafe.Add(a, uint32(ca)))
		cc = m.Env.PyErr_Format(m, cb, ax+67398, b+384)
		a = m.M
		c = 3595
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay == 0 {
		az = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = az + 59287
		cd = m.G17
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		cf = m.Env.PyErr_Format(m, ce, az+67398, b+400)
		a = m.M
		c = 3596
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aA == 0 {
		aB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = aB + 17735
		cg = m.G17
		ch = *(*int32)(unsafe.Add(a, uint32(cg)))
		ci = m.Env.PyErr_Format(m, ch, aB+67398, b+416)
		a = m.M
		c = 3597
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f
	cj = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[378])))
	if h == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
v:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[379])))
	o = m.Env.PyObject_VectorcallMethod(m, cl, b+496, int32(-2147483645), h)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if o != 0 {
		goto w
	}
	j = 3570
	goto d
u:
	c = 3570
	goto a
w:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aJ <= 1073741823) {
		i = e
		goto c
	}
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	t = aK
	p = e
	goto h
n:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	t = cm
	p = 0
	goto h
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bH, b, L, N, O, aa, bI, bJ, ab, bK, ac, bL, ad, P, ae int32
	var bM, af, bN, ag, Q, ah, bO, ai, bP, aj, R, ak, bQ, al, bR, am int32
	var S, bS, t, bT, bU, bV, u, an, ao, T, ap, bW, n, bX, aq, bY int32
	var ar, bZ, b0, b1, as, b2, at, U, V, e, v, w, au, c, b3, W int32
	var b4, q, av, x, b5, b6, b7, y, aw, ax, z, ay, az, A, aA, aB int32
	var B, aC, aD, aE, aF, b8, b9, ca, aG, i, cb, cc, X, Y, aH, aI int32
	var aJ, aK, o, g, aL, aM, aN, cd, k, aO, l, aP, aQ, aR, aS, aT int32
	var aU, ce, aV, cf, aW, cg, ch, aX, aY, aZ, ci, cj, ck, cl, a0, a1 int32
	var a2, a3, a4, cm, a5, cn, a6, co, cp, j, cq, a7, cr, a8, cs, ct int32
	var h, a9, ba, r, f, cu, bb, cv, bc, cw, cx, bd, be, bf, cy, bg int32
	var cz, bh, cA, cB, bi, cC, bj, cD, bk, cE, cF, bl, bm, bn, bo, C int32
	var D, bp, bq, E, F, br, bs, bt, bu, d, bv, p, G, bw, bx, H int32
	var by, bz, I, bA, bB, J, bC, bD, K, bE, bF, s int32
	var bG, cG, cH, cI int64
	_, _ = bV, b7
	Z = 0
	bH = m.G0
	b = bH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	L = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == Z {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 106951
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, x+106331, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aE = m.G1
	Fn7155(m, aE+86647, 142, aE+2472)
	a = m.M
	s = 0
d:
	m.G0 = b + 128
	return s
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		s = p
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		s = p
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		s = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	s = p
	goto d
a:
	bv = m.G1
	Fn7155(m, bv+86647, d, bv+2472)
	a = m.M
	p = 0
	goto j
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G32
	if cb == cc {
		goto J
	}
	o = i
	g = 0
	aL = b + 68
	aM = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aN = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[384])))
	if k == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
M:
	l = m.Env.PyObject_Vectorcall(m, o, aL, aM, k)
	a = m.M
	if g == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if l != 0 {
		goto N
	}
	d = 194
	goto a
O:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto w
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aF, b9)
	a = m.M
	if ca != 0 {
		goto P
	}
	d = 194
	goto a
q:
	au = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[385])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[386])))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b3, W, b4)
	a = m.M
	if q == 0 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		i = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
	i = q
	goto o
s:
	if l2 != 1 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	bW = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bW)))
	if n < 1073741824 {
		goto R
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
S:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
x:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	b1 = m.G26
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < as {
		goto T
	}
	b2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b2))) = as + 1
T:
	at = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	U = m.G5
	V = U
	e = U
	v = U
	w = at
	goto q
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
t:
	bI = m.G1
	bJ = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, N, bI+86808)
	a = m.M
	if bJ < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab != 0 {
		P = ab
		goto U
	}
	bK = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ac {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac + 1
V:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	P = ad
U:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae != 0 {
		Q = ae
		goto W
	}
	bM = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < af {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = af + 1
X:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	Q = ag
W:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		R = ah
		goto Y
	}
	bO = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ai {
		goto Z
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai + 1
Z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	R = aj
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		S = ak
		goto aa
	}
	bQ = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < al {
		goto ab
	}
	bR = m.G26
	*(*int32)(unsafe.Add(a, uint32(bR))) = al + 1
ab:
	am = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	S = am
aa:
	if l2 != 0 {
		V = R
		e = P
		v = Q
		w = S
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bS != 0 {
		V = R
		e = P
		v = Q
		w = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, t+106331, b+32)
	a = m.M
	goto e
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto t
ad:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if 1073741821 < n {
		goto x
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n + 3
	goto x
R:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if n != 1073741823 {
		goto ad
	}
	goto S
w:
	aG = Fn7158(m, W)
	a = m.M
	if aG != 0 {
		i = aG
		goto o
	}
	d = 194
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
J:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aI + 1
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	o = X
	g = Y
	aL = b + 64
	aM = 1
	goto K
z:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	d = bt
	goto a
A:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		d = E
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		d = E
		goto a
	}
	bt = E
	bu = F
	goto z
B:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		d = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		d = C
		goto a
	}
	bt = C
	bu = D
	goto z
C:
	if a3 == 0 {
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a4 + 1
	f = e
b:
	cu = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[387])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if bc == 0 {
		goto ah
	}
	cw = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, f)
	a = m.M
	bd = cw
ai:
	if 0 <= bd {
		goto aj
	}
	E = 195
	F = f
	goto A
L:
	if g == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = 194
	D = o
	goto B
N:
	ce = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[388])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aW == 0 {
		goto ak
	}
	cg = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, l)
	a = m.M
	aX = cg
al:
	if 0 <= aX {
		goto am
	}
	E = 194
	F = l
	goto A
ak:
	ch = m.Env.PyObject_SetAttr(m, c, aV, l)
	a = m.M
	aX = ch
	goto al
am:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ci = m.G26
	if e == ci {
		goto E
	}
	cj = m.G14
	if e == cj {
		goto E
	}
	ck = m.G5
	if e != ck {
		goto an
	}
E:
	cl = m.G26
	a3 = base.B2i32(e == cl)
	goto C
an:
	a0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a0 {
		a3 = a0
		goto C
	}
	d = 195
	goto a
ag:
	cm = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[389])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a6 == 0 {
		goto ao
	}
	co = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = co
ap:
	if j != 0 {
		goto aq
	}
	d = 195
	goto a
ao:
	cp = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = cp
	goto ap
aq:
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[390])))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a8 == 0 {
		goto ar
	}
	cs = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, j, a7)
	a = m.M
	h = cs
as:
	if h != 0 {
		goto at
	}
	C = 195
	D = j
	goto B
ar:
	ct = m.Env.PyObject_GetAttr(m, j, a7)
	a = m.M
	h = ct
	goto as
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = h
	goto b
ah:
	cx = m.Env.PyObject_SetAttr(m, c, bb, f)
	a = m.M
	bd = cx
	goto ai
aj:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cy = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[391])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bh == 0 {
		goto au
	}
	cA = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, v)
	a = m.M
	bi = cA
av:
	if 0 <= bi {
		goto aw
	}
	d = 196
	goto a
au:
	cB = m.Env.PyObject_SetAttr(m, c, bg, v)
	a = m.M
	bi = cB
	goto av
aw:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[392])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+76))
	if bk == 0 {
		goto ax
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, w)
	a = m.M
	bl = cE
ay:
	if 0 <= bl {
		goto az
	}
	d = 197
	goto a
ax:
	cF = m.Env.PyObject_SetAttr(m, c, bj, w)
	a = m.M
	bl = cF
	goto ay
az:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		p = bm
		goto j
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	p = bo
	goto j
}
func Fn7282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bG, b, P, Q, R, ab, bH, bI, ac, bJ, ad, bK, ae, S, af int32
	var bL, ag, bM, ah, T, ai, bN, aj, bO, ak, U, al, bP, am, bQ, an int32
	var V, bR, w, bS, bT, bU, x, ao, ap, W, aq, bV, n, bW, ar, bX int32
	var as, bY, bZ, b0, at, b1, au, X, y, d, z, A, av, c, b2, Y int32
	var b3, p, aw, B, b4, b5, b6, C, ax, ay, D, az, aA, E, aB, aC int32
	var F, aD, aE, aF, aG, b7, b8, b9, aH, g, ca, cb, G, j, aI, aJ int32
	var aK, aL, cc, aM, Z, cd, aN, k, q, r, aO, aP, aQ, l, aR, aS int32
	var aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, aZ, a0, a1, ci, cj, ck int32
	var cl, a2, a3, a4, a5, a6, cm, a7, cn, a8, co, cp, i, cq, a9, cr int32
	var ba, cs, ct, h, bb, bc, s, e, cu, bd, cv, be, cw, cx, bf, bg int32
	var bh, cy, bi, cz, bj, cA, cB, bk, bl, bm, bn, t, u, bo, bp, H int32
	var I, bq, br, bs, bt, f, bu, o, J, bv, bw, K, bx, by, L, bz int32
	var bA, N, bB, bC, O, bD, bE, v int32
	var bF, cC, cD, cE int64
	_, _ = bU, b6
	aa = 0
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	P = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	if l3 == aa {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 106951
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+106331, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aF = m.G1
	Fn7155(m, aF+84289, 256, aF+2472)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		v = o
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		v = o
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		v = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	v = o
	goto d
a:
	bu = m.G1
	Fn7155(m, bu+84289, f, bu+2472)
	a = m.M
	o = 0
	goto j
o:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cb = m.G32
	if ca != cb {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
L:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[396])))
	if aM == 0 {
		goto M
	}
	k = aM
	q = G
	r = j
	aO = b + 64
	aP = 1
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
O:
	l = m.Env.PyObject_Vectorcall(m, q, aO, aP, k)
	a = m.M
	if r == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if l != 0 {
		goto P
	}
	f = 301
	goto a
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	b7 = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aG, b8)
	a = m.M
	if b9 != 0 {
		goto R
	}
	f = 301
	goto a
q:
	av = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[385])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[397])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if p == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		g = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
	g = p
	goto o
s:
	if l2 != 1 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bV = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	if n < 1073741824 {
		goto T
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
U:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
y:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	b0 = m.G26
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto V
	}
	b1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
V:
	au = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	X = m.G5
	y = X
	d = X
	z = X
	A = au
	goto q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
t:
	bH = m.G1
	bI = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bH+86808)
	a = m.M
	if bI < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac != 0 {
		S = ac
		goto W
	}
	bJ = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ad {
		goto X
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	S = ae
W:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af != 0 {
		T = af
		goto Y
	}
	bL = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ag {
		goto Z
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ag + 1
Z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	T = ah
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		U = ai
		goto aa
	}
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto ab
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
ab:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	U = ak
aa:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		V = al
		goto ac
	}
	bP = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < am {
		goto ad
	}
	bQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am + 1
ad:
	an = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	V = an
ac:
	if l2 != 0 {
		y = S
		d = T
		z = U
		A = V
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR != 0 {
		y = S
		d = T
		z = U
		A = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, w+106331, b+32)
	a = m.M
	goto e
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto t
af:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if 1073741821 < n {
		goto y
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = n + 3
	goto y
T:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	if n != 1073741823 {
		goto af
	}
	goto U
x:
	aH = Fn7158(m, Y)
	a = m.M
	if aH != 0 {
		g = aH
		goto o
	}
	f = 301
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
z:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	f = bs
	goto a
A:
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		f = H
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		f = H
		goto a
	}
	bs = H
	bt = I
	goto z
r:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		f = t
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		f = t
		goto a
	}
	bs = t
	bt = u
	goto z
B:
	if a5 == 0 {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
	e = d
b:
	cu = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[387])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if be == 0 {
		goto ah
	}
	cw = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, e)
	a = m.M
	bf = cw
ai:
	if 0 <= bf {
		goto aj
	}
	H = 302
	I = e
	goto A
ak:
	t = 301
	u = g
	goto r
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	t = 301
	u = G
	goto r
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cd = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[396])))
	if aN == Z {
		goto ak
	}
	k = aN
	q = g
	r = Z
	aO = b + 68
	aP = -2147483648
	goto N
P:
	ce = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[388])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aY == 0 {
		goto al
	}
	cg = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cg
am:
	if 0 <= aZ {
		goto an
	}
	H = 301
	I = l
	goto A
al:
	ch = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = ch
	goto am
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ci = m.G26
	if d == ci {
		goto E
	}
	cj = m.G14
	if d == cj {
		goto E
	}
	ck = m.G5
	if d != ck {
		goto ao
	}
E:
	cl = m.G26
	a5 = base.B2i32(d == cl)
	goto B
ao:
	a2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a2 {
		a5 = a2
		goto B
	}
	f = 302
	goto a
ag:
	cm = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[389])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a8 == 0 {
		goto ap
	}
	co = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	i = co
aq:
	if i != 0 {
		goto ar
	}
	f = 302
	goto a
ap:
	cp = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	i = cp
	goto aq
ar:
	cq = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[390])))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if ba == 0 {
		goto as
	}
	cs = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, i, a9)
	a = m.M
	h = cs
at:
	if h != 0 {
		goto au
	}
	t = 302
	u = i
	goto r
as:
	ct = m.Env.PyObject_GetAttr(m, i, a9)
	a = m.M
	h = ct
	goto at
au:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	if s == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
ah:
	cx = m.Env.PyObject_SetAttr(m, c, bd, e)
	a = m.M
	bf = cx
	goto ai
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cy = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[392])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bj == 0 {
		goto av
	}
	cA = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, A)
	a = m.M
	bk = cA
aw:
	if 0 <= bk {
		goto ax
	}
	f = 303
	goto a
av:
	cB = m.Env.PyObject_SetAttr(m, c, bi, A)
	a = m.M
	bk = cB
	goto aw
ax:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		o = bl
		goto j
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	o = bn
	goto j
}
func Fn7423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, bL, b, u, O, P, ao, Q, ap, R, aq, S, ar, T, as, U int32
	var at, V, au, bM, bN, av, bO, v, aw, i, ax, bP, ay, bQ, az, j int32
	var aA, bR, aB, bS, aC, k, bT, W, bU, X, bV, Y, bW, Z, w, aD int32
	var aE, x, aF, aG, aH, y, aI, aa, ab, ac, ad, aJ, ae, aK, af, aL int32
	var ag, aM, bX, z, aN, ah, bY, aO, bZ, aP, ai, b0, aQ, b1, aR, o int32
	var b2, aS, aT, b3, b4, b5, e, d, f, p, q, r, s, g, b6, b7 int32
	var b8, aU, aV, aW, A, aj, b9, ca, cb, aX, aY, cc, cd, c, aZ, a0 int32
	var ak, a1, al, ce, h, a2, cf, cg, B, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, am, be, bf, bg, bh, l, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, C, bs, bt, D, bu, bv, E, F, ch, ci, cj, G int32
	var bw, bx, H, by, bz, I, bA, bB, J, bC, bD, K, bE, bF, L, bG int32
	var bH, N, bI, bJ, bK, t int32
	var an, ck, cl, cm, cn int64
	_, _, _ = b2, b5, cj
	n = 0
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	u = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == n {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	b2 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto M
	}
	aS = o + 7696
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 4 {
		goto O
	}
	aT = 7
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, o+106331, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bK = m.G1
	Fn7312(m, bK+83173, 226, bK+3488)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, F+106331, b+32)
	a = m.M
	goto f
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto Q
	}
	b6 = m.G1
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+52997)
	a = m.M
b:
	bh = m.G1
	Fn7312(m, bh+83173, 320, bh+3488)
	a = m.M
	l = 0
z:
	if s == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if D == 0 {
		t = l
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		t = l
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		t = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = l
	goto d
r:
	Z = 0
	switch l2 + -4 {
	case 0:
		aa = n
		ab = Z
		ac = Z
		goto B
	case 1:
		aG = Z
		aH = n
		goto C
	case 2:
		aE = n
		goto D
	case 3:
		goto R
	default:
		goto L
	}
s:
	bM = m.G1
	bN = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, O, bM+86808)
	a = m.M
	if bN < 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		i = av
		goto S
	}
	bO = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[402])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	i = v
S:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax != 0 {
		j = ax
		goto U
	}
	bP = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ay {
		goto V
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay + 1
V:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	j = az
U:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA != 0 {
		k = aA
		goto W
	}
	bR = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aB {
		goto X
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aB + 1
X:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	k = aC
W:
	if 3 < uint32(l2) {
		e = k
		d = i
		f = j
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT != 0 {
		goto Y
	}
	E = l2
	goto e
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	goto s
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto t
v:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto u
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto v
x:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto w
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto x
K:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto y
Y:
	W = l2 + 1
	if W == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bU == 0 {
		E = W
		goto e
	}
	X = l2 + 2
	if X == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+X<<2)))
	if bV == 0 {
		E = X
		goto e
	}
	Y = l2 + 3
	if Y == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bW == 0 {
		E = Y
		goto e
	}
	e = k
	d = i
	f = j
	goto a
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ab != 0 {
		ah = ab
		goto ak
	}
	bX = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[402])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aN + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	ah = z
ak:
	if ac != 0 {
		ai = ac
		goto am
	}
	bY = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aO {
		goto an
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aO + 1
an:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	ai = aP
am:
	if aa != 0 {
		e = aa
		d = ah
		f = ai
		goto a
	}
	b0 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aQ {
		goto ao
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	e = aR
	d = ah
	f = ai
	goto a
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aa = aH
	ab = y
	ac = aG
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	aG = x
	aH = aE
	goto C
R:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	aE = w
	goto D
M:
	aS = o + 8377
	goto N
O:
	aT = 4
	goto P
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aV = b + 68
	aW = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[403])))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[404])))
	if aj != b9 {
		goto at
	}
	aX = 24
au:
	aY = *(*int32)(unsafe.Add(a, uint32(A+aX)))
	if aY == 0 {
		goto E
	}
	cc = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aV, -2147483646, 0)
	a = m.M
	c = cc
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if c == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		al = ak
		goto aw
	}
	a1 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	al = a1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[405])))
	if h == 0 {
		goto ax
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a2 + 1
ay:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[406])))
	B = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483647), h)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if B == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		l = bb
		goto z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	l = bd
	goto z
E:
	cd = m.Env.PyObject_VectorcallDict(m, A, aV, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto av
at:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if ca&8 == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aX = cb
	goto au
ax:
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		bf = am
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto b
	}
	bf = be
az:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn9100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, b, D, T, bB, bC, bD, U, V, s, W, c, E, X, bE, bF int32
	var bG, Y, bH, e, bI, bJ, bK, I, J, Z, aa, ab, ac, B, ad, t int32
	var ae, bL, u, af, ag, ah, ai, F, aj, bM, bN, bO, ak, bP, f, bQ int32
	var bR, bS, K, L, al, am, an, ao, C, v, ap, aq, bT, d, ar, as int32
	var at, au, av, aw, bU, bV, bW, g, ax, bX, bY, bZ, ay, b0, b1, w int32
	var N, az, aA, aB, aC, b2, b3, b4, aD, b5, aE, aF, h, aG, b6, b7 int32
	var b8, aH, b9, ca, x, O, aI, aJ, aK, cb, cc, cd, ce, cf, cg, ch int32
	var ci, aL, cj, ck, cl, P, aM, aN, aO, aP, aQ, aR, cm, cn, co, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, cp, y, Q, G, a0, a1, cq, a2, cr int32
	var cs, ct, i, R, cu, a3, cv, cw, a4, cx, cy, cz, cA, a5, l, a6 int32
	var a7, a8, a9, S, ba, cB, cC, cD, cE, cF, cG, cH, cI, bb, bc, bd int32
	var be, bf, bg, bh, z, A, bi, n, H, bj, bk, bl, j, k, bm, o int32
	var p, bn, bo, bp, bq, br, q, bs, bt, bu, bv, r int32
	var cJ, cK, bw, bx, cL, cM, by, bz int64
	var cN, cO float64
	_, _, _, _, _, _, _, _, _ = bG, bO, bW, bZ, b8, cl, co, ct, cD
	bA = m.G0
	b = bA - 160
	m.G0 = b
	if l2 == 0 {
		goto q
	}
	D = 0
	T = m.Env.PyDict_Size(m, l2)
	a = m.M
	if T < D {
		r = D
		goto c
	}
	if T == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if bC&4 != 0 {
		goto B
	}
	bD = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if bD == 0 {
		r = D
		goto c
	}
B:
	U = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if U == 0 {
		r = D
		goto c
	}
	s = U
C:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
D:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if E != 0 {
		goto E
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 3895
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, X+67398, b)
	a = m.M
F:
	br = m.G1
	Fn8845(m, br+41576, 638, br+1770)
	a = m.M
G:
	q = 0
g:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		r = q
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = q
c:
	m.G0 = b + 160
	return r
q:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		s = V
		goto C
	}
	r = 0
	goto c
E:
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		e = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e = bH
H:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bI == 0 {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G32
	if bJ == bK {
		goto J
	}
	B = e
	ad = -2147483645
	t = 0
	ae = b + 144 | 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	bL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bL
	u = Fn8833(m, B, ae, ad)
	a = m.M
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if u == 0 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F != 0 {
		goto L
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 13204
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aj+67398, b+32)
	a = m.M
M:
	j = 639
	k = 0
a:
	bm = m.G1
	Fn8845(m, bm+41576, j, bm+1770)
	a = m.M
	o = 0
	p = k
i:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if p == 0 {
		q = o
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		q = o
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		q = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto g
d:
	j = 641
	k = d
	goto a
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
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
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
N:
	o = d
	p = d
	goto i
e:
	bi = m.G1
	Fn8845(m, bi+41576, z, bi+1770)
	a = m.M
	o = 0
	p = A
	goto i
u:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	z = bg
	A = bh
	goto e
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	if G == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cq != 0 {
		goto O
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 48494
	cr = m.G17
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a2+67398, b+96)
	a = m.M
	j = 644
	k = d
	goto a
f:
	if y != 0 {
		Q = y
		goto k
	}
	j = 643
	k = d
	goto a
P:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aJ != 0 {
		goto Q
	}
	aZ = aY
R:
	cp = m.Env.PyLong_FromLong(m, aZ+1)
	a = m.M
	y = cp
	goto f
S:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA != 0 {
		goto T
	}
	aW = aV
U:
	aX = m.Env.PyLong_FromLong(m, aW+1)
	a = m.M
	if aX == 0 {
		goto d
	}
	n = aX
	goto b
I:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 77291
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, aR+67398, b+16)
	a = m.M
	if e == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aU = m.G1
	Fn8845(m, aU+41576, 638, aU+1770)
	a = m.M
	goto G
J:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	B = I
	ad = 4
	t = J
	ae = b + 144
	goto K
X:
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 53356
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, aL+67398, b+48)
	a = m.M
	P = 0
	aM = 639
	if f == P {
		z = aM
		A = P
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		z = aM
		A = P
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	aP = 0
	aQ = 639
	if aO != 0 {
		z = aQ
		A = aP
		goto e
	}
	bf = f
	bg = aQ
	bh = aP
	goto u
Y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if av != 0 {
		goto Z
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw + 53356
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, aw+67398, b+64)
	a = m.M
	j = 640
	k = d
	goto a
L:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		f = F
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = bP
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bQ == 0 {
		goto X
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = m.G32
	if bR == bS {
		goto ab
	}
	C = f
	v = 0
	ap = b + 148
	aq = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	bT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	d = Fn8833(m, C, ap, aq)
	a = m.M
	if v == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d != 0 {
		goto Y
	}
	goto M
ab:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ad:
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ae:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	C = K
	v = L
	ap = b + 144
	aq = 3
	goto ac
Z:
	if d == av {
		goto af
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if g != 0 {
		goto ag
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax + 17747
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, ax+67398, b+128)
	a = m.M
	goto d
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 24859
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+67398, b+80)
	a = m.M
	j = 643
	k = d
	goto a
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G27
	b1 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[407])))
	if ay != b0 {
		goto ai
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if N&1 == 0 {
		goto aj
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		n = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
	n = w
	goto b
ai:
	b5 = m.G25
	if ay != b5 {
		goto ak
	}
	cN = *(*float64)(unsafe.Add(a, uint32(g)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_add(cN, float64(1)))
	a = m.M
	if aE == 0 {
		goto d
	}
	n = aE
	goto b
aj:
	aA = N & 2
	aB = int32(uint32(N) >> 3)
	if aB == 1 {
		goto S
	}
	if aB != 2 {
		goto al
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bw = cJ<<30 | cK
	if aA != 0 {
		goto am
	}
	bx = bw
an:
	aC = m.Env.PyLong_FromLongLong(m, bx+1)
	a = m.M
	if aC == 0 {
		goto d
	}
	n = aC
	goto b
al:
	b2 = m.G27
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, g, w)
	a = m.M
	if aD == 0 {
		goto d
	}
	n = aD
	goto b
am:
	bx = 0 - bw
	goto an
ak:
	aF = m.Env.PyNumber_InPlaceAdd(m, g, w)
	a = m.M
	if aF == 0 {
		goto d
	}
	n = aF
	goto b
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G27
	ca = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[407])))
	if aH != b9 {
		goto ao
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if O&1 == 0 {
		goto ap
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		Q = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	Q = x
	goto k
ao:
	cg = m.G25
	if aH != cg {
		goto aq
	}
	cO = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ch = m.Env.PyFloat_FromDouble(m, base.F64_add(cO, float64(1)))
	a = m.M
	y = ch
	goto f
ap:
	aJ = O & 2
	aK = int32(uint32(O) >> 3)
	if aK == 1 {
		goto P
	}
	if aK != 2 {
		goto ar
	}
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	by = cL<<30 | cM
	if aJ != 0 {
		goto as
	}
	bz = by
at:
	cb = m.Env.PyLong_FromLongLong(m, bz+1)
	a = m.M
	y = cb
	goto f
ar:
	cc = m.G27
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, h, x)
	a = m.M
	y = cf
	goto f
as:
	bz = 0 - by
	goto at
aq:
	ci = m.Env.PyNumber_InPlaceAdd(m, h, x)
	a = m.M
	y = ci
	goto f
T:
	aW = 0 - aV
	goto U
Q:
	aZ = 0 - aY
	goto R
O:
	i = m.Env.PyDict_Copy(m, s)
	a = m.M
	if i == 0 {
		j = 644
		k = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a3 == 0 {
		goto au
	}
	cv = m.G1
	cw = m.Env.Py_EnterRecursiveCall(m, cv+14034)
	a = m.M
	if cw != 0 {
		goto o
	}
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, R, l1, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		l = a4
		goto y
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx != 0 {
		goto o
	}
	cy = m.G1
	cz = m.G24
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+53150)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		z = 644
		A = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	be = 644
	if bd != 0 {
		z = be
		A = d
		goto e
	}
	bf = i
	bg = be
	bh = d
	goto u
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S != 0 {
		goto av
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba + 71862
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, ba+67398, b+112)
	a = m.M
p:
	j = 645
	k = l
	goto a
au:
	a5 = m.Env.PyObject_Call(m, R, l1, i)
	a = m.M
	if a5 == 0 {
		goto o
	}
	l = a5
	goto y
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 1
ax:
	o = l
	p = l
	goto i
av:
	cE = m.G5
	if S == cE {
		cF = m.G1
		cG = m.G16
		cH = *(*int32)(unsafe.Add(a, uint32(cG)))
		m.Env.PyErr_SetString(m, cH, cF+70985)
		a = m.M
		goto p
	}
	cI = m.Env.PyDict_SetItem(m, S, u, l)
	a = m.M
	if 0 <= cI {
		goto aw
	}
	goto p
	goto p
}
func Fn10208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ag, bF, z, ah, J, ai, K, aj, L, bG, bH, N, ak, O int32
	var al, A, bI, bJ, bK, P, bL, bM, am, Q, R, an, bN, ao, ap, S int32
	var p, q, bO, bP, bQ, bR, aq, i, e, ar, as, at, bS, bT, j, au int32
	var av, bU, bV, aw, ax, bW, bX, bY, ay, bZ, az, aA, T, b0, U, aB int32
	var b1, b2, aC, V, aD, b3, b4, aE, aF, aG, aH, aI, d, b5, aJ, b6 int32
	var aK, b7, b8, k, aL, aM, b9, ca, c, aN, W, aO, aP, aQ, cb, aR int32
	var cc, aS, cd, ce, l, B, aT, aU, r, n, s, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, cf, a4, cg, a5, ch, ci, a6, C, a7, cj, ck, cl int32
	var cm, a8, a9, ba, bb, X, cn, co, o, cp, cq, Y, Z, bc, bd, be int32
	var bf, aa, u, bg, bh, cr, cs, v, bi, bj, ab, bk, bl, bm, bn, ac int32
	var ad, f, g, h, bo, t, ae, af, bp, bq, br, bs, D, w, bt, bu int32
	var E, bv, bw, F, bx, by, x, G, ct, cu, cv, H, bz, bA, I, bB int32
	var bC, bD, y int32
	var cw int64
	var cx float64
	_, _ = bK, cv
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	cw = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto m
	}
	ah = l1 + l2<<2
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 77854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106331, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bD = m.G1
	Fn10013(m, bD+77829, 750, bD+1036)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 77854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29040
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, G+106331, b+32)
	a = m.M
	goto c
H:
	x = p + 2
	goto b
I:
	x = p + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
J:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
K:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto L
	}
	bU = m.G5
	if j == bU {
		goto p
	}
	bV = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[411])))
	if e == aw {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G27
	if ax != bW {
		goto M
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = bX & 1
q:
	if T == 0 {
		goto N
	}
p:
	b0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[412])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[412])))
	aC = b2
O:
	t = 0
	ae = aC
	af = e
r:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if t == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	D = af
	w = ae
P:
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		y = w
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		y = w
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		y = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = w
	goto e
u:
	am = (2 - l2) & 3
	if am == 0 {
		S = l2
		goto Q
	}
	Q = l2
	R = b + 72 + l2<<2
	an = am
R:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if bN == 0 {
		x = Q
		goto b
	}
	ao = Q + 1
	ap = an + -1
	if ap != 0 {
		Q = ao
		R = R + 4
		an = ap
		goto R
	}
	S = ao
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = S
	q = b + 72 + S<<2
S:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO == 0 {
		x = p
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bP != 0 {
		goto T
	}
	x = p + 1
	goto b
E:
	P = 0
	bL = m.G1
	bM = Fn10114(m, l3, ah, b+56, P, b+72, l2, z, bL+77854, P)
	a = m.M
	if bM < P {
		goto c
	}
	goto u
m:
	if l2 != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto f
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = 0
	bG = m.G1
	bH = Fn10114(m, l3, ah, b+56, L, b+72, l2, z, bG+77854, L)
	a = m.M
	if bH < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bQ == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bR == 0 {
		goto I
	}
	aq = p + 4
	if aq != 2 {
		p = aq
		q = q + 16
		goto S
	}
	goto f
a:
	bo = m.G1
	Fn10013(m, bo+77829, h, bo+1036)
	a = m.M
	t = f
	ae = 0
	af = g
	goto r
N:
	V = 0
	aD = 756
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[411])))
	aE = Fn10152(m, b4, e)
	a = m.M
	if V <= aE {
		goto Y
	}
	f = V
	g = e
	h = aD
	goto a
L:
	aA = m.G1
	Fn10013(m, aA+77829, 753, aA+1036)
	a = m.M
	D = e
	w = 0
	goto P
M:
	bY = m.G25
	if ax == bY {
		cx = *(*float64)(unsafe.Add(a, uint32(e)+8))
		T = base.F64_eq(cx, float64(0))
		goto q
	}
	ay = 0
	bZ = m.Env.PyObject_RichCompare(m, e, aw, int32(2))
	a = m.M
	az = Fn10133(m, bZ)
	a = m.M
	if ay <= az {
		T = az
		goto q
	}
	f = ay
	g = e
	h = 754
	goto a
Y:
	if aE == 0 {
		goto v
	}
	aF = Fn10183(m, e, j)
	a = m.M
	if 0 <= aF {
		goto Z
	}
	f = 0
	g = e
	h = aD
	goto a
g:
	b5 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[413])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aK == 0 {
		goto aa
	}
	b7 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	k = b7
ab:
	aL = 758
	if k == 0 {
		f = V
		g = d
		h = aL
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto k
	}
	W = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		aP = W
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO
ad:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if c != 0 {
		goto ae
	}
	f = 0
	g = d
	h = aL
	goto a
v:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		d = j
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		d = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = j
	goto g
Z:
	if aF == 0 {
		goto v
	}
	d = e
	goto g
aa:
	b8 = m.Env.PyObject_GetAttr(m, i, aJ)
	a = m.M
	k = b8
	goto ab
ae:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[415])))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto ag
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	l = cd
ah:
	B = 759
	if l == 0 {
		f = c
		g = d
		h = B
		goto a
	}
	aT = 0
	aU = m.Env.PyObject_Size(m, c)
	a = m.M
	if aU == -1 {
		s = aT
		goto w
	}
	r = m.Env.PyLong_FromSsize_t(m, aU)
	a = m.M
	if r == 0 {
		s = aT
		goto w
	}
	n = Fn10168(m, l, r, 1)
	a = m.M
	if n != 0 {
		goto ai
	}
	s = r
w:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if s == 0 {
		f = c
		g = d
		h = B
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		f = c
		g = d
		h = B
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	aZ = 759
	if aY == 0 {
		ac = aZ
		ad = s
		goto l
	}
	f = c
	g = d
	h = aZ
	goto a
ag:
	ce = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	l = ce
	goto ah
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = c
	g = d
	h = ac
	goto a
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	cf = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[415])))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if a5 == 0 {
		goto aj
	}
	ch = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, i, a4, n)
	a = m.M
	a6 = ch
ak:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if a6 < 0 {
		goto al
	}
	if 1073741823 < C {
		goto A
	}
	a7 = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cj = m.G26
	if c == cj {
		goto B
	}
	ck = m.G14
	if c == ck {
		goto B
	}
	cl = m.G5
	if c != cl {
		goto am
	}
B:
	cm = m.G26
	bb = base.B2i32(c == cm)
an:
	if bb != 0 {
		goto ao
	}
	X = 761
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[416])))
	o = Fn9994(m, co)
	a = m.M
	if o == 0 {
		f = c
		g = d
		h = X
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G32
	if cp == cq {
		goto ap
	}
	aa = 0
	u = o
	bg = b + 60
	bh = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	v = Fn9997(m, u, bg, bh, 0)
	a = m.M
	Fn9980(m, aa)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if v == 0 {
		f = c
		g = d
		h = X
		goto a
	}
	ab = 0
	Fn10050(m, v, ab, ab, ab)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		f = c
		g = d
		h = X
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	bm = 761
	if bl == 0 {
		ac = bm
		ad = v
		goto l
	}
	f = c
	g = d
	h = bm
	goto a
aj:
	ci = m.Env.PyObject_SetAttr(m, i, a4, n)
	a = m.M
	a6 = ci
	goto ak
al:
	if 1073741823 < C {
		f = c
		g = d
		h = B
		goto a
	}
	a9 = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	ba = 759
	if a9 != 0 {
		f = c
		g = d
		h = ba
		goto a
	}
	ac = ba
	ad = n
	goto l
am:
	a8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a8 {
		bb = a8
		goto an
	}
	f = c
	g = d
	h = 760
	goto a
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ar:
	t = c
	ae = c
	af = d
	goto r
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc + 1
as:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	aa = Z
	u = Y
	bg = b + 56
	bh = 2
	goto aq
}
func Fn10247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, ap, bW, H, aq, W, ar, X, as, Y, bX, bY, Z, at, aa int32
	var au, I, bZ, b0, b1, ab, b2, b3, av, ac, ad, aw, b4, ax, ay, ae int32
	var q, r, b5, b6, b7, b8, az, aA, aB, b9, af, ca, A, aC, aD, cb int32
	var cc, cd, aE, h, ce, aF, cf, aG, cg, ch, i, ag, aH, aI, ci, cj int32
	var ah, ai, aJ, aK, aL, aM, s, aN, B, aO, aP, c, aQ, aR, aS, aT int32
	var ck, cl, cm, cn, aU, aV, co, cp, d, cq, aW, aj, J, cr, cs, ct int32
	var aX, e, cu, aY, cv, aZ, cw, cx, k, a0, t, a1, a2, cy, K, cz int32
	var cA, cB, a3, j, a4, a5, ak, cC, cD, cE, a6, cF, cG, a7, a8, a9 int32
	var ba, bb, C, bc, bd, be, bf, cH, cI, al, am, bg, bh, bi, bj, an int32
	var bk, bl, D, E, bm, bn, bo, bp, bq, ao, br, bs, bt, bu, bv, bw int32
	var bx, u, v, w, x, by, bz, L, N, O, P, Q, bA, bB, l, n int32
	var o, p, bC, bD, bE, bF, bG, bH, bI, f, g, bJ, y, z, bK, bL int32
	var R, bM, bN, S, bO, bP, F, T, cJ, cK, cL, U, bQ, bR, V, bS int32
	var bT, bU, G int32
	var cM int64
	_, _ = b1, cL
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 56769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29040
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+106331, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bU = m.G1
	Fn10013(m, bU+56742, 1338, bU+1036)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 56769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29040
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+106331, b+32)
	a = m.M
	goto d
K:
	F = q + 2
	goto b
L:
	F = q + 3
	goto b
g:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[419])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[420])))
	ca = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b9, af, ca)
	a = m.M
	if A == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		h = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	h = A
q:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[421])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto N
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, h, aF)
	a = m.M
	i = cg
O:
	if i != 0 {
		goto P
	}
	ag = 0
	L = h
	N = ag
	O = ag
	P = 1341
	Q = ag
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
i:
	if p == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if l == 0 {
		f = n
		g = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		f = n
		g = o
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		f = n
		g = o
		goto a
	}
	bG = l
	bH = n
	bI = o
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	g = bI
a:
	bJ = m.G1
	Fn10013(m, bJ+56742, g, bJ+1036)
	a = m.M
	y = 0
	z = f
r:
	if z == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		G = y
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		G = y
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		G = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = y
	goto f
s:
	av = (2 - l2) & 3
	if av == 0 {
		ae = l2
		goto S
	}
	ac = l2
	ad = b + 64 + l2<<2
	aw = av
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b4 == 0 {
		F = ac
		goto b
	}
	ax = ac + 1
	ay = aw + -1
	if ay != 0 {
		ac = ax
		ad = ad + 4
		aw = ay
		goto T
	}
	ae = ax
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ae
	r = b + 64 + ae<<2
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		F = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto V
	}
	F = q + 1
	goto b
H:
	ab = 0
	b2 = m.G1
	b3 = Fn10114(m, l3, aq, b+80, ab, b+64, l2, H, b2+56769, ab)
	a = m.M
	if b3 < ab {
		goto d
	}
	goto s
o:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	bX = m.G1
	bY = Fn10114(m, l3, aq, b+80, Y, b+64, l2, H, bX+56769, Y)
	a = m.M
	if bY < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto p
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	az = q + 4
	if az != 2 {
		q = az
		r = r + 16
		goto U
	}
	goto g
m:
	f = 0
	g = 1341
	goto a
M:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aa
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aE = Fn10016(m, af)
	a = m.M
	if aE == 0 {
		goto m
	}
	h = aE
	goto q
N:
	ch = m.Env.PyObject_GetAttr(m, h, aF)
	a = m.M
	i = ch
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G32
	if ci == cj {
		goto ab
	}
	s = 0
	aN = b + 84
	B = i
	aO = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	aP = 0
	c = Fn9997(m, B, aN, aO, aP)
	a = m.M
	if s == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if c == 0 {
		goto m
	}
	ck = m.G26
	if c == ck {
		goto v
	}
	cl = m.G14
	if c == cl {
		goto v
	}
	cm = m.G5
	if c != cm {
		goto ad
	}
v:
	cn = m.G26
	aV = base.B2i32(c == cn)
ae:
	if aV == 0 {
		goto af
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[422])))
	d = Fn9994(m, cp)
	a = m.M
	if d != 0 {
		goto ag
	}
	f = c
	g = 1343
	goto a
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	s = ai
	aN = b + 80
	B = ah
	aO = 2
	goto ac
ad:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto ae
	}
	f = c
	g = 1342
	goto a
c:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if u == 0 {
		l = v
		n = c
		o = w
		p = x
		goto i
	}
	L = u
	N = v
	O = c
	P = w
	Q = x
	goto Q
y:
	bx = 0
	u = bx
	v = bx
	w = aW
	x = aj
	goto c
z:
	u = e
	v = t
	w = 1344
	x = 0
	goto c
af:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		y = bu
		z = c
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	y = bw
	z = c
	goto r
ag:
	cq = m.G1
	aW = 1343
	aj = 0
	J = m.Env.PyObject_Repr(m, aB)
	a = m.M
	if J == aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[423])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G33
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn10116(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[424])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aZ == 0 {
		goto ak
	}
	cw = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	k = cw
al:
	if k != 0 {
		goto am
	}
	u = e
	v = 0
	w = 1344
	x = aj
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	k = cx
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = 0
	t = Fn9997(m, k, b+80|4, -2147483648, a0)
	a = m.M
	if t == 0 {
		u = e
		v = a0
		w = 1344
		x = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cy = m.G1
	K = m.Env.PyObject_Repr(m, t)
	a = m.M
	if K == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[423])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G33
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn10116(m, K, cz)
	a = m.M
	if a3 == 0 {
		goto z
	}
	j = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = 25
	a9 = 31
	ba = 2
	bb = 7
	C = Fn10117(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
	a = m.M
	if C == 0 {
		u = e
		v = 0
		w = aW
		x = j
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G32
	if cH == cI {
		goto ao
	}
	an = 0
	bk = -2147483647
	bl = b + 76
	D = d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn9997(m, D, bl, bk, 0)
	a = m.M
	Fn9980(m, an)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bq = 1343
	if E == 0 {
		f = c
		g = bq
		goto a
	}
	ao = 0
	Fn10050(m, E, ao, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = c
		g = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = 1343
	if bs != 0 {
		f = c
		g = bt
		goto a
	}
	bG = E
	bH = c
	bI = bt
	goto R
ao:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	an = am
	bk = 2
	bl = b + 72
	D = al
	goto ap
}
func Fn10248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, ap, bW, H, aq, W, ar, X, as, Y, bX, bY, Z, at, aa int32
	var au, I, bZ, b0, b1, ab, b2, b3, av, ac, ad, aw, b4, ax, ay, ae int32
	var q, r, b5, b6, b7, b8, az, aA, aB, b9, af, ca, A, aC, aD, cb int32
	var cc, cd, aE, h, ce, aF, cf, aG, cg, ch, i, ag, aH, aI, ci, cj int32
	var ah, ai, aJ, aK, aL, aM, s, aN, B, aO, aP, c, aQ, aR, aS, aT int32
	var ck, cl, cm, cn, aU, aV, co, cp, d, cq, aW, aj, J, cr, cs, ct int32
	var aX, e, cu, aY, cv, aZ, cw, cx, k, a0, t, a1, a2, cy, K, cz int32
	var cA, cB, a3, j, a4, a5, ak, cC, cD, cE, a6, cF, cG, a7, a8, a9 int32
	var ba, bb, C, bc, bd, be, bf, cH, cI, al, am, bg, bh, bi, bj, an int32
	var bk, bl, D, E, bm, bn, bo, bp, bq, ao, br, bs, bt, bu, bv, bw int32
	var bx, u, v, w, x, by, bz, L, N, O, P, Q, bA, bB, l, n int32
	var o, p, bC, bD, bE, bF, bG, bH, bI, f, g, bJ, y, z, bK, bL int32
	var R, bM, bN, S, bO, bP, F, T, cJ, cK, cL, U, bQ, bR, V, bS int32
	var bT, bU, G int32
	var cM int64
	_, _ = b1, cL
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 7767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29040
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+106331, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bU = m.G1
	Fn10013(m, bU+7740, 1346, bU+1036)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 7767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29040
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+106331, b+32)
	a = m.M
	goto d
K:
	F = q + 2
	goto b
L:
	F = q + 3
	goto b
g:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[419])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[420])))
	ca = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b9, af, ca)
	a = m.M
	if A == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		h = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	h = A
q:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[421])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto N
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, h, aF)
	a = m.M
	i = cg
O:
	if i != 0 {
		goto P
	}
	ag = 0
	L = h
	N = ag
	O = ag
	P = 1349
	Q = ag
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
i:
	if p == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if l == 0 {
		f = n
		g = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		f = n
		g = o
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		f = n
		g = o
		goto a
	}
	bG = l
	bH = n
	bI = o
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	g = bI
a:
	bJ = m.G1
	Fn10013(m, bJ+7740, g, bJ+1036)
	a = m.M
	y = 0
	z = f
r:
	if z == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		G = y
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		G = y
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		G = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = y
	goto f
s:
	av = (2 - l2) & 3
	if av == 0 {
		ae = l2
		goto S
	}
	ac = l2
	ad = b + 64 + l2<<2
	aw = av
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b4 == 0 {
		F = ac
		goto b
	}
	ax = ac + 1
	ay = aw + -1
	if ay != 0 {
		ac = ax
		ad = ad + 4
		aw = ay
		goto T
	}
	ae = ax
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ae
	r = b + 64 + ae<<2
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		F = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto V
	}
	F = q + 1
	goto b
H:
	ab = 0
	b2 = m.G1
	b3 = Fn10114(m, l3, aq, b+80, ab, b+64, l2, H, b2+7767, ab)
	a = m.M
	if b3 < ab {
		goto d
	}
	goto s
o:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	bX = m.G1
	bY = Fn10114(m, l3, aq, b+80, Y, b+64, l2, H, bX+7767, Y)
	a = m.M
	if bY < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto p
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	az = q + 4
	if az != 2 {
		q = az
		r = r + 16
		goto U
	}
	goto g
m:
	f = 0
	g = 1349
	goto a
M:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aa
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aE = Fn10016(m, af)
	a = m.M
	if aE == 0 {
		goto m
	}
	h = aE
	goto q
N:
	ch = m.Env.PyObject_GetAttr(m, h, aF)
	a = m.M
	i = ch
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G32
	if ci == cj {
		goto ab
	}
	s = 0
	aN = b + 84
	B = i
	aO = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	aP = 0
	c = Fn9997(m, B, aN, aO, aP)
	a = m.M
	if s == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if c == 0 {
		goto m
	}
	ck = m.G26
	if c == ck {
		goto v
	}
	cl = m.G14
	if c == cl {
		goto v
	}
	cm = m.G5
	if c != cm {
		goto ad
	}
v:
	cn = m.G26
	aV = base.B2i32(c == cn)
ae:
	if aV == 0 {
		goto af
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[422])))
	d = Fn9994(m, cp)
	a = m.M
	if d != 0 {
		goto ag
	}
	f = c
	g = 1351
	goto a
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	s = ai
	aN = b + 80
	B = ah
	aO = 2
	goto ac
ad:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto ae
	}
	f = c
	g = 1350
	goto a
c:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if u == 0 {
		l = v
		n = c
		o = w
		p = x
		goto i
	}
	L = u
	N = v
	O = c
	P = w
	Q = x
	goto Q
y:
	bx = 0
	u = bx
	v = bx
	w = aW
	x = aj
	goto c
z:
	u = e
	v = t
	w = 1352
	x = 0
	goto c
af:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		y = bu
		z = c
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	y = bw
	z = c
	goto r
ag:
	cq = m.G1
	aW = 1351
	aj = 0
	J = m.Env.PyObject_Repr(m, aB)
	a = m.M
	if J == aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[423])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G33
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn10116(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[424])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aZ == 0 {
		goto ak
	}
	cw = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	k = cw
al:
	if k != 0 {
		goto am
	}
	u = e
	v = 0
	w = 1352
	x = aj
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	k = cx
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = 0
	t = Fn9997(m, k, b+80|4, -2147483648, a0)
	a = m.M
	if t == 0 {
		u = e
		v = a0
		w = 1352
		x = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cy = m.G1
	K = m.Env.PyObject_Repr(m, t)
	a = m.M
	if K == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[423])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G33
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn10116(m, K, cz)
	a = m.M
	if a3 == 0 {
		goto z
	}
	j = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = 25
	a9 = 31
	ba = 2
	bb = 7
	C = Fn10117(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
	a = m.M
	if C == 0 {
		u = e
		v = 0
		w = aW
		x = j
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G32
	if cH == cI {
		goto ao
	}
	an = 0
	bk = -2147483647
	bl = b + 76
	D = d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn9997(m, D, bl, bk, 0)
	a = m.M
	Fn9980(m, an)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bq = 1351
	if E == 0 {
		f = c
		g = bq
		goto a
	}
	ao = 0
	Fn10050(m, E, ao, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = c
		g = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = 1351
	if bs != 0 {
		f = c
		g = bt
		goto a
	}
	bG = E
	bH = c
	bI = bt
	goto R
ao:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	an = am
	bk = 2
	bl = b + 72
	D = al
	goto ap
}
func Fn10433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, ad, bI, N, O, ae, P, af, bJ, bK, ag, bL, ah, bM, ai int32
	var Q, bN, B, bO, bP, bQ, C, aj, ak, D, al, R, S, am, bR, an int32
	var bS, ao, E, bT, o, F, bU, k, ap, bV, bW, G, l, aq, ar, p int32
	var bX, as, at, au, bY, bZ, b0, H, av, aw, ax, ay, b1, T, b2, s int32
	var az, aA, b3, b4, b5, aB, aC, g, b6, b7, U, V, aD, aE, aF, aG int32
	var q, aH, t, aI, f, aJ, aK, aL, aM, W, b8, b9, ca, cb, aN, aO int32
	var aP, aQ, aR, u, cc, cd, h, ce, cf, X, Y, aS, aT, aU, aV, Z int32
	var v, aW, aX, cg, ch, w, aY, aZ, x, a0, a1, a2, ci, a3, cj, a4 int32
	var ck, cl, c, a5, aa, cm, cn, n, a6, co, cp, r, a7, a8, a9, ba int32
	var bb, bc, cq, bd, I, cr, cs, ct, be, i, bf, cu, cv, cw, bg, bh int32
	var bi, bj, bk, ab, bl, bm, bn, bo, d, e, bp, J, bq, br, bs, bt int32
	var bu, bv, bw, ac, y, z, bx, by, bz, bA, bB, bC, j, K, bD, bE int32
	var L, bF, bG, A int32
	var cx int64
	_, _, _ = bQ, bX, b0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cx = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 7284
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	as = p + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 1 {
		goto N
	}
	at = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if l2 < 1 {
		goto P
	}
	au = p + 29040
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, p+106331, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	ax = m.G1
	Fn10294(m, ax+7264, 394, ax+2132)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		A = j
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		A = j
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		A = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	A = j
	goto d
q:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if l == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if y == 0 {
		j = z
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		j = z
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		j = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	j = z
	goto b
j:
	y = ac
	z = 0
	goto q
s:
	bw = m.G1
	Fn10294(m, bw+7264, bv, bw+2132)
	a = m.M
	ac = bu
	goto j
t:
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bu = br
	bv = bq
	goto s
a:
	bp = m.G1
	Fn10294(m, bp+7264, e, bp+2132)
	a = m.M
	ac = d
	goto j
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G32
	if b6 == b7 {
		goto R
	}
	q = 0
	aH = b + 68
	t = g
	aI = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn10286(m, t, aH, aI)
	a = m.M
	if q == 0 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	W = 0
	if f != 0 {
		goto T
	}
	d = W
	e = 399
	goto a
U:
	aC = m.G1
	Fn10294(m, aC+7264, 396, aC+2132)
	a = m.M
	j = F
	goto b
V:
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[434])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[435])))
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b1, T, b2)
	a = m.M
	if s == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		g = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	g = s
	goto k
e:
	bT = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = 0
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[432])))
	k = Fn10278(m, bU, F, F)
	a = m.M
	if k == F {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	G = 0
	l = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), G)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if l != 0 {
		goto V
	}
	d = G
	e = 398
	goto a
n:
	switch l2 + -1 {
	case 0:
		R = 0
		goto x
	case 1:
		goto Y
	default:
		goto K
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
o:
	bJ = m.G1
	bK = Fn10386(m, l3, l1+l2<<2, b+64, b+56, l2, N, bJ+7284)
	a = m.M
	if bK < 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag != 0 {
		Q = ag
		goto Z
	}
	bL = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ah {
		goto aa
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ah + 1
aa:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	Q = ai
Z:
	if l2 != 0 {
		E = Q
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		E = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 7284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106951
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+106331, b+32)
	a = m.M
	goto f
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto o
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto p
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	if R != 0 {
		E = R
		goto e
	}
	bR = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an {
		goto ae
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = an + 1
ae:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	E = ao
	goto e
Y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	R = D
	goto x
L:
	as = p + 8377
	goto M
N:
	at = 1
	goto O
P:
	au = p + 106951
	goto Q
W:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	b3 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aA, b4)
	a = m.M
	if b5 != 0 {
		goto ag
	}
	d = G
	e = 399
	goto a
y:
	aB = Fn10287(m, T)
	a = m.M
	if aB != 0 {
		g = aB
		goto k
	}
	d = G
	e = 399
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	q = V
	aH = b + 64
	t = U
	aI = 2
	goto S
T:
	b8 = m.G26
	if f == b8 {
		goto A
	}
	b9 = m.G14
	if f == b9 {
		goto A
	}
	ca = m.G5
	if f != ca {
		goto aj
	}
A:
	cb = m.G26
	aP = base.B2i32(f == cb)
ak:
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
	if aP == 0 {
		goto al
	}
	u = 400
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[440])))
	h = Fn10284(m, cd)
	a = m.M
	if h == 0 {
		d = W
		e = u
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cf = m.G32
	if ce == cf {
		goto am
	}
	Z = 0
	v = h
	aW = b + 68
	aX = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	w = Fn10286(m, v, aW, aX)
	a = m.M
	Fn10268(m, Z)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	x = 0
	if w == x {
		d = x
		e = u
		goto a
	}
	a0 = 0
	Fn10325(m, w, a0, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		d = x
		e = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		d = x
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	e = u
	goto a
aj:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ak
	}
	J = f
	bq = 399
	br = aN
	goto t
al:
	ci = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[436])))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a4 == 0 {
		goto ao
	}
	ck = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	c = ck
ap:
	if c != 0 {
		goto aq
	}
	d = W
	e = 403
	goto a
am:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	Z = Y
	v = X
	aW = b + 64
	aX = 2
	goto an
ao:
	cl = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	c = cl
	goto ap
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[439])))
	if n == 0 {
		goto au
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
av:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[442])))
	r = m.Env.PyObject_VectorcallMethod(m, cp, b+64, int32(-2147483646), n)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if r != 0 {
		goto aw
	}
	bu = 0
	bv = 403
	goto s
au:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto m
	}
	ab = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		bm = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl
ax:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	bo = m.G1
	Fn10294(m, bo+7264, 403, bo+2132)
	a = m.M
	ac = 0
	goto j
aw:
	cq = m.G1
	bd = 410
	I = m.Env.PyObject_Str(m, r)
	a = m.M
	if I == 0 {
		d = r
		e = bd
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[443])))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ct = m.G33
	if cs == ct {
		i = I
		goto H
	}
	be = Fn10404(m, I, cr)
	a = m.M
	if be != 0 {
		i = be
		goto H
	}
	d = r
	e = bd
	goto a
H:
	bf = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = Fn10405(m, b+64, 3, cw+169, bg<<25>>31+int32(uint32(bg)>>2)&7)
	a = m.M
	if bh == 0 {
		J = i
		bq = 404
		br = r
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = r
	z = bh
	goto q
}
func Fn10929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bO, b, c, bP, bQ, an, bR, bS, bT, bU, ao, bV, bW, ap, bX, bY int32
	var bZ, b0, g, v, w, aq, ar, b1, b2, B, as, at, au, av, J, W int32
	var b3, b4, b5, aw, ax, b6, b7, x, ay, az, aA, aB, b8, aC, aD, K int32
	var X, b9, ca, cb, aE, aF, cc, cd, n, aG, aH, ce, aI, cf, cg, aJ int32
	var ch, ci, aK, aL, L, cj, aM, aN, Y, ck, cl, aO, aP, Z, d, C int32
	var h, cm, cn, aQ, co, aa, aR, ab, aS, aT, ac, ad, aU, aV, cp, cq int32
	var cr, aW, aX, aY, aZ, a0, D, a1, N, a2, a3, y, a4, a5, cs, ct int32
	var e, a6, a7, ae, af, cu, cv, cw, cx, a8, a9, q, ba, z, bb, bc int32
	var cy, cz, o, bd, be, E, ag, r, O, bf, bg, F, cA, cB, cC, cD int32
	var bh, bi, bj, A, bk, bl, cE, cF, bm, bn, bo, ah, bp, bq, br, cG int32
	var ai, cH, G, bs, bt, cI, cJ, cK, bu, i, cL, cM, H, I, bv, bw int32
	var aj, ak, bx, by, p, s, P, Q, cN, cO, bz, bA, bB, bC, bD, bE int32
	var bF, bG, R, bH, bI, j, k, l, S, T, U, bJ, bK, t, u, bL int32
	var bM, f, al, cP, bN, V, am int32
	bO = m.G0
	b = bO - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bP {
	case 0:
		goto J
	case 1:
		goto K
	default:
		am = 0
	}
n:
	m.G0 = b + 16
	return am
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10736(m, l0)
	a = m.M
	am = V
	goto n
a:
	al = 0
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cP == al {
		V = al
		goto d
	}
	bN = m.G1
	Fn10926(m)
	a = m.M
	Fn10725(m, bN+79048, f, bN+3421)
	a = m.M
	V = al
	goto d
e:
	if u == 0 {
		f = t
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		f = t
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
	goto a
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		t = S
		u = U
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		t = S
		u = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = S
	u = U
	goto e
b:
	if k == 0 {
		t = j
		u = l
		goto e
	}
	S = j
	T = k
	U = l
	goto o
p:
	j = 133
	k = d
	l = 0
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	am = bA
	goto n
q:
	j = 133
	k = bF
	l = bG
	goto b
h:
	h = Z
i:
	if C != 0 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != cn {
		goto N
	}
	if aQ <= h {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(co+h<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR < 1073741824 {
		aT = aR
		ac = aa
		goto r
	}
	ad = aa
s:
	D = h + 1
	a1 = ad
O:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	if N == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a4 + 1
P:
	a5 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	e = m.Env.PyObject_VectorcallMethod(m, ct, b+4, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ae = 0
	af = 129
	if e == ae {
		j = af
		k = d
		l = ae
		goto b
	}
	cu = m.G26
	if e == cu {
		goto u
	}
	cv = m.G14
	if e == cv {
		goto u
	}
	cw = m.G5
	if e != cw {
		goto Q
	}
u:
	cx = m.G26
	a9 = base.B2i32(e == cx)
R:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9 == 0 {
		goto S
	}
	if 1073741823 < q {
		goto v
	}
	ba = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
T:
	bc = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	o = m.Env.PyObject_VectorcallMethod(m, cz, b+4, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if o == 0 {
		j = af
		k = d
		l = ae
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		r = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
	if E == 1073741823 {
		r = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E == 0 {
		ag = o
		goto x
	}
	r = o
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if O == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cA = m.G26
	if F == cA {
		goto y
	}
	cB = m.G14
	if F == cB {
		goto y
	}
	cC = m.G5
	if F != cC {
		goto U
	}
y:
	cD = m.G26
	bj = base.B2i32(F == cD)
V:
	if bj == 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bk + 1
X:
	bl = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bm = m.Env.PyObject_VectorcallMethod(m, cF, b+4, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if bm != 0 {
		goto Y
	}
	j = 131
	k = d
	l = 0
	goto b
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		f = v
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = v
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	if l2 == Y {
		bF = aN
		bG = Y
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = cl
	d = aN
	C = ck
	goto h
J:
	bQ = m.G5
	if l2 == bQ {
		goto aa
	}
	an = 124
	if l2 == 0 {
		f = an
		goto a
	}
	bR = m.G1
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.Env.PyErr_SetString(m, bT, bR+38697)
	a = m.M
	f = an
	goto a
aa:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[451])))
	bV = m.G33
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == 0 {
		goto ab
	}
	bX = m.G33
	bY = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, bX, ao)
	a = m.M
	g = bY
ac:
	v = 126
	if g == 0 {
		f = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
ad:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+4, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if B == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	au = b + 8
	av = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[453])))
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[454])))
	if W != b3 {
		goto ae
	}
	aw = 24
af:
	ax = *(*int32)(unsafe.Add(a, uint32(J+aw)))
	if ax == 0 {
		goto B
	}
	b6 = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, au, -2147483646, 0)
	a = m.M
	x = b6
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto D
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if x == 0 {
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	aC = b + 8
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[455])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[454])))
	if X != b9 {
		goto ah
	}
	aE = 24
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(K+aE)))
	if aF == 0 {
		goto E
	}
	cc = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aC, -2147483646, 0)
	a = m.M
	n = cc
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if n == 0 {
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	ce = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aI {
		goto ak
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aI + 1
ak:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = m.G11
	if aJ == ch {
		goto al
	}
	ci = m.G13
	if aJ != ci {
		goto am
	}
al:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		aL = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
	aL = 0
an:
	Z = aL
	d = n
	C = 0
	goto h
ab:
	bZ = m.G33
	b0 = m.Env.PyObject_GetAttr(m, bZ, ao)
	a = m.M
	g = b0
	goto ac
B:
	b7 = m.Env.PyObject_VectorcallDict(m, J, au, int32(-2147483646), int32(0))
	a = m.M
	x = b7
	goto ag
ae:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if b4&8 == 0 {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aw = b5
	goto af
E:
	cd = m.Env.PyObject_VectorcallDict(m, K, aC, int32(-2147483646), int32(0))
	a = m.M
	n = cd
	goto aj
ah:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if ca&8 == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aE = cb
	goto ai
am:
	L = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if L == 0 {
		f = 128
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	if aM != 0 {
		Z = -1
		d = L
		C = aM
		goto h
	}
	S = 128
	T = L
	U = 0
	goto o
W:
	br = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[456])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[457])))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ai, cH)
	a = m.M
	if G == 0 {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		i = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
	i = G
G:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ap
	}
	p = 0
	s = i
	P = -2147483646
	Q = b + 8
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	bz = 0
	bA = Fn10717(m, s, Q, P, bz)
	a = m.M
	if p == bz {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if bA != 0 {
		goto L
	}
	bF = d
	bG = 0
	goto q
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		V = aY
		goto d
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	V = a0
	goto d
M:
	aU = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aU != 0 {
		D = h
		a1 = aU
		goto O
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto f
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn10748(m, aV, cq)
	a = m.M
	if cr != 0 {
		goto aq
	}
	j = 128
	k = d
	l = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
	ad = ac
	goto s
N:
	if aQ <= h {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		ad = ab
		goto s
	}
	aT = aS
	ac = ab
	goto r
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
Q:
	a8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto R
	}
	j = af
	k = d
	l = e
	goto b
x:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	r = ag
	goto c
S:
	if 1073741823 < q {
		r = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		r = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		r = e
		goto c
	}
	ag = e
	goto x
U:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if bh <= bi {
		bj = bi
		goto V
	}
	j = 130
	k = d
	l = bh
	goto b
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		h = D
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq
	if bq != 0 {
		h = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = D
	goto i
ao:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto ar
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bt, cJ)
	a = m.M
	if cK == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bu = Fn10732(m, ai)
	a = m.M
	if bu == 0 {
		goto p
	}
	i = bu
	goto G
ap:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
at:
	aj = 3
	ak = b + 4
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		p = I
		s = H
		P = aj
		Q = ak
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		p = I
		s = H
		P = aj
		Q = ak
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = I
	s = H
	P = aj
	Q = ak
	goto l
}
func Fn11000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bM, b, ad, H, I, ae, J, af, K, ag, L, bN, bO, ah, bP int32
	var ai, bQ, aj, N, ak, bR, al, bS, am, O, bT, v, bU, bV, bW, w int32
	var an, ao, x, ap, aq, y, ar, P, Q, R, as, bX, at, bY, au, S int32
	var bZ, av, b0, aw, f, d, ax, b1, b2, b3, T, b4, p, ay, l, b5 int32
	var az, aA, aB, b6, b7, b8, z, aC, aD, A, aE, aF, aG, aH, b9, ca int32
	var cb, aI, g, cc, cd, U, V, aJ, aK, aL, aM, aN, aO, q, n, aP int32
	var c, aQ, aR, aS, aT, ce, cf, cg, ch, aU, aV, aW, aX, ci, W, cj int32
	var r, aY, aZ, ck, cl, cm, a0, a1, a2, a3, h, cn, co, X, Y, a4 int32
	var a5, a6, a7, o, a8, s, a9, ba, bb, bc, bd, be, bf, j, cp, bg int32
	var cq, bh, cr, cs, bi, bj, bk, ct, cu, cv, cw, bl, bm, cx, cy, bn int32
	var bo, Z, bp, bq, aa, i, cz, br, cA, bs, cB, cC, bt, bu, bv, ab int32
	var bw, cD, cE, cF, cG, bx, cH, by, cI, cJ, bz, bA, bB, B, C, bC int32
	var bD, e, bE, cK, D, ac, bF, k, E, bG, bH, F, bI, bJ, G, bK int32
	var bL, t int32
	var cL, cM int64
	_, _, _, _ = bW, b5, b8, cF
	u = 0
	bM = m.G0
	b = bM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ad = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == u {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70409
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	az = l + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto N
	}
	aA = 3
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto P
	}
	aB = l + 29040
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+106331, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aG = m.G1
	Fn10725(m, aG+70371, 599, aG+3421)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		t = k
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		t = k
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = k
	goto d
u:
	if 1073741823 < ac {
		k = D
		goto b
	}
	bF = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		k = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = D
	goto b
a:
	bE = m.G1
	Fn10725(m, bE+70371, e, bE+3421)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	D = 0
	ac = cK
	goto u
v:
	if aW == 0 {
		goto R
	}
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[456])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[461])))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ci, W, cj)
	a = m.M
	if r == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		h = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	h = r
w:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = m.G32
	if cn == co {
		goto T
	}
	o = 0
	a8 = b + 84
	s = h
	a9 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	ba = 0
	bb = Fn10717(m, s, a8, a9, ba)
	a = m.M
	if o == ba {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if bb != 0 {
		j = bb
		goto l
	}
	e = 601
	goto a
m:
	aV = m.G1
	Fn10725(m, aV+70371, 600, aV+3421)
	a = m.M
	k = 0
	goto b
n:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto V
	}
	aN = -2147483647
	aO = b + 84
	q = g
	n = 0
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aP = 0
	c = Fn10717(m, q, aO, aN, aP)
	a = m.M
	if n == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if c == 0 {
		goto m
	}
	ce = m.G26
	if f == ce {
		goto z
	}
	cf = m.G14
	if f == cf {
		goto z
	}
	cg = m.G5
	if f != cg {
		goto X
	}
z:
	ch = m.G26
	aW = base.B2i32(f == ch)
	goto v
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Z
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aH, ca)
	a = m.M
	if cb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn10732(m, T)
	a = m.M
	if aI == 0 {
		goto m
	}
	g = aI
	goto n
e:
	ax = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[456])))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[460])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b3, T, b4)
	a = m.M
	if p == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		g = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	g = p
	goto n
q:
	switch l2 + -1 {
	case 0:
		P = 0
		Q = u
		goto A
	case 1:
		aq = u
		goto B
	case 2:
		goto aa
	default:
		goto K
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	L = 0
	bN = m.G1
	bO = Fn10914(m, l3, l1+l2<<2, b+80, L, b+96, l2, H, bN+70409, L)
	a = m.M
	if bO < L {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		N = ah
		goto ab
	}
	bP = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ai {
		goto ac
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ai + 1
ac:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	N = aj
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		O = ak
		goto ad
	}
	bR = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < al {
		goto ae
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = al + 1
ae:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	O = am
ad:
	if l2 != 0 {
		f = N
		d = O
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bT != 0 {
		f = N
		d = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 70409
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 106951
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, v+106331, b+48)
	a = m.M
	goto f
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto r
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto s
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto t
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto aj
	}
	bX = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < at {
		goto ak
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	S = au
aj:
	if Q != 0 {
		f = S
		d = Q
		goto e
	}
	bZ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto al
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
al:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	f = S
	d = aw
	goto e
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	P = y
	Q = aq
	goto A
aa:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aq = x
	goto B
L:
	az = l + 8377
	goto M
N:
	aA = 1
	goto O
P:
	aB = l + 106951
	goto Q
V:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aN = 2
	aO = b + 80
	q = U
	n = V
	goto W
X:
	aU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aU {
		aW = aU
		goto v
	}
	e = 601
	goto a
l:
	cp = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[462])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if bh == 0 {
		goto aq
	}
	cr = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, j)
	a = m.M
	bi = cr
ar:
	if 0 <= bi {
		goto as
	}
	B = j
	C = 601
at:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		e = C
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = C
	goto a
R:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		j = a1
		goto l
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	j = a3
	goto l
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto D
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto au
	}
	e = 601
	goto a
D:
	a0 = Fn10732(m, W)
	a = m.M
	if a0 != 0 {
		h = a0
		goto w
	}
	e = 601
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
T:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a5 + 1
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	o = Y
	a8 = b + 80
	s = X
	a9 = 2
	goto U
aq:
	cs = m.Env.PyObject_SetAttr(m, c, bg, j)
	a = m.M
	bi = cs
	goto ar
as:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ct = m.G26
	if d == ct {
		goto G
	}
	cu = m.G14
	if d == cu {
		goto G
	}
	cv = m.G5
	if d != cv {
		goto ax
	}
G:
	cw = m.G26
	bm = base.B2i32(d == cw)
ay:
	if bm == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G27
	if cx != cy {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn < 1073741824 {
		bq = bn
		aa = d
		goto H
	}
	i = d
p:
	cz = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[463])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bs == 0 {
		goto aB
	}
	cB = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, i)
	a = m.M
	bt = cB
aC:
	if 0 <= bt {
		goto aD
	}
	B = i
	C = 602
	goto at
ax:
	bl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto ay
	}
	e = 602
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
	i = aa
	goto p
az:
	Z = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		i = Z
		goto p
	}
	bq = bp
	aa = Z
	goto H
aA:
	bo = m.Env.PyNumber_Long(m, d)
	a = m.M
	if bo != 0 {
		i = bo
		goto p
	}
	e = 602
	goto a
aB:
	cC = m.Env.PyObject_SetAttr(m, c, br, i)
	a = m.M
	bt = cC
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ab != 0 {
		goto aE
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 59139
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bw+67398, b+32)
	a = m.M
aF:
	e = 603
	goto a
aE:
	cG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[464])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if by == 0 {
		goto aG
	}
	cI = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, ab)
	a = m.M
	bz = cI
aH:
	if bz < 0 {
		goto aF
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA <= 1073741823 {
		goto aI
	}
	k = c
	goto b
aG:
	cJ = m.Env.PyObject_SetAttr(m, c, bx, ab)
	a = m.M
	bz = cJ
	goto aH
aI:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	D = c
	ac = bB
	goto u
}
func Fn11160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bx, b, by, O, P, X, bz, Y, bA, r, C, bB, bC, bD, D int32
	var Z, c, aa, E, ab, bE, bF, bG, F, bH, bI, bJ, ac, ad, bK, ae int32
	var bL, af, bM, bN, p, ag, G, ah, d, ai, bO, bP, bQ, aj, bR, bS int32
	var ak, al, am, an, bT, bU, bV, ao, ap, aq, ar, bW, bX, bY, bZ, H int32
	var e, b0, v, b1, as, Q, b2, b3, b4, b5, at, au, i, b6, b7, b8 int32
	var b9, ca, R, av, aw, ax, ay, S, az, cb, T, cc, w, aA, aB, cd int32
	var ce, cf, aC, h, cg, aD, ch, aE, ci, cj, j, I, aF, ck, cl, U int32
	var V, aG, aH, aI, aJ, x, t, aK, aL, cm, cn, aM, aN, aO, aP, aQ int32
	var aR, aS, s, f, aT, y, co, cp, k, aU, aV, aW, cq, aX, cr, aY int32
	var cs, ct, g, J, aZ, cu, a0, cv, a1, cw, cx, a2, cy, cz, cA, cB int32
	var a3, a4, u, a5, a6, K, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, l, n, o, bm, bn, bo, z, L, A, bp, bq int32
	var br, bs, bt, q, N, bu, bv, bw, B int32
	var cC int64
	_, _, _, _, _ = bD, bG, bJ, bQ, bV
	W = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	by = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	if l3 == W {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 51247
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 106951
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, F+106331, b+48)
	a = m.M
c:
	bw = m.G1
	Fn11093(m, bw+51205, 129, bw+1381)
	a = m.M
	B = 0
e:
	m.G0 = b + 128
	return B
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		B = q
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		B = q
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		B = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = q
	goto e
a:
	bt = m.G1
	Fn11093(m, bt+51205, 130, bt+1381)
	a = m.M
	q = 0
	goto d
N:
	bK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[466])))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if af == 0 {
		goto O
	}
	bM = m.T0[af].(func(*base.Module, int32, int32) int32)(m, E, ae)
	a = m.M
	p = bM
P:
	if p == 0 {
		goto a
	}
	ag = m.Env.PySequence_Contains(m, p, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto n
	}
	ah = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	d = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ag != 1 {
		goto R
	}
	if d != 0 {
		goto S
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 59139
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, ai+67398, b+16)
	a = m.M
	goto a
T:
	if r == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if E != 0 {
		goto N
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 59139
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ab+67398, b)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	c = D
	goto h
m:
	bz = m.G1
	Y = 0
	bA = Fn11139(m, l3, l1+l2<<2, b+112, b+108, l2, O, bz+51247, Y)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA < Y {
		goto T
	}
	if l2 != 0 {
		c = r
		goto h
	}
	if r != 0 {
		c = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C + 51247
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C + 106951
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+106331, b+80)
	a = m.M
	goto c
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto m
O:
	bN = m.Env.PyObject_GetAttr(m, E, ae)
	a = m.M
	p = bN
	goto P
o:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if z == 0 {
		q = A
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		q = A
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		q = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto d
q:
	z = bn
	L = bo
	A = 0
	goto o
b:
	bm = m.G1
	Fn11093(m, bm+51205, o, bm+1381)
	a = m.M
	bn = l
	bo = n
	goto q
i:
	l = 0
	n = e
	o = 132
	goto b
f:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bl = m.G1
	Fn11093(m, bl+51205, 133, bl+1381)
	a = m.M
	bn = 0
	bo = f
	goto q
s:
	l = 0
	n = bh
	o = bi
	goto b
t:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bh = be
	bi = bg
	goto s
W:
	bb = 0
	if I <= 1073741823 {
		goto X
	}
	l = bb
	n = e
	o = 132
	goto b
u:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aT + 1
Y:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	k = m.Env.PyObject_VectorcallMethod(m, cp, b+112, int32(-2147483647), y)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aW = 133
	if k == 0 {
		l = y
		n = f
		o = aW
		goto b
	}
	cq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[468])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aY == 0 {
		goto Z
	}
	cs = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	g = cs
aa:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto ab
	}
	if 1073741823 < J {
		goto w
	}
	aZ = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[469])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)+64))
	if a1 == 0 {
		goto ac
	}
	cw = m.G1
	cx = m.Env.Py_EnterRecursiveCall(m, cw+14034)
	a = m.M
	if cx != 0 {
		goto f
	}
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, g, a0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		u = a2
		goto x
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto f
	}
	cz = m.G1
	cA = m.G24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+53150)
	a = m.M
	goto f
j:
	az = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[470])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[471])))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cb, T, cc)
	a = m.M
	if w == 0 {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		h = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
	h = w
y:
	cg = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[472])))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aE == 0 {
		goto ae
	}
	ci = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, aD)
	a = m.M
	j = ci
af:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto W
	}
	if 1073741823 < I {
		goto z
	}
	aF = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G32
	if ck == cl {
		goto ag
	}
	x = j
	t = 0
	aK = b + 116
	aL = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	aM = Fn11090(m, x, aK, aL)
	a = m.M
	if t == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if aM == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	s = S
	f = aM
	goto u
C:
	if ay != 0 {
		S = c
		goto j
	}
	s = c
	f = e
	goto u
g:
	au = 131
	i = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if i == 0 {
		bh = e
		bi = au
		goto s
	}
	b6 = m.G26
	if i == b6 {
		goto D
	}
	b7 = m.G14
	if i == b7 {
		goto D
	}
	b8 = m.G5
	if i != b8 {
		goto ai
	}
D:
	b9 = m.G26
	R = base.B2i32(i == b9)
aj:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto E
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	ax = 0
	if R < ax {
		l = ax
		n = e
		o = au
		goto b
	}
	ay = R
	goto C
Q:
	if 1073741823 < G {
		goto a
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
F:
	b0 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[474])))
	b1 = m.G5
	if v != b1 {
		goto ak
	}
	as = m.G5
	if c == as {
		S = as
		goto j
	}
	goto g
R:
	if d != 0 {
		goto al
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 59139
	bT = m.G17
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, an+67398, b+32)
	a = m.M
	goto a
S:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, bS, b+112, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto G
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if ak == 0 {
		goto a
	}
	e = ak
	goto F
al:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aq == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto H
	}
	bW = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	H = bW
I:
	if H == 0 {
		goto a
	}
	e = H
	goto F
H:
	if ap == 0 {
		goto an
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bX != 0 {
		bY = Fn11161(m, d, c)
		a = m.M
		H = bY
		goto I
	}
an:
	bZ = Fn11162(m, d, c)
	a = m.M
	H = bZ
	goto I
ak:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G25
	if Q == b2 {
		goto g
	}
	b3 = m.G27
	if Q != b3 {
		goto ao
	}
	if c != v {
		goto g
	}
ap:
	S = c
	goto j
aq:
	b5 = m.Env.PyUnicode_Equal(m, c, v)
	a = m.M
	ay = base.B2i32(b5 != 0)
	goto C
ao:
	b4 = m.G33
	if Q != b4 {
		goto g
	}
	if c != v {
		goto aq
	}
	goto ap
ai:
	ca = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	R = ca
	goto aj
ad:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ar
	}
	cd = m.G20
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aB, ce)
	a = m.M
	if cf == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aC = Fn11095(m, T)
	a = m.M
	if aC == 0 {
		goto i
	}
	h = aC
	goto y
ae:
	cj = m.Env.PyObject_GetAttr(m, h, aD)
	a = m.M
	j = cj
	goto af
ag:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
as:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
at:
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
	x = U
	t = V
	aK = b + 112
	aL = 3
	goto ah
Z:
	ct = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	g = ct
	goto aa
ab:
	if 1073741823 < J {
		l = y
		n = f
		o = aW
		goto b
	}
	a9 = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	ba = 133
	if a9 == 0 {
		be = f
		bf = k
		bg = ba
		goto t
	}
	l = y
	n = f
	o = ba
	goto b
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto au
	}
	l = u
	n = f
	o = 134
	goto b
ac:
	a3 = 0
	a4 = m.Env.PyObject_Call(m, g, a0, a3)
	a = m.M
	if a4 == a3 {
		goto f
	}
	u = a4
	goto x
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = u
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = f
	z = u
	L = f
	A = K
	goto o
X:
	bc = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	bd = 132
	if bc != 0 {
		l = bb
		n = e
		o = bd
		goto b
	}
	be = e
	bf = h
	bg = bd
	goto t
}
