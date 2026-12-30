//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p96"
	"unsafe"
)

func Fn372(m *base.Module) int32 {
	a := m.M
	var aI, b, o, p, q, r, i, aJ, aK, s, t, aL, u, v, aM, w int32
	var j, aN, aO, x, k, aP, aQ, y, z, aR, A, B, aS, C, D, E int32
	var aT, F, G, H, I, J, aU, K, L, l, aV, aW, N, O, aX, P int32
	var n, aY, aZ, Q, c, a0, a1, a2, a3, a4, a5, a6, a7, R, a8, a9 int32
	var S, T, ba, U, V, bb, W, f, bc, bd, be, bf, X, bg, Y, bh int32
	var Z, aa, ab, bi, bj, ac, ad, bk, ae, af, bl, ag, ah, bm, ai, aj int32
	var bn, ak, e, bo, al, am, bp, an, ao, bq, ap, aq, br, ar, h, bs int32
	var bt, bu, as, at, bv, au, av, bw, aw, ax, bx, ay, az, by, aA, aB int32
	var aC, d, bz, bA, bB, bC, bD, bE, aD, g, bF, bG, bH, bI, aE, aF int32
	var bJ, aG, aH int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	aI = m.G0
	b = aI - 48
	m.G0 = b
	o = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	C = m.G5
	D = m.Env.PySlice_New(m, aS, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	K = m.G5
	L = m.Env.PySlice_New(m, K, aU, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = Q
	if Q == 0 {
		goto a
	}
	c = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	R = Fn407(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = R
	if R == 0 {
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = m.G1
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[42]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[45]))) = W
	if W == 0 {
		goto a
	}
	f = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	X = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = X
	if X == 0 {
		goto a
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	Y = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[52]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54]))) = ab
	if ab == 0 {
		goto a
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = m.G1
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[55]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[57]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[59]))) = ak
	if ak == 0 {
		goto a
	}
	e = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	bN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	al = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = al
	if al == 0 {
		goto a
	}
	am = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	an = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[66]))) = an
	if an == 0 {
		goto a
	}
	ao = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	ap = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68]))) = ar
	if ar == 0 {
		goto a
	}
	h = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	as = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[73]))) = au
	if au == 0 {
		goto a
	}
	av = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[75]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[76]))) = ay
	if ay == 0 {
		goto a
	}
	az = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	aA = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[77]))) = aA
	if aA == 0 {
		goto a
	}
	aB = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[79]))) = aC
	if aC == 0 {
		goto a
	}
	d = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bS = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	aD = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	aE = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = aE
	if aE == 0 {
		goto a
	}
	aF = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	aG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[82]))) = aG
	if aG != 0 {
		aH = 0
		goto b
	}
a:
	aH = -1
b:
	m.G0 = b + 48
	return aH
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, P, ba, E, F, Q, G, R, H, bb, bc, S, bd, T, be int32
	var U, I, bf, x, bg, bh, bi, y, V, W, z, X, J, K, Y, bj int32
	var Z, bk, aa, d, c, ab, bl, ac, bm, ad, bn, o, bo, ae, af, ag int32
	var bp, bq, br, A, ah, ai, aj, bs, e, ak, bt, bu, bv, bw, al, am int32
	var an, ao, ap, bx, by, bz, bA, aq, ar, as, at, au, bB, av, bC, L int32
	var bD, t, aw, ax, bE, bF, bG, bH, bI, ay, i, bJ, bK, N, O, az int32
	var aA, aB, aC, u, p, aD, aE, aF, aG, aH, aI, aJ, aK, bL, bM, aL int32
	var bN, aM, bO, f, aN, aO, bP, bQ, l, aP, aQ, bR, aR, bS, aS, bT int32
	var bU, n, aT, B, aU, aV, aW, aX, v, q, r, s, aY, aZ, a0, a1 int32
	var g, h, a2, j, k, a3, a4, C, a5, a6, D, a7, a8, w int32
	var bV int64
	_, _, _ = bi, bo, br
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bV = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57121
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ae = o + 6331
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto G
	}
	af = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto I
	}
	ag = o + 30434
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, o+123345, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aj = m.G1
	Fn388(m, aj+57102, 3220, aj+2422)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
n:
	ak = 3222
	if e == 0 {
		g = d
		h = ak
		goto a
	}
	bt = m.G31
	if e == bt {
		goto o
	}
	bu = m.G30
	if e == bu {
		goto o
	}
	bv = m.G5
	if e != bv {
		goto K
	}
o:
	bw = m.G31
	an = base.B2i32(e == bw)
L:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if an != 0 {
		goto M
	}
	bx = m.G31
	if c == bx {
		goto q
	}
	by = m.G30
	if c == by {
		goto q
	}
	bz = m.G5
	if c != bz {
		goto N
	}
q:
	bA = m.G31
	ar = base.B2i32(c == bA)
O:
	if ar != 0 {
		goto P
	}
M:
	as = m.G30
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		j = as
		k = d
		goto b
	}
	au = m.G30
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	j = au
	k = d
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		w = j
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		w = j
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = j
	goto d
Q:
	bs = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = bs
	goto n
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
R:
	bl = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[49])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ad == 0 {
		goto Q
	}
	bn = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = bn
	goto n
k:
	switch l2 + -1 {
	case 0:
		J = 0
		goto s
	case 1:
		goto S
	default:
		goto D
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
l:
	H = 0
	bb = m.G1
	bc = Fn524(m, l3, l1+l2<<2, b+56, H, b+72, l2, E, bb+57121, H)
	a = m.M
	if bc < H {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S != 0 {
		I = S
		goto T
	}
	bd = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < T {
		goto U
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = T + 1
U:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	I = U
T:
	if l2 != 0 {
		d = I
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		d = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 57121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 123923
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, x+123345, b+32)
	a = m.M
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto l
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if J != 0 {
		d = J
		goto e
	}
	bj = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Z {
		goto Y
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = Z + 1
Y:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	d = aa
	goto e
S:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	J = z
	goto s
E:
	ae = o + 7301
	goto F
G:
	af = 1
	goto H
I:
	ag = o + 123923
	goto J
a:
	a2 = m.G1
	Fn388(m, a2+57102, h, a2+2422)
	a = m.M
	j = 0
	k = g
	goto b
i:
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if r == 0 {
		g = q
		h = s
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		g = q
		h = s
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		g = q
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = q
	h = s
	goto a
K:
	al = 0
	am = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if al <= am {
		an = am
		goto L
	}
	v = e
	q = d
	r = al
	s = 3222
	goto i
P:
	bB = m.G5
	if d != bB {
		f = d
		goto u
	}
	av = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[86])))
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[87])))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bC, L, bD)
	a = m.M
	if t == 0 {
		goto aa
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		i = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
	i = t
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = m.G43
	if bJ == bK {
		goto ab
	}
	u = i
	p = 0
	aD = b + 60
	aE = -2147483648
ac:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aG = Fn399(m, u, aD, aE)
	a = m.M
	if p == aF {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	bL = m.G5
	if aG != 0 {
		goto ad
	}
	g = bL
	h = 3225
	goto a
N:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aq < 0 {
		g = d
		h = ak
		goto a
	}
	ar = aq
	goto O
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ae:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if l != 0 {
		goto af
	}
	g = f
	h = 3226
	goto a
aa:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto y
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.G5
	bH = m.Env.PyErr_GivenExceptionMatches(m, ax, bF)
	a = m.M
	if bH != 0 {
		goto ag
	}
	g = bG
	h = 3225
	goto a
y:
	bI = m.G5
	ay = Fn410(m, L)
	a = m.M
	if ay != 0 {
		i = ay
		goto v
	}
	g = bI
	h = 3225
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ab:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	u = N
	p = O
	aD = b + 56
	aE = 1
	goto ac
ad:
	bM = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aL {
		goto A
	}
	bN = m.G5
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = aM
	if aM != 0 {
		goto A
	}
	bO = m.G5
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	f = aG
	goto u
af:
	bR = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[34])))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aS == 0 {
		goto aj
	}
	bT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	n = bT
ak:
	aT = 3226
	if n != 0 {
		goto al
	}
	v = l
	q = f
	r = 0
	s = aT
	goto i
aj:
	bU = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	n = bU
	goto ak
al:
	B = Fn679(m, l, n)
	a = m.M
	if B == 0 {
		v = l
		q = f
		r = n
		s = aT
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		j = B
		k = f
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		j = B
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = B
	k = f
	goto b
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, y, a4, z, A, P, B, Q, C, R, D, S, E, a5, a6 int32
	var T, a7, U, a8, V, h, a9, F, ba, G, bb, l, W, H, I, X int32
	var J, Y, K, Z, bc, aa, bd, ab, i, be, ac, ad, bf, bg, bh, f int32
	var bi, d, ae, af, ag, ah, ai, bj, L, bk, j, aj, ak, bl, bm, bn int32
	var al, g, bo, bp, c, am, an, ao, ap, bq, aq, br, ar, bs, bt, as int32
	var at, bu, au, bv, av, bw, bx, aw, by, ax, bz, ay, bA, bB, az, bC int32
	var aA, bD, aB, bE, bF, aC, aD, aE, aF, aG, aH, aI, n, aJ, bG, o int32
	var N, aK, e, p, aL, aM, q, aN, aO, r, aP, aQ, s, aR, aS, O int32
	var t, bH, bI, bJ, u, aT, aU, v, aV, aW, w, aX, aY, x, aZ, a0 int32
	var a1, k int32
	var a2, bK, bL int64
	_, _, _ = be, bh, bJ
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	y = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bK = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 79667
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	be = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto A
	}
	ac = i + 6331
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 3 {
		goto C
	}
	ad = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, i+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	a1 = m.G1
	Fn388(m, a1+79656, 3911, a1+2422)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 79667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, t+123345, b+32)
	a = m.M
	goto e
a:
	bi = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if j == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	g = j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if c == 0 {
		goto G
	}
	bq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[48])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if ar == 0 {
		goto H
	}
	bs = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, ah)
	a = m.M
	as = bs
I:
	at = 0
	if at <= as {
		goto J
	}
	n = 3920
j:
	aJ = m.G1
	Fn388(m, aJ+79656, n, aJ+2422)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	o = at
	N = bG
K:
	if 1073741823 < N {
		e = o
		goto b
	}
	aK = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		k = e
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		k = e
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	switch l2 + -3 {
	case 0:
		H = 0
		goto v
	case 1:
		goto L
	default:
		goto z
	}
o:
	E = 0
	a5 = m.G1
	a6 = Fn524(m, l3, l1+l2<<2, b+64, E, b+96, l2, z, a5+79667, E)
	a = m.M
	if a6 < E {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		h = T
		goto M
	}
	a7 = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto N
	}
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
N:
	V = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	h = V
M:
	if 2 < uint32(l2) {
		f = h
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 != 0 {
		goto O
	}
	O = l2
	goto i
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto r
O:
	F = l2 + 1
	if F == 3 {
		f = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if ba == 0 {
		O = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		f = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if bb == 0 {
		O = G
		goto i
	}
	f = h
	goto a
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		f = H
		goto a
	}
	bc = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < aa {
		goto W
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = aa + 1
W:
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	f = ab
	goto a
L:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	H = l
	goto v
A:
	ac = i + 7301
	goto B
C:
	ad = 3
	goto D
Y:
	aI = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	o = c
	N = aI
	goto K
G:
	aH = m.G1
	Fn388(m, aH+79656, 3919, aH+2422)
	a = m.M
	e = 0
	goto b
w:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aG = m.G1
	Fn388(m, aG+79656, 3919, aG+2422)
	a = m.M
	e = 0
	goto b
F:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto Z
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, ak, bm)
	a = m.M
	if bn == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	al = Fn410(m, L)
	a = m.M
	if al == 0 {
		goto w
	}
	g = al
	goto s
H:
	bt = m.Env.PyObject_SetAttr(m, c, aq, ah)
	a = m.M
	as = bt
	goto I
J:
	bu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[47])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if av == 0 {
		goto aa
	}
	bw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, ag)
	a = m.M
	aw = bw
ab:
	if 0 <= aw {
		goto ac
	}
	n = 3921
	goto j
aa:
	bx = m.Env.PyObject_SetAttr(m, c, au, ag)
	a = m.M
	aw = bx
	goto ab
ac:
	by = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ay == 0 {
		goto ad
	}
	bA = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, af)
	a = m.M
	az = bA
ae:
	if 0 <= az {
		goto af
	}
	n = 3922
	goto j
ad:
	bB = m.Env.PyObject_SetAttr(m, c, ax, af)
	a = m.M
	az = bB
	goto ae
af:
	bC = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if aB == 0 {
		goto ag
	}
	bE = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, f)
	a = m.M
	aC = bE
ah:
	if 0 <= aC {
		goto ai
	}
	n = 3923
	goto j
ag:
	bF = m.Env.PyObject_SetAttr(m, c, aA, f)
	a = m.M
	aC = bF
	goto ah
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto Y
	}
	e = c
	goto b
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ad, bm, x, ae, I, af, J, ag, K, bn, bo, L, ah, N int32
	var ai, y, bp, bq, br, O, bs, bt, aj, P, Q, ak, bu, al, am, R int32
	var l, n, bv, bw, bx, by, an, ao, e, ap, aq, ar, bz, bA, as, at int32
	var bB, bC, au, S, bD, bE, av, bF, bG, r, T, aw, ax, ay, U, bH int32
	var V, az, bI, bJ, z, aA, aB, i, W, c, X, aC, Y, A, aD, o int32
	var p, aE, aF, d, aG, aH, bK, bL, bM, aI, Z, aJ, aK, aL, aM, bN int32
	var bO, bP, bQ, bR, aN, aa, bS, bT, s, j, k, aO, aP, aQ, aR, aS int32
	var bU, B, ab, aT, q, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, f, g, h, a6, t, C, u, a7, a8, a9, ba, D, bb, bc, E int32
	var bd, be, v, F, bV, bW, bX, G, bf, bg, H, bh, bi, bj, w int32
	var bY, bZ, b0, bk, ac int64
	_, _ = br, bX
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	bY = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 7182
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+123345, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bj = m.G1
	Fn388(m, bj+7171, 5776, bj+2422)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 7182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30434
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, F+123345, b+32)
	a = m.M
	goto c
C:
	v = l + 2
	goto b
D:
	v = l + 3
	goto b
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
E:
	aq = 0
	ar = 5783
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[11])))
	as = Fn558(m, ao, bA)
	a = m.M
	if aq <= as {
		goto F
	}
	f = 0
	g = e
	h = ar
a:
	a6 = m.G1
	Fn388(m, a6+7171, h, a6+2422)
	a = m.M
	t = f
	C = g
	u = aq
G:
	if t == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		w = u
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		w = u
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		w = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = u
	goto e
r:
	aj = (2 - l2) & 3
	if aj == 0 {
		R = l2
		goto H
	}
	P = l2
	Q = b + 72 + l2<<2
	ak = aj
I:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bu == 0 {
		v = P
		goto b
	}
	al = P + 1
	am = ak + -1
	if am != 0 {
		P = al
		Q = Q + 4
		ak = am
		goto I
	}
	R = al
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = R
	n = b + 72 + R<<2
J:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if bv == 0 {
		v = l
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bw != 0 {
		goto K
	}
	v = l + 1
	goto b
z:
	O = 0
	bs = m.G1
	bt = Fn524(m, l3, ae, b+56, O, b+72, l2, x, bs+7182, O)
	a = m.M
	if bt < O {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto f
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = 0
	bn = m.G1
	bo = Fn524(m, l3, ae, b+56, K, b+72, l2, x, bn+7182, K)
	a = m.M
	if bo < K {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto p
K:
	bx = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bx == 0 {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if by == 0 {
		goto D
	}
	an = l + 4
	if an != 2 {
		l = an
		n = n + 16
		goto J
	}
	goto f
F:
	if as != 0 {
		goto P
	}
	at = 0
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[11])))
	au = Fn558(m, e, bC)
	a = m.M
	if au < at {
		f = at
		g = e
		h = ar
		goto a
	}
	if au == 0 {
		goto Q
	}
P:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	av = 5784
	bF = m.G25
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	r = Fn399(m, bG, b+60, -2147483647)
	a = m.M
	if r == S {
		f = S
		g = e
		h = av
		goto a
	}
	T = 0
	Fn401(m, r, T, T)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		f = T
		g = e
		h = av
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	ay = 5784
	U = 0
	if ax == U {
		a2 = U
		a3 = e
		a4 = r
		a5 = ay
		goto s
	}
	f = U
	g = e
	h = ay
	goto a
s:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	f = a2
	g = a3
	h = a5
	goto a
Q:
	bH = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[11])))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		z = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[11])))
	z = bJ
R:
	aA = 5787
	aB = Fn630(m, e, z)
	a = m.M
	if !(0 <= aB) {
		f = z
		g = e
		h = aA
		goto a
	}
	W = z
	X = e
	Y = aB
	i = W
	c = X
	aC = Y
S:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC == 0 {
		goto T
	}
	if 1073741823 < A {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
U:
	aD = 0
	o = m.Env.PyNumber_Negative(m, ao)
	a = m.M
	if o != 0 {
		goto V
	}
	j = 0
	k = aD
l:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if j == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aS = 5788
	if k == 0 {
		f = i
		g = c
		h = aS
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if aZ <= 1073741823 {
		goto W
	}
	f = i
	g = c
	h = aS
	goto a
X:
	f = c
	g = q
	h = aA
	goto a
g:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aY = Fn630(m, q, c)
	a = m.M
	if 0 <= aY {
		W = c
		X = q
		Y = aY
		i = W
		c = X
		aC = Y
		goto S
	}
	goto X
w:
	if 1073741823 < ab {
		q = B
		goto g
	}
	aT = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		q = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = B
	goto g
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	B = s
	ab = bU
	goto w
h:
	if s != 0 {
		goto Y
	}
	j = d
	k = 0
	goto l
Z:
	bT = m.Env.PyLong_FromLong(m, int32(uint32(aa)>>1))
	a = m.M
	s = bT
	goto h
T:
	if 1073741823 < A {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
aa:
	t = i
	C = c
	u = c
	goto G
V:
	p = m.Env.PyNumber_FloorDivide(m, o, c)
	a = m.M
	if p == 0 {
		j = o
		k = aD
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	d = Fn394(m, c, p, 0)
	a = m.M
	if d == 0 {
		j = 0
		k = p
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G36
	bM = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[12])))
	if bK != bL {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z&1 == 0 {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ <= 1073741823 {
		goto ac
	}
	q = d
	goto g
n:
	bS = m.Env.PyNumber_Rshift(m, d, aI)
	a = m.M
	s = bS
	goto h
ab:
	aL = Z & 2
	aM = int32(uint32(Z) >> 3)
	if aM == 1 {
		goto ad
	}
	if aM != 2 {
		goto ae
	}
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bk = bZ<<30 | b0
	if aL != 0 {
		goto af
	}
	ac = bk
ag:
	if ac < 0 {
		goto n
	}
	bN = m.Env.PyLong_FromLongLong(m, int64(uint64(ac)>>1))
	a = m.M
	s = bN
	goto h
ac:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	B = d
	ab = aK
	goto w
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aL != 0 {
		goto ah
	}
	aa = aN
ai:
	if 0 <= aa {
		goto Z
	}
	goto n
ae:
	bO = m.G36
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+48))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+48))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	s = bR
	goto h
af:
	ac = 0 - bk
	goto ag
ah:
	aa = 0 - aN
	goto ai
W:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	a1 = 5788
	if a0 != 0 {
		f = i
		g = c
		h = a1
		goto a
	}
	a2 = i
	a3 = c
	a4 = k
	a5 = a1
	goto s
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a7, b, T, G, H, U, I, V, a8, a9, W, ba, X, bb, Y int32
	var i, bc, J, bd, Z, aa, ab, ac, be, K, bf, k, ad, L, ae, N int32
	var af, bg, ag, bh, ah, bi, bj, p, bk, bl, bm, ai, bn, bo, bp, aj int32
	var f, ak, q, al, r, g, s, bq, am, br, an, bs, bt, ao, bu, ap int32
	var bv, bw, e, bx, aq, by, ar, bz, bA, c, as, at, O, bB, au, av int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, t, P, u, Q, aw int32
	var h, bN, bO, l, ax, ay, bP, bQ, n, az, aA, aB, R, aC, aD, aE int32
	var bR, aF, bS, aG, bT, aH, bU, bV, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var v, w, aQ, aR, x, y, d, aS, j, z, aT, aU, A, aV, aW, B int32
	var aX, aY, aZ, C, bW, bX, bY, D, a0, a1, E, a2, a3, F, a4, a5 int32
	var a6, o int32
	var bZ, b0 int64
	_, _ = bm, bY
	S = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == S {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, p+123345, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a6 = m.G1
	Fn2373(m, a6+102722, 84, a6+2299)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, C+123345, b+32)
	a = m.M
	goto e
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		o = j
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		o = j
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = j
	goto c
a:
	aS = m.G1
	Fn2373(m, aS+102722, d, aS+2299)
	a = m.M
	j = 0
	goto h
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = x
	goto a
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		d = v
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		d = v
		goto a
	}
	x = v
	y = w
	goto d
D:
	if P <= 1073741823 {
		goto E
	}
	d = 90
	goto a
F:
	if q <= 1073741823 {
		goto G
	}
	d = 87
	goto a
s:
	if 0 <= aF {
		goto H
	}
	d = 93
	goto a
I:
	bR = m.Env.PyObject_SetAttr(m, g, am, r)
	a = m.M
	aF = bR
	goto s
J:
	bt = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[100])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ap == 0 {
		goto K
	}
	bv = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	e = bv
L:
	if e != 0 {
		goto M
	}
	d = 90
	goto a
k:
	bq = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98])))
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if an == 0 {
		goto I
	}
	bs = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, g, am, r)
	a = m.M
	aF = bs
	goto s
l:
	ak = m.Env.PyObject_IsInstance(m, i, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == -1 {
		goto F
	}
	if 1073741823 < q {
		goto t
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if ak == 0 {
		goto J
	}
	r = aa
	g = ab
	s = i
	goto k
N:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp != 0 {
		goto O
	}
	d = 87
	goto a
n:
	if l2 != 2 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	bg = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ag {
		goto R
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag + 1
R:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = bj
	g = bi
	s = ah
	goto k
o:
	a8 = m.G1
	a9 = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, G, a8+103078)
	a = m.M
	if a9 < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W != 0 {
		i = W
		goto S
	}
	ba = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < X {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	i = Y
S:
	if 1 < uint32(l2) {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto q
	}
	J = l2 + 1
	if J == 2 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+80+J<<2)))
	if bd == 0 {
		aZ = J
		goto q
	}
v:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == Z {
		r = aa
		g = ab
		s = Z
		goto k
	}
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[102])))
	bf = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, K, bf)
	a = m.M
	if k == 0 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		f = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
	f = k
	goto l
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto o
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto p
u:
	aj = Fn2376(m, K)
	a = m.M
	if aj != 0 {
		f = aj
		goto l
	}
	d = 87
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
K:
	bw = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	e = bw
	goto L
M:
	bx = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[103])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ar == 0 {
		goto W
	}
	bz = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	c = bz
X:
	if c != 0 {
		goto Y
	}
	v = 90
	w = e
	goto r
W:
	bA = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	c = bA
	goto X
Y:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G17
	if O != bB {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au <= 1073741823 {
		goto aa
	}
	h = c
m:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[104])))
	l = m.Env.PyUnicode_Concat(m, bO, h)
	a = m.M
	if l != 0 {
		goto ab
	}
	v = 89
	w = h
	goto r
x:
	if 1073741823 < Q {
		h = u
		goto m
	}
	aw = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		h = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto m
Z:
	bC = m.G36
	if O != bC {
		goto ac
	}
	bD = m.G36
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = bF
y:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 0 {
		goto D
	}
	u = t
	Q = P
	goto x
aa:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	u = c
	Q = av
	goto x
ac:
	bG = m.G35
	if O == bG {
		bH = m.G35
		bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
		bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = bJ
		goto y
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[105])))
	bM = m.Env.PyObject_Format(m, c, bL)
	a = m.M
	t = bM
	goto y
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	n = Fn2369(m, bQ, b+68, -2147483647)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aB = 88
	if n == 0 {
		d = aB
		goto a
	}
	R = 0
	Fn2408(m, n, R, R, R)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		d = aB
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aE = 88
	if aD == 0 {
		x = aE
		y = n
		goto d
	}
	d = aE
	goto a
H:
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[99])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aH == 0 {
		goto ad
	}
	bU = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, g, aG, s)
	a = m.M
	aI = bU
ae:
	if 0 <= aI {
		goto af
	}
	d = 94
	goto a
ad:
	bV = m.Env.PyObject_SetAttr(m, g, aG, s)
	a = m.M
	aI = bV
	goto ae
af:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		j = aJ
		goto h
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	j = aL
	goto h
G:
	aM = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = 87
	if aM == 0 {
		x = aN
		y = f
		goto d
	}
	d = aN
	goto a
E:
	aO = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	aP = 90
	if aO != 0 {
		d = aP
		goto a
	}
	x = aP
	y = c
	goto d
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, r, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var s, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, j, k int32
	var bc, bd, be, bf, ad, bg, l, f, bh, L, h, bi, ae, N, af, O int32
	var ag, bj, t, c, d, ah, bk, bl, n, ai, aj, bm, ak, al, bn, am int32
	var bo, an, u, ao, ap, aq, ar, bp, as, bq, at, br, bs, o, bt, i int32
	var g, bu, au, bv, bw, bx, by, bz, P, av, Q, aw, bA, ax, R, ay int32
	var bB, bC, S, bD, v, az, w, aA, aB, bE, aC, bF, aD, x, aE, aF int32
	var aG, aH, bG, aI, bH, aJ, bI, bJ, aK, y, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, bK, e, z, aT, aU, A, aV, aW, p, B, bL, bM, bN, C int32
	var aX, aY, D, aZ, a0, a1, q int32
	var bO int64
	_, _ = a8, bN
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bO = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto s
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto t
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 46908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30434
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+123345, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn2373(m, a1+46883, 564, a1+2299)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 46908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30434
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, B+123345, b+32)
	a = m.M
	goto c
C:
	p = j + 2
	goto b
D:
	p = j + 3
	goto b
f:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(f)+92))
	L = bh
E:
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == 0 {
		goto F
	}
	bi = m.G5
	if h != bi {
		goto G
	}
F:
	ae = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ae != 0 {
		L = ae
		goto E
	}
	N = 0
	t = N
	c = N
	d = N
H:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	n = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bm = m.G1
	if n == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bn = m.G31
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < am {
		goto K
	}
	bo = m.G31
	*(*int32)(unsafe.Add(a, uint32(bo))) = am + 1
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)+92))
	u = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	if u == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bp = m.G31
	if d == 0 {
		e = bp
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = m.G31
	if 1073741823 < as {
		e = bq
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	br = m.G31
	if at != 0 {
		e = br
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bs = m.G31
	e = bs
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		q = e
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		q = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = e
	goto e
w:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
M:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		p = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto M
	}
	K = ab
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
N:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc == 0 {
		p = j
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd != 0 {
		goto O
	}
	p = j + 1
	goto b
z:
	a9 = m.G1
	ba = Fn2868(m, l3, U, b+56, b+72, l2, r, a9+46908)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto w
s:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn2868(m, l3, U, b+56, b+72, l2, r, a4+46908)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto t
O:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bf == 0 {
		goto D
	}
	ad = j + 4
	if ad != 2 {
		j = ad
		k = k + 16
		goto N
	}
	goto f
G:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
T:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	bj = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	t = h
	c = O
	d = bj
	goto H
J:
	o = *(*int32)(unsafe.Add(a, uint32(f)+88))
	bt = m.G25
	if o == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	if i != g {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	w = o
W:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	bE = m.G30
	aC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aC {
		goto X
	}
	bF = m.G30
	*(*int32)(unsafe.Add(a, uint32(bF))) = aC + 1
X:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = t
	if x == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bG = m.G30
	if d == 0 {
		e = bG
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = m.G30
	if 1073741823 < aI {
		e = bH
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	bI = m.G30
	if aJ != 0 {
		e = bI
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bJ = m.G30
	e = bJ
	goto a
g:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	if y == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if n != 0 {
		goto Y
	}
	aP = 566
Z:
	if n != 0 {
		goto aa
	}
	aQ = bm + 2299
ab:
	if d == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bK = m.G1
	Fn2373(m, bK+46883, aP, aQ)
	a = m.M
	e = 0
	goto a
V:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if au&67108864 == 0 {
		goto ac
	}
	bv = Fn2973(m, i, g)
	a = m.M
	S = bv
x:
	if S == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+88))
	v = bD
y:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = az
	if v == az {
		goto m
	}
	w = v
	goto W
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if -1 < bx {
		goto h
	}
	if -1 < au {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if by&1073741824 == 0 {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bz&64 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if P == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if av < 1 {
		goto g
	}
	Q = P + 16
	aw = av
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bA == g {
		v = o
		goto y
	}
	ax = aw + -1
	if ax == 0 {
		goto g
	}
	Q = Q + 4
	aw = ax
	goto ae
h:
	bC = m.Env.PyErr_GivenExceptionMatches(m, i, g)
	a = m.M
	S = bC
	goto x
ad:
	R = i
af:
	if R == 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if ay != g {
		R = ay
		goto af
	}
	v = o
	goto y
ag:
	bB = m.G14
	S = base.B2i32(g == bB)
	goto x
Y:
	aP = 0
	goto Z
aa:
	aQ = 0
	goto ab
}
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, n, bf, X, O, P, Y, Q, Z, bg, bh, aa, o, ab, p int32
	var ac, bi, ad, bj, ae, q, af, bk, r, ag, s, ah, bl, ai, bm, aj int32
	var t, bn, R, bo, S, ak, T, al, u, am, bp, an, bq, br, bs, v int32
	var ao, bt, ap, bu, aq, bv, w, bw, bx, by, f, g, h, i, ar, x int32
	var U, V, as, bz, at, au, d, bA, bB, av, aw, ax, ay, c, az, aA int32
	var aB, aC, aD, aE, bC, y, bD, bE, aF, bF, z, aG, aH, k, aI, aJ int32
	var aK, aL, aM, aN, e, A, aO, aP, B, aQ, aR, C, aS, aT, D, aU int32
	var aV, E, aW, aX, F, aY, aZ, a0, G, bG, bH, bI, H, a1, a2, I int32
	var a3, a4, J, a5, a6, K, a7, a8, L, a9, ba, N, bb, bc, bd, l int32
	var W, bJ, bK, bL, j int64
	_, _, _ = by, bA, bI
	be = m.G0
	b = be - 128
	m.G0 = b
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	n = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bJ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 15820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, w+123345, b)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bd = m.G1
	Fn3437(m, bd+15799, 530, bd+1025)
	a = m.M
	l = 0
b:
	m.G0 = b + 128
	return l
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 15820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30434
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+123345, b+32)
	a = m.M
	goto e
c:
	ar = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[114])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	if as < 1 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bz != 48 {
		goto u
	}
	at = m.G1
	au = as + -1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[115]))) = au
	d = *(*int32)(unsafe.Add(a, uint32(at+926020+au<<2)+2312))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bA = m.Env.PyObject_Init(m, d, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
E:
	bC = m.G2
	y = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	z = Fn3643(m, bD, bC+2107, bE, c, aF, aF, bF)
	a = m.M
	if z == 0 {
		k = c
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		e = z
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		aM = z
		aN = c
		goto v
	}
	e = z
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		l = e
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		l = e
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = e
	goto b
q:
	if l2 != 2 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	u = *(*int32)(unsafe.Add(a, uint32(X)+8))
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	bp = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < an {
		goto I
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = an + 1
I:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[113])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	bt = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ap {
		goto K
	}
	bu = m.G30
	*(*int32)(unsafe.Add(a, uint32(bu))) = ap + 1
K:
	aq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	bv = m.G5
	f = bv
	g = v
	h = u
	i = aq
	goto c
r:
	bg = m.G1
	bh = Fn3632(m, l3, l1+l2<<2, b+64, b+96, l2, O, bg+15820)
	a = m.M
	if bh < 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa != 0 {
		p = aa
		goto L
	}
	o = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	p = o
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		q = ac
		goto N
	}
	bi = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ad {
		goto O
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad + 1
O:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	q = ae
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		s = af
		goto P
	}
	bk = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[113])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	s = r
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah != 0 {
		t = ah
		goto R
	}
	bl = m.G30
	ai = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ai {
		goto S
	}
	bm = m.G30
	*(*int32)(unsafe.Add(a, uint32(bm))) = ai + 1
S:
	aj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	t = aj
R:
	if 1 < uint32(l2) {
		f = q
		g = s
		h = p
		i = t
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn == 0 {
		a0 = l2
		goto t
	}
	R = l2 + 1
	if R == 2 {
		f = q
		g = s
		h = p
		i = t
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bo == 0 {
		a0 = R
		goto t
	}
	f = q
	g = s
	h = p
	i = t
	goto c
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto r
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
v:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aM
	goto d
k:
	aI = m.G1
	Fn3437(m, aI+15799, 530, aI+1025)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		e = 0
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 0
	if aK != 0 {
		e = aL
		goto d
	}
	aM = aL
	aN = k
	goto v
u:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+152))
	av = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if av != 0 {
		c = av
		goto y
	}
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		k = aw
		goto k
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	k = ay
	goto k
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, be, b, bf, K, L, ah, bg, bh, n, D, bi, bj, bk, E, ai int32
	var e, bl, aj, bm, ak, bn, F, bo, bp, bq, al, am, br, c, N, bs int32
	var h, bt, O, an, bu, P, ao, bv, ap, aq, ar, i, bw, bx, by, bz int32
	var bA, G, as, at, bB, r, Q, au, R, av, aw, ax, ay, s, az, S int32
	var T, U, bC, bD, V, aA, bE, bF, t, bG, bH, u, aB, H, f, aC int32
	var aD, bI, aE, bJ, aF, bK, bL, d, bM, j, bN, W, aG, bO, X, aH int32
	var bP, aI, aJ, bQ, v, Y, aK, Z, aL, aM, aN, aO, w, aP, aa, ab int32
	var ac, bR, bS, ad, aQ, bT, bU, bV, bW, x, aR, I, k, bX, bY, bZ int32
	var b0, b1, J, aS, aT, y, o, aU, aV, aW, g, aX, aY, aZ, b2, b3 int32
	var a0, b4, b5, z, ae, a1, a2, a3, a4, a5, a6, a7, a8, l, a9, af int32
	var ba, A, B, bb, bc, bd, C int32
	var b6 int64
	var p, q float64
	_, _ = bk, bq
	ag = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	bf = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == ag {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 123923
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, F+123345, b)
	a = m.M
d:
	bd = m.G1
	Fn3437(m, bd+98849, 943, bd+1025)
	a = m.M
	C = 0
e:
	m.G0 = b + 64
	return C
r:
	N = 944
	if c == 0 {
		l = N
		goto c
	}
	bs = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[121])))
	bt = m.G5
	if h == bt {
		goto s
	}
	O = 0
	if c == h {
		f = O
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G35
	if an != bu {
		goto D
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(P) {
		goto E
	}
	ao = 1
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_lt(p, base.F64_convert_i32_s(bv*(ao-P&3))) != 0 {
		f = ao
		goto a
	}
k:
	f = 0
a:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f != 0 {
		goto F
	}
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto G
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	d = bK
H:
	if d == 0 {
		l = N
		goto c
	}
	bM = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[123])))
	bN = m.G5
	if j == bN {
		goto u
	}
	W = 0
	if d == j {
		g = W
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G35
	if aG != bO {
		goto I
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(X) {
		goto J
	}
	aH = 1
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.F64_gt(q, base.F64_convert_i32_s(bP*(aH-X&3))) != 0 {
		g = aH
		goto b
	}
l:
	g = 0
b:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		goto K
	}
F:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	a0 = 945
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	z = Fn3427(m, b5, b+60, -2147483647)
	a = m.M
	if z == aZ {
		l = a0
		goto c
	}
	ae = 0
	Fn3472(m, z, ae, ae, ae)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		l = a0
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	a3 = 945
	if a2 == 0 {
		a7 = z
		a8 = a3
		goto w
	}
	l = a3
c:
	a9 = m.G1
	Fn3437(m, a9+98849, l, a9+1025)
	a = m.M
	af = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba == af {
		C = af
		goto e
	}
	A = ba
	B = af
x:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		C = B
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		C = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	C = B
	goto e
L:
	br = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = br
	goto r
M:
	if n == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
m:
	bl = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[122])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ak == 0 {
		goto L
	}
	bn = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bn
	goto r
p:
	if l2 != 1 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	e = E
	goto m
q:
	bg = m.G1
	bh = Fn3632(m, l3, l1+l2<<2, b+56, b+52, l2, K, bg+98885)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh < 0 {
		goto M
	}
	if l2 != 0 {
		e = n
		goto m
	}
	if n != 0 {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 123923
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, D+123345, b+32)
	a = m.M
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto q
w:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	l = a8
	goto c
K:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		A = e
		B = a4
		goto x
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	A = e
	B = a6
	goto x
f:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		l = N
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	aW = 944
	if aV != 0 {
		l = aW
		goto c
	}
	a7 = o
	a8 = aW
	goto w
g:
	f = int32(uint32(H) >> 31)
	goto a
n:
	if u == 0 {
		f = O
		goto a
	}
	if r&2 != 0 {
		goto P
	}
	aB = u
Q:
	H = aB
	goto g
R:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = bG - bH
	goto n
h:
	if t < 0 {
		o = c
		goto f
	}
	f = t
	goto a
s:
	bE = m.Env.PyObject_RichCompare(m, c, h, int32(0))
	a = m.M
	bF = Fn3423(m, bE)
	a = m.M
	t = bF
	goto h
D:
	bB = m.G36
	if an != bB {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != Q {
		goto S
	}
	s = int32(uint32(r) >> 3)
T:
	if s == 0 {
		f = O
		goto a
	}
	if s == 1 {
		goto R
	}
	az = s<<2 + 8
	S = s
	T = c + az
	U = h + az
U:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bC - bD
	if uint32(S) < 2 {
		u = V
		goto n
	}
	aA = -4
	if V == 0 {
		S = S + -1
		T = T + aA
		U = U + aA
		goto U
	}
	u = V
	goto n
E:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto V
	}
	if base.F64_lt(p, float64(0)) == 0 {
		goto k
	}
	f = 1
	goto a
V:
	ap = P & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto W
	}
	aq = 1
	if uint32(aq) < uint32(ap) {
		goto k
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		f = aq
		goto a
	}
X:
	ar = 0
	i = m.Env.PyObject_RichCompare(m, c, h, ar)
	a = m.M
	if i == ar {
		o = c
		goto f
	}
	bw = m.G31
	if i == bw {
		goto y
	}
	bx = m.G30
	if i == bx {
		goto y
	}
	by = m.G5
	if i != by {
		goto Y
	}
y:
	bz = m.G31
	G = base.B2i32(i == bz)
Z:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		t = G
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		t = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = G
	goto h
W:
	if ap == 0 {
		f = 1
		goto a
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) != 0 {
		goto k
	}
	goto X
Y:
	bA = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	G = bA
	goto Z
S:
	au = 3
	R = r & au
	av = Q & au
	if !(uint32(R) <= uint32(av)) {
		H = -1
		goto g
	}
	if !(uint32(av) <= uint32(R)) {
		H = 1
		goto g
	}
	aw = 3
	ax = int32(uint32(r) >> (uint(aw) % 32))
	ay = (ax - int32(uint32(Q)>>(uint(aw)%32))) * (1 - R)
	if ay != 0 {
		H = ay
		goto g
	}
	s = ax
	goto T
P:
	aB = 0 - u
	goto Q
G:
	bL = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	d = bL
	goto H
i:
	if 0 <= y {
		g = y
		goto b
	}
	o = d
	goto f
z:
	k = m.Env.PyObject_RichCompare(m, d, j, int32(4))
	a = m.M
	if k == 0 {
		o = d
		goto f
	}
	bX = m.G31
	if k == bX {
		goto A
	}
	bY = m.G30
	if k == bY {
		goto A
	}
	bZ = m.G5
	if k != bZ {
		goto aa
	}
A:
	b0 = m.G31
	J = base.B2i32(k == b0)
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		y = J
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		y = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = J
	goto i
j:
	g = base.B2i32(0 < I)
	goto b
o:
	if x == 0 {
		g = W
		goto b
	}
	if v&2 != 0 {
		goto ac
	}
	aR = x
ad:
	I = aR
	goto j
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = bV - bW
	goto o
u:
	bT = m.Env.PyObject_RichCompare(m, d, j, int32(4))
	a = m.M
	bU = Fn3423(m, bT)
	a = m.M
	y = bU
	goto i
I:
	bQ = m.G36
	if aG != bQ {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if v != Y {
		goto af
	}
	w = int32(uint32(v) >> 3)
ag:
	if w == 0 {
		g = W
		goto b
	}
	if w == 1 {
		goto ae
	}
	aP = w<<2 + 8
	aa = w
	ab = d + aP
	ac = j + aP
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bR - bS
	if uint32(aa) < 2 {
		x = ad
		goto o
	}
	aQ = -4
	if ad == 0 {
		aa = aa + -1
		ab = ab + aQ
		ac = ac + aQ
		goto ah
	}
	x = ad
	goto o
J:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ai
	}
	if base.F64_gt(q, float64(0)) == 0 {
		goto l
	}
	g = 1
	goto b
ai:
	aI = X & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto aj
	}
	aJ = 1
	if uint32(aJ) < uint32(aI) {
		g = aJ
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) != 0 {
		goto l
	}
	goto z
aj:
	if aI == 0 {
		goto l
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto z
	}
	g = 1
	goto b
af:
	aK = 3
	Z = v & aK
	aL = Y & aK
	if !(uint32(Z) <= uint32(aL)) {
		I = -1
		goto j
	}
	if !(uint32(aL) <= uint32(Z)) {
		I = 1
		goto j
	}
	aM = 3
	aN = int32(uint32(v) >> (uint(aM) % 32))
	aO = (aN - int32(uint32(Y)>>(uint(aM)%32))) * (1 - Z)
	if aO != 0 {
		I = aO
		goto j
	}
	w = aN
	goto ag
ac:
	aR = 0 - x
	goto ad
aa:
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	J = b1
	goto ab
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, B, a2, C, D, O, E, P, a3, a4, Q, a5, R, a6, S int32
	var l, T, a7, U, a8, V, n, a9, F, ba, G, W, H, X, bb, Y int32
	var bc, bd, be, Z, bf, aa, bg, o, bh, bi, bj, p, h, f, bk, bl int32
	var bm, d, ab, I, ac, ad, q, J, bn, bo, bp, ae, af, bq, br, c int32
	var ag, ah, i, K, ai, L, bs, g, aj, bt, bu, r, ak, al, am, an int32
	var ao, ap, aq, ar, bv, as, bw, at, bx, by, bz, bA, au, bB, av, bC int32
	var aw, bD, bE, ax, bF, ay, bG, az, bH, bI, aA, aB, aC, aD, N, aE int32
	var aF, aG, e, aH, j, s, aI, aJ, t, aK, aL, u, aM, aN, v, aO int32
	var aP, aQ, w, bJ, bK, bL, x, aR, aS, y, aT, aU, z, aV, aW, A int32
	var aX, aY, aZ, k int32
	var a0, bM, bN int64
	_, _ = bj, bL
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	B = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	bM = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+123345, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aZ = m.G1
	Fn3995(m, aZ+100412, 486, aZ+2329)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, w+123345, b+32)
	a = m.M
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	bk = m.G1
	bl = m.G6
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+54851)
	a = m.M
	e = 493
a:
	aH = m.G1
	Fn3995(m, aH+100412, e, aH+2329)
	a = m.M
	j = 0
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		k = j
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		k = j
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = j
	goto c
l:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	bb = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Y {
		goto B
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = Y + 1
B:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	be = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Z {
		goto C
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z + 1
C:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	bg = m.G5
	p = aa
	h = bg
	goto d
m:
	a3 = m.G1
	a4 = Fn4207(m, l3, l1+l2<<2, b+64, b+96, l2, C, a3+103078)
	a = m.M
	if a4 < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		l = Q
		goto D
	}
	a5 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < R {
		goto E
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = R + 1
E:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	l = S
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		n = T
		goto F
	}
	a7 = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto G
	}
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
G:
	V = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	n = V
F:
	if 1 < uint32(l2) {
		p = n
		h = l
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aQ = l2
		goto o
	}
	F = l2 + 1
	if F == 2 {
		p = n
		h = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if ba == 0 {
		aQ = F
		goto o
	}
	p = n
	h = l
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[128])))
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[129])))
	if J != bn {
		goto K
	}
	ae = 24
L:
	af = *(*int32)(unsafe.Add(a, uint32(q+ae)))
	if af == 0 {
		goto q
	}
	bq = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, ac, -2147483646, 0)
	a = m.M
	c = bq
M:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	i = 493
	if c == 0 {
		e = i
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		L = K
		goto N
	}
	ai = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	L = ai
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bs = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[130])))
	if g == 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
P:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[131])))
	r = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483646), g)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if r == 0 {
		e = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[132])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if at == 0 {
		goto Q
	}
	bx = m.G5
	by = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, d, as, bx)
	a = m.M
	au = by
R:
	if 0 <= au {
		goto S
	}
	e = 494
	goto a
q:
	br = m.Env.PyObject_VectorcallDict(m, q, ac, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto M
K:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bo&8 == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ae = bp
	goto L
O:
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aF = N
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		e = i
		goto a
	}
	aF = aE
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto a
Q:
	bz = m.G5
	bA = m.Env.PyObject_SetAttr(m, d, as, bz)
	a = m.M
	au = bA
	goto R
S:
	bB = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[133])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aw == 0 {
		goto U
	}
	bD = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, d, av, I)
	a = m.M
	ax = bD
V:
	if 0 <= ax {
		goto W
	}
	e = 495
	goto a
U:
	bE = m.Env.PyObject_SetAttr(m, d, av, I)
	a = m.M
	ax = bE
	goto V
W:
	bF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[134])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if az == 0 {
		goto X
	}
	bH = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, h)
	a = m.M
	aA = bH
Y:
	if 0 <= aA {
		goto Z
	}
	e = 496
	goto a
X:
	bI = m.Env.PyObject_SetAttr(m, d, ay, h)
	a = m.M
	aA = bI
	goto Y
Z:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		j = aB
		goto p
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	j = aD
	goto p
}
func Fn4303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a1, b, a2, B, C, L, a3, a4, j, w, a5, a6, a7, x, N int32
	var c, a8, O, a9, P, ba, y, bb, bc, bd, Q, R, be, q, S, T int32
	var bf, U, bg, D, bh, s, V, W, bi, bj, bk, X, g, bl, bm, E int32
	var F, Y, Z, aa, ab, ac, t, r, ad, ae, d, af, ag, ah, ai, G int32
	var aj, bn, ak, bo, al, bp, bq, f, H, br, am, bs, an, bt, bu, h int32
	var bv, ao, bw, ap, bx, by, k, bz, l, aq, bA, bB, i, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, bC, aD, bD, aE, bE, bF, aF int32
	var z, aG, bG, aH, bH, aI, bI, bJ, I, aJ, aK, n, o, p, aL, J int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, e, aX, u, A, aY int32
	var aZ, a0, v int32
	var bK int64
	_, _ = a7, bd
	K = 0
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	a2 = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == K {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 75388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 123923
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+123345, b)
	a = m.M
b:
	a0 = m.G1
	Fn3995(m, a0+75342, 498, a0+2329)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
m:
	if q != 0 {
		goto A
	}
	e = 500
a:
	aX = m.G1
	Fn3995(m, aX+75342, e, aX+2329)
	a = m.M
	u = 0
B:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		v = u
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = u
	goto c
C:
	be = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	q = be
	goto m
D:
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
e:
	a8 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[132])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if P == 0 {
		goto C
	}
	ba = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	q = ba
	goto m
k:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
l:
	a3 = m.G1
	a4 = Fn4207(m, l3, l1+l2<<2, b+64, b+60, l2, B, a3+75388)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a4 < 0 {
		goto D
	}
	if l2 != 0 {
		c = j
		goto e
	}
	if j != 0 {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 75388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 123923
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, w+123345, b+32)
	a = m.M
	goto b
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
A:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bf = m.G5
	if q != bf {
		goto d
	}
	U = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[137])))
	bh = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bg, D, bh)
	a = m.M
	if s == 0 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		g = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
	g = s
o:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G43
	if bl == bm {
		goto H
	}
	ac = b + 68
	t = g
	r = 0
	ad = -2147483648
I:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	d = Fn3987(m, t, ac, ad)
	a = m.M
	if r == ae {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	G = 501
	if d == 0 {
		e = G
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
J:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[133])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto K
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	f = bp
L:
	H = 0
	if f != 0 {
		goto M
	}
	n = H
	o = 0
	p = 502
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto h
	}
	J = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		aN = J
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM
N:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if n == 0 {
		e = p
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = p
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		e = p
		goto a
	}
	aV = n
	aW = p
O:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	e = aW
	goto a
P:
	n = k
	o = h
	p = 501
	goto g
Q:
	if 1073741823 < z {
		e = G
		goto a
	}
	aJ = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	aK = 501
	if aJ == 0 {
		aV = i
		aW = aK
		goto O
	}
	e = aK
	goto a
d:
	bG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[132])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aI == 0 {
		goto R
	}
	bI = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	I = bI
S:
	if I != 0 {
		u = I
		goto B
	}
	e = 507
	goto a
G:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto q
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, W, bj)
	a = m.M
	if bk != 0 {
		goto T
	}
	e = 501
	goto a
q:
	X = Fn3998(m, D)
	a = m.M
	if X != 0 {
		g = X
		goto o
	}
	e = 501
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ac = b + 64
	t = E
	r = F
	ad = 1
	goto I
K:
	bq = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	f = bq
	goto L
M:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[134])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto W
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	h = bt
X:
	if h != 0 {
		goto Y
	}
	n = H
	o = 0
	p = 503
	goto g
W:
	bu = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	h = bu
	goto X
Y:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[138])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto Z
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	k = bx
aa:
	if k != 0 {
		goto ab
	}
	n = H
	o = h
	p = 504
	goto g
Z:
	by = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	k = by
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bz = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[130])))
	if l == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
ac:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[139])))
	i = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), l)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if i == 0 {
		e = G
		goto a
	}
	bC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[132])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if aE == 0 {
		goto ad
	}
	bE = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, i)
	a = m.M
	aF = bE
ae:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF < 0 {
		goto Q
	}
	if 1073741823 < z {
		goto d
	}
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
ad:
	bF = m.Env.PyObject_SetAttr(m, c, aD, i)
	a = m.M
	aF = bF
	goto ae
R:
	bJ = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	I = bJ
	goto S
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bh, b, bi, S, T, ab, bj, bk, l, F, bl, bm, bn, G, ac int32
	var i, ad, g, ae, H, bo, bp, bq, af, ag, br, ah, bs, ai, bt, bu int32
	var e, aj, bv, bw, ak, al, am, an, ao, I, bx, ap, by, J, U, K int32
	var L, aq, N, d, z, h, f, bz, bA, ar, bB, V, as, W, at, X int32
	var au, Y, av, aw, bC, bD, bE, ax, ay, bF, az, bG, aA, bH, bI, aB int32
	var aC, aD, aE, y, c, aF, aG, aH, bJ, Z, bK, A, aI, aJ, bL, bM int32
	var bN, aK, n, aL, aM, aN, bO, aO, bP, aP, bQ, bR, o, bS, aQ, aR int32
	var bT, aS, bU, aT, bV, bW, j, aU, aV, aW, bX, bY, bZ, b0, b1, b2 int32
	var b3, aX, b4, aY, aZ, a0, O, a1, b5, b6, p, q, r, s, a2, a3 int32
	var B, C, D, t, u, v, a4, a5, P, Q, a6, a7, a8, a9, w, x int32
	var ba, bb, bc, bd, k, R, be, bf, bg, E int32
	var b7 int64
	_, _, _ = bn, bq, b1
	aa = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	bi = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == aa {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 123923
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, H+123345, b+16)
	a = m.M
a:
	bg = m.G1
	Fn7739(m, bg+98680, 130, bg+2712)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		E = k
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < be {
		E = k
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bf
	if bf != 0 {
		E = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = k
	goto e
D:
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[141])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto E
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	e = bt
F:
	if e != 0 {
		goto G
	}
	a7 = 132
	a8 = 0
H:
	a9 = m.G1
	Fn7739(m, a9+98680, a7, a9+2712)
	a = m.M
	w = a8
	x = 0
h:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if w == 0 {
		k = x
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		k = x
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		k = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = x
	goto b
I:
	if l == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	ad = 0
	g = m.Env.PyList_New(m, ad)
	a = m.M
	if g != 0 {
		goto D
	}
	ae = m.G1
	Fn7739(m, ae+98680, 131, ae+2712)
	a = m.M
	k = ad
	goto b
n:
	if l2 != 1 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	i = G
	goto i
o:
	bj = m.G1
	bk = Fn7877(m, l3, l1+l2<<2, b+80, b+92, l2, S, bj+98885)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bk < 0 {
		goto I
	}
	if l2 != 0 {
		i = l
		goto i
	}
	if l != 0 {
		i = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 123923
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, F+123345, b+48)
	a = m.M
	goto a
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	goto o
E:
	bu = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	e = bu
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G20
	if aj == bv {
		goto L
	}
	bw = m.G21
	if aj != bw {
		goto M
	}
L:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak <= 1073741823 {
		goto N
	}
	N = 0
	d = e
	z = 0
j:
	h = N
	f = 0
c:
	if z != 0 {
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz != bA {
		goto P
	}
	if ar <= h {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bB+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if as < 1073741824 {
		X = V
		au = as
		goto q
	}
	Y = V
r:
	y = h + 1
	c = Y
Q:
	if f == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aH = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[142])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[143])))
	bK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Z, bK)
	a = m.M
	if A == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		n = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aI + 1
	n = A
s:
	aL = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if aL != -1 {
		goto S
	}
	p = 133
	q = c
	r = n
	s = d
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		B = p
		C = q
		D = s
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		B = p
		C = q
		D = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	B = p
	C = q
	D = s
l:
	if D != 0 {
		t = B
		u = C
		v = D
		goto d
	}
	P = B
	Q = C
m:
	a6 = m.G1
	Fn7739(m, a6+98680, P, a6+2712)
	a = m.M
	w = Q
	x = 0
	goto h
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		P = t
		Q = u
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		P = t
		Q = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	P = t
	Q = u
	goto m
t:
	t = 133
	u = c
	v = d
	goto d
u:
	if 1073741823 < U {
		N = J
		d = K
		z = L
		goto j
	}
	aq = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		N = J
		d = K
		z = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = J
	d = K
	z = L
	goto j
M:
	an = 132
	ao = 0
	I = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if I != 0 {
		goto T
	}
	p = an
	q = ao
	r = e
	s = 0
	goto g
N:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = 0
	J = am
	U = al
	K = e
	L = am
	goto u
T:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	if ap == 0 {
		p = an
		q = ao
		r = e
		s = I
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	J = -1
	U = by
	K = I
	L = ap
	goto u
v:
	p = 135
	q = c
	r = j
	s = d
	goto g
w:
	B = 137
	C = c
	D = d
	goto l
f:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bF = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[141])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if aA == 0 {
		goto U
	}
	bH = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, i, az, g)
	a = m.M
	aB = bH
V:
	if 0 <= aB {
		goto W
	}
	a7 = 139
	a8 = f
	goto H
O:
	av = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if av != 0 {
		y = h
		c = av
		goto Q
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto f
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = Fn7775(m, aw, bD)
	a = m.M
	if bE != 0 {
		goto X
	}
	t = 132
	u = f
	v = d
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
	Y = X
	goto r
P:
	if ar <= h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		Y = W
		goto r
	}
	X = W
	au = at
	goto q
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
U:
	bI = m.Env.PyObject_SetAttr(m, i, az, g)
	a = m.M
	aB = bI
	goto V
W:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		w = f
		x = aC
		goto h
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	w = f
	x = aE
	goto h
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto Y
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aJ, bM)
	a = m.M
	if bN == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aK = Fn7742(m, Z)
	a = m.M
	if aK == 0 {
		goto t
	}
	n = aK
	goto s
S:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if aL == 0 {
		goto Z
	}
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[141])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto aa
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	o = bQ
ab:
	if o != 0 {
		goto ac
	}
	t = 134
	u = c
	v = d
	goto d
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0 <= O {
		goto z
	}
	if O <= a0>>1 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b5+O<<2))) = c
	h = y
	f = c
	goto c
aa:
	bR = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	o = bR
	goto ab
ac:
	bS = m.Env.PyList_Extend(m, g, o)
	a = m.M
	if bS == -1 {
		p = 134
		q = c
		r = o
		s = d
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[141])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aT == 0 {
		goto ae
	}
	bV = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	j = bV
af:
	if j != 0 {
		goto ag
	}
	t = 135
	u = c
	v = d
	goto d
ae:
	bW = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	j = bW
	goto af
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aV == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW != 0 {
		goto ai
	}
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	bY = m.G1
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, bY+49892, b)
	a = m.M
	goto v
ai:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[144])))
	aX = 0
	b4 = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, j, b3, aX)
	a = m.M
	if b4 < aX {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		h = y
		f = c
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		h = y
		f = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = y
	f = c
	goto c
z:
	b6 = m.Env.PyList_Append(m, g, c)
	a = m.M
	if b6 != -1 {
		h = y
		f = c
		goto c
	}
	goto w
	goto w
}
func Fn8657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G25
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+61832)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn8660(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn8644(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn8661(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[145])))
	if aH != aI {
		goto x
	}
	W = Fn8657(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G14
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G14
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn8649(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[146])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn8626(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn8643(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn8645(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn8645(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, Q, a0, r, R, C, S, D, T, E, a1, a2, F, U, G int32
	var V, s, a3, a4, a5, H, a6, a7, W, I, J, X, a8, Y, Z, K int32
	var i, j, a9, ba, bb, bc, aa, bd, ab, h, d, be, ac, bf, bg, k int32
	var ad, ae, bh, bi, bj, t, bk, u, bl, bm, c, af, ag, L, bn, bo int32
	var bp, bq, o, br, bs, v, ah, ai, aj, ak, al, am, an, bt, ao, bu int32
	var bv, bw, e, ap, aq, bx, by, w, ar, N, as, at, au, av, aw, ax int32
	var l, bz, ay, bA, az, bB, bC, f, aA, aB, bD, bE, x, aC, O, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, y, aL, P, aM, aN, aO, g, aP, n int32
	var aQ, aR, aS, aT, p, z, bF, bG, bH, A, aU, aV, B, aW, aX, aY int32
	var q int32
	var bI int64
	_, _ = a5, bH
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	bI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 7072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30434
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+123345, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aY = m.G1
	Fn8947(m, aY+6934, 236, aY+967)
	a = m.M
	q = 0
f:
	m.G0 = b + 80
	return q
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 7072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30434
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, z+123345, b+32)
	a = m.M
	goto d
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
g:
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[149])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ac == 0 {
		goto A
	}
	bf = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	k = bf
B:
	if k != 0 {
		goto C
	}
	g = 237
a:
	aP = m.G1
	Fn8947(m, aP+6934, g, aP+967)
	a = m.M
	n = 0
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if h == 0 {
		q = n
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		q = n
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		q = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = n
	goto f
o:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto D
	}
	I = l2
	J = b + 72 + l2<<2
	X = W
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == 0 {
		p = I
		goto b
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto E
	}
	K = Y
D:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = K
	j = b + 72 + K<<2
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		p = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto G
	}
	p = i + 1
	goto b
v:
	H = 0
	a6 = m.G1
	a7 = Fn9245(m, l3, R, b+56, H, b+72, l2, r, a6+7072, H)
	a = m.M
	if a7 < H {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto g
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = 0
	a1 = m.G1
	a2 = Fn9245(m, l3, R, b+56, E, b+72, l2, r, a1+7072, E)
	a = m.M
	if a2 < E {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto l
G:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto z
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto F
	}
	goto g
A:
	bg = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	k = bg
	goto B
C:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bh = m.G5
	if k == bh {
		l = h
		goto c
	}
	bi = m.G5
	bj = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[149])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if h != bi {
		goto L
	}
	if u == 0 {
		goto M
	}
	bl = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	c = bl
N:
	af = 241
	if c == 0 {
		g = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
O:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	bp = m.G76
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = Fn8957(m, bq, b+60, -2147483647, L)
	a = m.M
	if o == L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if v == 0 {
		g = af
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = m.G5
	if 1073741823 < an {
		l = bt
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	bu = m.G5
	if ao == 0 {
		ax = v
		goto t
	}
	l = bu
c:
	bz = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[152])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if az == 0 {
		goto Q
	}
	bB = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	f = bB
R:
	aA = 245
	if f == 0 {
		g = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	x = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto i
	}
	O = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		aE = O
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD
T:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if x == 0 {
		g = aA
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		n = aI
		goto m
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	n = aK
	goto m
P:
	y = 242
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		g = y
		goto a
	}
	P = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aN = P
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		g = y
		goto a
	}
	aN = aM
U:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = y
	goto a
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	l = h
	goto c
L:
	if u == 0 {
		goto V
	}
	bv = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	e = bv
W:
	ap = 244
	if e == 0 {
		g = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	w = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto j
	}
	N = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		at = N
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	at = as
Y:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if w == 0 {
		g = ap
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		l = h
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		l = h
		goto c
	}
	ax = w
	goto t
M:
	bm = m.Env.PyObject_GetAttr(m, d, t)
	a = m.M
	c = bm
	goto N
V:
	bw = m.Env.PyObject_GetAttr(m, d, t)
	a = m.M
	e = bw
	goto W
Q:
	bC = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	f = bC
	goto R
}
func Fn9714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a6, b, f, g, y, ac, z, ad, A, ae, B, af, C, ag, D int32
	var ah, E, ai, a7, a8, F, aj, G, H, I, ak, al, am, J, K, a9 int32
	var an, ao, ba, bb, L, ap, N, aq, bc, ar, bd, be, as, at, O, P int32
	var bf, Q, R, c, d, bg, bh, bi, bj, au, S, av, T, aw, U, ax int32
	var V, ay, W, az, X, aA, Y, aB, h, bk, bl, bm, bn, bo, Z, aC int32
	var i, aD, aE, j, aF, aG, k, aH, aI, l, aJ, aK, n, aL, aM, o int32
	var aN, aO, p, aP, aQ, e, q, bp, bq, br, r, aR, aS, s, aT, aU int32
	var t, aV, aW, u, aX, aY, v, aZ, a0, w, a1, a2, x, a3, a4, a5 int32
	var aa, bs, bt, bu, bv int64
	_, _ = bm, br
	ab = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	f = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == ab {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, h+123345, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	a5 = m.G1
	Fn9575(m, a5+9544, 87, a5+1085)
	a = m.M
e:
	m.G0 = b + 128
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+123345, b+32)
	a = m.M
	goto c
C:
	e = d + 2
	goto a
D:
	e = d + 3
	goto a
E:
	e = l2 + P
	goto a
b:
	bn = m.G57
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Z = 0
	Fn9609(m, bo, Z, Z)
	a = m.M
	aC = m.G1
	Fn9575(m, aC+9544, 88, aC+1085)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == Z {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
r:
	if l2 != 7 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto b
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8&4 == 0 {
		goto M
	}
	F = l2 << 2
	aj = l1 + F
	G = b + 64 + F
	H = 0
N:
	I = H << 2
	ak = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if al == 0 {
		goto O
	}
	am = al
	J = b + 96 + F
	K = G + 4
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a9 == ak {
		goto Q
	}
	an = 4
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao != 0 {
		am = ao
		J = J + an
		K = K + an
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ba = m.G1
	bb = Fn9693(m, ak, b+64, G, b+124, ba+9592)
	a = m.M
	switch bb + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto R
	}
z:
	ar = H + 1
	if ar != g {
		H = ar
		goto N
	}
S:
	if 6 < l2 {
		goto b
	}
	as = 3
	at = l2 & as
	if at == as {
		R = l2
		goto T
	}
	O = b + 96 + l2<<2
	P = 0
U:
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf == 0 {
		goto E
	}
	Q = P + 1
	if at^Q != 3 {
		O = O + 4
		P = Q
		goto U
	}
	R = l2 + Q
T:
	if uint32(l2+-4) < 3 {
		goto b
	}
	c = b + 96 + R<<2
	d = R
V:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg == 0 {
		e = d
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bh != 0 {
		goto W
	}
	e = d + 1
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto s
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto t
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto u
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto v
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto w
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	goto x
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	goto y
M:
	bd = m.G1
	be = Fn9695(m, l3, b+64, b+96, l2, g, bd+9592, 1)
	a = m.M
	if be < 0 {
		goto c
	}
	goto S
R:
	N = *(*int32)(unsafe.Add(a, uint32(aj+I)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bc<<2))) = N
	goto z
Q:
	L = *(*int32)(unsafe.Add(a, uint32(aj+I)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(J))) = L
	goto z
W:
	bi = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bi == 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bj == 0 {
		goto D
	}
	au = d + 4
	if au != 7 {
		c = c + 16
		d = au
		goto V
	}
	goto b
	goto b
}
func Fn9719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, O, bc, P, E, F, Q, G, R, H, bd, be, S, t, T int32
	var I, bf, u, bg, bh, bi, v, U, V, w, W, J, K, X, x, Y int32
	var c, bj, Z, e, bk, aa, bl, o, bm, ab, ac, ad, bn, bo, bp, y int32
	var ae, af, ag, bq, d, ah, br, bs, bt, bu, ai, aj, ak, al, am, bv int32
	var an, z, bw, bx, by, ao, p, bz, bA, i, ap, aq, bB, bC, L, N int32
	var ar, as, at, au, j, f, av, aw, bD, bE, bF, n, ax, A, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, bG, bH, B, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, r, aU, aV, g, k, h, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, l, a6, q, C, a7, a8, D, a9, ba int32
	var s int32
	var bI int64
	_, _, _ = bi, bm, bp
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bI = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto g
	}
	if E == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 112280
	bm = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ab = o + 6331
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 1 {
		goto G
	}
	ac = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	if l2 < 1 {
		goto I
	}
	ad = o + 30434
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, o+123345, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	ag = m.G1
	Fn9575(m, ag+111715, 132, ag+1085)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
o:
	ah = 133
	if d == 0 {
		l = ah
		goto a
	}
	br = m.G31
	if d == br {
		goto p
	}
	bs = m.G30
	if d == bs {
		goto p
	}
	bt = m.G5
	if d != bt {
		goto K
	}
p:
	bu = m.G31
	aj = base.B2i32(d == bu)
L:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if aj != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
M:
	bv = m.G1
	an = 0
	z = m.Env.PyObject_Repr(m, e)
	a = m.M
	if z != 0 {
		goto N
	}
	g = 0
	k = c
	h = an
b:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if h == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	a0 = 134
	if g == 0 {
		l = a0
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		l = a0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 134
	if a2 != 0 {
		l = a3
		goto a
	}
	a4 = g
	a5 = a3
O:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	l = a5
a:
	a6 = m.G1
	Fn9575(m, a6+111715, l, a6+1085)
	a = m.M
	q = 0
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		s = q
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		s = q
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		s = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = q
	goto d
P:
	bq = m.Env.PyObject_GetAttr(m, e, Z)
	a = m.M
	d = bq
	goto o
f:
	bj = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[160])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aa == 0 {
		goto P
	}
	bl = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, e, Z)
	a = m.M
	d = bl
	goto o
l:
	switch l2 + -1 {
	case 0:
		J = 0
		goto t
	case 1:
		goto Q
	default:
		goto D
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
m:
	H = 0
	bd = m.G1
	be = Fn9685(m, l3, l1+l2<<2, b+64, H, b+56, l2, E, bd+112280, H)
	a = m.M
	if be < H {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S != 0 {
		I = S
		goto R
	}
	t = *(*int32)(unsafe.Add(a, uint32(P)+8))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	I = t
R:
	if l2 != 0 {
		c = I
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf != 0 {
		c = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+123345, b+32)
	a = m.M
	goto g
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	goto m
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto n
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	if J != 0 {
		c = J
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto f
Q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	J = w
	goto t
E:
	ab = o + 7301
	goto F
G:
	ac = 1
	goto H
I:
	ad = o + 123923
	goto J
Y:
	r = 0
	if f == r {
		g = i
		k = j
		h = r
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		g = i
		k = j
		h = r
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		g = i
		k = j
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = i
	k = j
	h = r
	goto b
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		l = ah
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	aT = 133
	if aS == 0 {
		a4 = d
		a5 = aT
		goto O
	}
	l = aT
	goto a
K:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < 0 {
		goto Z
	}
	aj = ai
	goto L
e:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		q = aO
		goto s
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	q = aQ
	goto s
N:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[161])))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	by = m.G17
	if bx == by {
		p = z
		goto u
	}
	ao = Fn9720(m, z, bw)
	a = m.M
	if ao != 0 {
		p = ao
		goto u
	}
	g = 0
	k = c
	h = an
	goto b
u:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[162])))
	i = m.Env.PyUnicode_Concat(m, bA, p)
	a = m.M
	if i == 0 {
		g = 0
		k = c
		h = p
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G43
	if bB == bC {
		goto aa
	}
	j = c
	f = 0
	av = b + 64 | 4
	aw = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	bD = m.G71
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[163])))
	if n == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
ac:
	A = m.Env.PyObject_Vectorcall(m, j, av, aw, n)
	a = m.M
	if f == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if A != 0 {
		goto ad
	}
	l = 134
	goto a
aa:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
ae:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
af:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	j = L
	f = N
	av = b + 64
	aw = 3
	goto ab
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
ag:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, bH, b+64, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if B == 0 {
		l = 135
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
}
func Fn9756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a3, b, a4, I, J, ab, K, a5, a6, p, y, a7, a8, a9, z int32
	var ac, g, ba, ad, bb, ae, bc, A, bd, be, bf, af, ag, bg, h, r int32
	var bh, ah, bi, ai, bj, bk, c, L, aj, ak, N, bl, al, am, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, B, O, bx, P, C, an, d int32
	var by, ao, bz, ap, bA, bB, e, Q, R, bC, aq, ar, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, D, as, bO, S, E, at, f, bP, au int32
	var bQ, av, bR, bS, q, aw, bT, F, bU, bV, bW, ax, j, ay, az, t int32
	var bX, bY, bZ, b0, aA, b1, b2, b3, aB, aC, T, U, V, W, aD, aE int32
	var aF, X, b4, i, G, aG, aH, b5, aI, aJ, aK, s, Y, u, v, Z int32
	var aL, b6, aM, aN, aO, b7, aP, aQ, aR, aS, aT, aU, aV, aW, b8, b9 int32
	var ca, aX, aY, k, l, n, o, aZ, w, H, a0, a1, a2, x int32
	var cb int64
	_, _ = a9, bf
	aa = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a4 = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == aa {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 123923
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, A+123345, b)
	a = m.M
b:
	a2 = m.G1
	Fn9575(m, a2+105961, 308, a2+1085)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
k:
	r = 0
	if h == r {
		k = r
		l = r
		n = r
		o = r
		goto a
	}
	bh = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[166])))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ai == 0 {
		goto z
	}
	bj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, h, ah)
	a = m.M
	c = bj
A:
	if c != 0 {
		goto B
	}
	L = 0
	k = L
	l = L
	n = L
	o = h
a:
	Fn9553(m, o)
	a = m.M
	Fn9553(m, k)
	a = m.M
	Fn9553(m, n)
	a = m.M
	Fn9553(m, l)
	a = m.M
	aZ = m.G1
	Fn9575(m, aZ+105961, 309, aZ+1085)
	a = m.M
	w = r
C:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		x = w
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		x = w
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = w
	goto c
D:
	bg = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	h = bg
	goto k
E:
	if p == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
e:
	ba = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[167])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ae == 0 {
		goto D
	}
	bc = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	h = bc
	goto k
i:
	if l2 != 1 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	g = z
	goto e
j:
	K = 0
	a5 = m.G1
	a6 = Fn9685(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, a5+106629, K)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 < K {
		goto E
	}
	if l2 != 0 {
		g = p
		goto e
	}
	if p != 0 {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 123923
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+123345, b+32)
	a = m.M
	goto b
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto j
z:
	bk = m.Env.PyObject_GetAttr(m, h, ah)
	a = m.M
	c = bk
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G17
	if N != bl {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 1073741823 {
		goto I
	}
	d = c
f:
	by = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[168])))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ap == 0 {
		goto J
	}
	bA = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, g, ao)
	a = m.M
	e = bA
K:
	if e != 0 {
		goto L
	}
	Q = 0
	k = Q
	l = Q
	n = Q
	o = d
	goto a
m:
	if 1073741823 < P {
		d = C
		goto f
	}
	an = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		d = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = C
	goto f
H:
	bm = m.G36
	if N != bm {
		goto M
	}
	bn = m.G36
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+44))
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = bp
n:
	if B != 0 {
		goto N
	}
	O = 0
	k = c
	l = O
	n = O
	o = O
	goto a
I:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	P = am
	C = c
	goto m
M:
	bq = m.G35
	if N == bq {
		br = m.G35
		bs = *(*int32)(unsafe.Add(a, uint32(br)+44))
		bt = m.T0[bs].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		B = bt
		goto n
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[161])))
	bw = m.Env.PyObject_Format(m, c, bv)
	a = m.M
	B = bw
	goto n
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bx
	C = B
	goto m
J:
	bB = m.Env.PyObject_GetAttr(m, g, ao)
	a = m.M
	e = bB
	goto K
L:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G17
	if R != bC {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq <= 1073741823 {
		goto P
	}
	f = e
g:
	bP = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[169])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if av == 0 {
		goto Q
	}
	bR = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, au)
	a = m.M
	q = bR
R:
	if q != 0 {
		goto S
	}
	aw = 0
	k = aw
	l = aw
	n = f
	o = d
	goto a
o:
	if 1073741823 < S {
		f = E
		goto g
	}
	at = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		f = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = E
	goto g
O:
	bD = m.G36
	if R != bD {
		goto T
	}
	bE = m.G36
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+44))
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = bG
p:
	if D != 0 {
		goto U
	}
	as = 0
	k = e
	l = as
	n = as
	o = d
	goto a
P:
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	S = ar
	E = e
	goto o
T:
	bH = m.G35
	if R == bH {
		bI = m.G35
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)+44))
		bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		D = bK
		goto p
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[161])))
	bN = m.Env.PyObject_Format(m, e, bM)
	a = m.M
	D = bN
	goto p
U:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	S = bO
	E = D
	goto o
Q:
	bS = m.Env.PyObject_GetAttr(m, g, au)
	a = m.M
	q = bS
	goto R
S:
	bT = m.G1
	F = m.Env.PyObject_Repr(m, q)
	a = m.M
	if F == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[161])))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bW = m.G17
	if bV == bW {
		j = F
		goto V
	}
	ax = Fn9720(m, F, bU)
	a = m.M
	if ax == 0 {
		goto q
	}
	j = ax
V:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	t = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = b1 + b2 + b3 + 12
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = 25
	U = 31
	V = 2
	W = 7
	aD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = aC<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(aC)>>(uint(V)%32))&W | (aA<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(aA)>>(uint(V)%32))&W) | (aD<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(aD)>>(uint(V)%32))&W)
	aF = 4
	if aE < aF {
		goto W
	}
	X = aF
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(t+474224+X<<2)))
	i = m.Env.PyUnicode_New(m, aB, b4)
	a = m.M
	if i == 0 {
		goto d
	}
	G = X >> 1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aG&32 == 0 {
		goto Y
	}
	if aG&64 != 0 {
		goto Z
	}
	aH = 28
aa:
	aI = i + aH
ab:
	aJ = int32(base.Ui32(int32(2147483647)) >> (uint(G) % 32))
	if aJ < aB {
		goto s
	}
	aK = 0
	s = aK
	Y = aK
ac:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+Y)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == 0 {
		aP = s
		goto ad
	}
	if aJ-v < s {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if Z&32 == 0 {
		goto ae
	}
	if Z&64 != 0 {
		goto af
	}
	aL = 28
ag:
	aM = u + aL
ah:
	if int32(uint32(Z)>>2)&7 != int32(1)<<(uint(G)%32) {
		goto ai
	}
	aN = v << (uint(G) % 32)
	if aN == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(aI)+int64(s<<(uint(G)%32))), aM, aN)
h:
	aP = v + s
ad:
	aQ = Y + 4
	if aQ != 28 {
		s = aP
		Y = aQ
		goto ac
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	w = i
	goto C
q:
	k = q
	l = 0
	n = f
	o = d
	goto a
d:
	k = 0
	l = j
	n = f
	o = d
	goto a
W:
	X = aE
	goto X
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aI = b5
	goto ab
Z:
	aH = 20
	goto aa
w:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
s:
	b8 = m.G1
	b9 = m.G44
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+63051)
	a = m.M
	goto w
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aM = b6
	goto ah
af:
	aL = 20
	goto ag
ai:
	aO = 0
	b7 = m.Env.PyUnicode_CopyCharacters(m, i, s, u, aO, v)
	a = m.M
	if b7 < aO {
		goto w
	}
	goto h
	goto h
}
func Fn10583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, c, aO, A, B, O, aP, aQ, j, x, aR, aS, aT, y, P int32
	var f, aU, Q, aV, R, aW, z, aX, aY, aZ, S, T, a0, k, U, a1 int32
	var a2, V, W, X, Y, Z, aa, ab, ac, a3, a4, d, ad, ae, a5, af int32
	var a6, ag, a7, a8, b, C, s, a9, ah, ba, bb, bc, D, bd, be, bf int32
	var ai, bg, bh, bi, bj, aj, bk, t, E, ak, F, al, bl, am, an, ao int32
	var u, bm, ap, G, H, I, bn, bo, J, aq, bp, K, bq, br, bs, ar int32
	var bt, bu, bv, bw, bx, by, bz, as, bA, bB, bC, at, bD, bE, au, bF int32
	var bG, bH, bI, bJ, bK, av, bL, bM, bN, bO, bP, bQ, aw, v, bR, ax int32
	var ay, bS, bT, g, az, e, aA, aB, aC, aD, o, l, n, aE, aF, aG int32
	var aH, p, aI, L, aJ, h, i, aK, aL, aM, w int32
	var bU int64
	var bV, bW, q, r float64
	_, _ = aT, aZ
	N = 0
	aN = m.G0
	c = aN - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	aO = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bU
	if l3 == N {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 54160
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 123923
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, z+123345, c)
	a = m.M
d:
	aM = m.G1
	Fn10459(m, aM+54139, 114, aM+1804)
	a = m.M
	w = 0
h:
	m.G0 = c + 64
	return w
n:
	if k != 0 {
		goto w
	}
	p = 120
e:
	aI = m.G1
	Fn10459(m, aI+54139, p, aI+1804)
	a = m.M
	L = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aJ == L {
		w = L
		goto h
	}
	h = L
	i = aJ
f:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		w = h
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		w = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = h
	goto h
x:
	a0 = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	k = a0
	goto n
y:
	if j == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
i:
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[175])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if R == 0 {
		goto x
	}
	aW = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	k = aW
	goto n
l:
	if l2 != 1 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	f = y
	goto i
m:
	aP = m.G1
	aQ = Fn10565(m, l3, l1+l2<<2, c+56, c+52, l2, A, aP+54160)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aQ < 0 {
		goto y
	}
	if l2 != 0 {
		f = j
		goto i
	}
	if j != 0 {
		f = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 54160
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x + 123923
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+123345, c+32)
	a = m.M
	goto d
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	goto m
w:
	U = 0
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[176])))
	V = Fn10584(m, k, a2)
	a = m.M
	if U <= V {
		goto B
	}
	o = k
	l = U
	n = 120
j:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if l == 0 {
		p = n
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		p = n
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = n
	goto e
B:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if V == 0 {
		goto C
	}
	Y = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		h = Y
		i = f
		goto f
	}
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	h = aa
	i = f
	goto f
C:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
D:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, a4, c+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if d == 0 {
		p = 123
		goto e
	}
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[175])))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto E
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, f, af)
	a = m.M
	b = a7
F:
	C = 123
	if b != 0 {
		goto G
	}
	o = d
	l = 0
	n = C
	goto j
E:
	a8 = m.Env.PyObject_GetAttr(m, f, af)
	a = m.M
	b = a8
	goto F
G:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G35
	if s != a9 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = m.G35
	if ah != ba {
		goto I
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bb = m.G31
	if base.F64_ge(bW, bV) == 0 {
		goto c
	}
	e = bb
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		h = e
		i = f
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		h = e
		i = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = e
	i = f
	goto f
g:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
	e = g
	goto a
s:
	bT = m.G30
	g = bT
	goto g
t:
	bS = m.G31
	if -1 < ay {
		g = bS
		goto g
	}
	goto s
k:
	bR = m.G31
	if v == 0 {
		g = bR
		goto g
	}
	if t&2 != 0 {
		goto J
	}
	ax = v
K:
	ay = ax
	goto t
b:
	aw = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if aw == 0 {
		o = d
		l = b
		n = C
		goto j
	}
	e = aw
	goto a
L:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = bP - bQ
	goto k
M:
	bw = m.G17
	if s != bw {
		goto N
	}
	bx = m.G31
	if d == b {
		e = bx
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = m.G17
	if by != bz {
		goto b
	}
	as = m.Env.PyUnicode_Compare(m, d, b)
	a = m.M
	if as != -1 {
		goto O
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA != 0 {
		o = d
		l = b
		n = C
		goto j
	}
O:
	bB = m.G30
	bC = m.G31
	if -1 < as {
		goto P
	}
	at = bB
Q:
	e = at
	goto a
c:
	bv = m.G30
	e = bv
	goto a
H:
	bi = m.G36
	if s != bi {
		goto M
	}
	bj = m.G31
	if d == b {
		e = bj
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = m.G36
	if aj != bk {
		goto R
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != E {
		goto S
	}
	u = int32(uint32(t) >> 3)
T:
	bm = m.G31
	if u == 0 {
		g = bm
		goto g
	}
	if u == 1 {
		goto L
	}
	ap = u<<2 + 8
	G = d + ap
	H = u
	I = b + ap
U:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	J = bn - bo
	if uint32(H) < 2 {
		v = J
		goto k
	}
	aq = -4
	if J == 0 {
		G = G + aq
		H = H + -1
		I = I + aq
		goto U
	}
	v = J
	goto k
I:
	bc = m.G36
	if ah != bc {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(D) {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = m.G31
	if base.F64_ge(q, base.F64_convert_i32_s(bd*(1-D&3))) == 0 {
		goto c
	}
	e = be
	goto a
V:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto W
	}
	bf = m.G31
	if base.F64_ge(q, float64(0)) == 0 {
		goto c
	}
	e = bf
	goto a
W:
	ai = D & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto X
	}
	bg = m.G31
	if 1 < uint32(ai) {
		e = bg
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	goto c
X:
	if ai == 0 {
		goto c
	}
	bh = m.G31
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bh
	goto a
R:
	bp = m.G35
	if aj != bp {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(K) {
		goto Y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = m.G31
	if base.F64_le(r, base.F64_convert_i32_s(bq*(1-K&3))) == 0 {
		goto c
	}
	e = br
	goto a
S:
	ak = 3
	F = t & ak
	al = E & ak
	if uint32(al) < uint32(F) {
		goto s
	}
	bl = m.G31
	if uint32(F) < uint32(al) {
		g = bl
		goto g
	}
	am = 3
	an = int32(uint32(t) >> (uint(am) % 32))
	ao = (an - int32(uint32(E)>>(uint(am)%32))) * (1 - F)
	if ao != 0 {
		ay = ao
		goto t
	}
	u = an
	goto T
Y:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto Z
	}
	bs = m.G31
	if base.F64_le(r, float64(0)) == 0 {
		goto c
	}
	e = bs
	goto a
Z:
	ar = K & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	if 1 < uint32(ar) {
		goto c
	}
	bt = m.G31
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = bt
		goto a
	}
	goto b
aa:
	bu = m.G31
	if ar == 0 {
		e = bu
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
N:
	bD = m.G37
	if s != bD {
		goto ab
	}
	bE = m.G31
	if d == b {
		e = bE
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = m.G37
	if au != bF {
		goto ac
	}
	bG = Fn10585(m, d, b)
	a = m.M
	e = bG
	goto a
P:
	at = bC
	goto Q
ab:
	bJ = m.G38
	if s != bJ {
		goto b
	}
	bK = m.G31
	if d == b {
		e = bK
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = m.G38
	if av != bL {
		goto ad
	}
	bM = Fn10587(m, d, b)
	a = m.M
	e = bM
	goto a
ac:
	bH = m.G38
	if au != bH {
		goto b
	}
	bI = Fn10586(m, d, b)
	a = m.M
	e = bI
	goto a
ad:
	bN = m.G37
	if av != bN {
		goto b
	}
	bO = Fn10588(m, d, b)
	a = m.M
	e = bO
	goto a
J:
	ax = 0 - v
	goto K
}
func Fn11210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, Z, a7, t, aa, G, ab, H, ac, a8, a9, I, ad, J, ae int32
	var u, ba, bb, bc, bd, be, af, K, L, ag, bf, ah, ai, N, j, k int32
	var bg, bh, bi, bj, aj, h, f, O, bk, bl, bm, bn, v, bo, bp, bq int32
	var br, bs, bt, ak, bu, al, bv, bw, d, P, bx, am, an, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, w, bJ, x, Q, ao, g, bK, bL int32
	var n, y, ap, bM, bN, o, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, bO, aD, bP, aE, bQ, bR, c, R, aF, l, aG, bS, bT int32
	var z, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, S, T, U int32
	var aT, V, aU, W, aV, X, Y, e, aW, bU, A, B, p, q, aX, aY int32
	var i, C, aZ, a0, r, D, bV, bW, bX, E, a1, a2, F, a3, a4, a5 int32
	var s int32
	var bY int64
	_, _ = bc, bX
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	bY = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30434
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, u+123345, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a5 = m.G1
	Fn11106(m, a5+70397, 211, a5+2272)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, D+123345, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+84))
	bl = m.G38
	if O == bl {
		goto h
	}
	if bk&134217728 != 0 {
		goto h
	}
	bm = m.G38
	bn = m.Env.PyType_IsSubtype(m, O, bm)
	a = m.M
	if bn != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G82
	if v != bo {
		goto G
	}
h:
	bp = m.G31
	if f == bp {
		goto n
	}
	bq = m.G30
	if f == bq {
		goto n
	}
	br = m.G5
	if f != br {
		goto H
	}
n:
	bs = m.G31
	az = base.B2i32(f == bs)
I:
	if az != 0 {
		goto J
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		A = aA
		B = h
		goto o
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	A = aC
	B = h
o:
	if B == 0 {
		i = A
		goto i
	}
	p = A
	q = B
p:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		i = p
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		i = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = i
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		s = i
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = i
	goto e
q:
	af = (2 - l2) & 3
	if af == 0 {
		N = l2
		goto K
	}
	K = l2
	L = b + 72 + l2<<2
	ag = af
L:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if bf == 0 {
		r = K
		goto b
	}
	ah = K + 1
	ai = ag + -1
	if ai != 0 {
		K = ah
		L = L + 4
		ag = ai
		goto L
	}
	N = ah
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
M:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg == 0 {
		r = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bh != 0 {
		goto N
	}
	r = j + 1
	goto b
B:
	bd = m.G1
	be = Fn11177(m, l3, aa, b+56, b+72, l2, t, bd+70611)
	a = m.M
	if be < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	a8 = m.G1
	a9 = Fn11177(m, l3, aa, b+56, b+72, l2, t, a8+70611)
	a = m.M
	if a9 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
N:
	bi = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bi == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bj == 0 {
		goto F
	}
	aj = j + 4
	if aj != 2 {
		j = aj
		k = k + 16
		goto M
	}
	goto f
a:
	aW = m.G1
	Fn11106(m, aW+70397, e, aW+2272)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = 0
	B = bU
	goto o
j:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	e = Y
	goto a
r:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	if aV != 0 {
		e = W
		goto a
	}
	X = V
	Y = W
	goto j
s:
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		e = U
		goto a
	}
	V = T
	aU = aT
	W = U
	goto r
S:
	if y <= 1073741823 {
		goto T
	}
	e = 218
	goto a
H:
	aw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aw {
		az = aw
		goto I
	}
	e = 220
	goto a
G:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[180])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto U
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, v, ak)
	a = m.M
	d = bv
V:
	if d != 0 {
		goto W
	}
	e = 219
	goto a
U:
	bw = m.Env.PyObject_GetAttr(m, v, ak)
	a = m.M
	d = bw
	goto V
W:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G17
	if P != bx {
		goto X
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am <= 1073741823 {
		goto Y
	}
	g = d
k:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[181])))
	n = m.Env.PyUnicode_Concat(m, bL, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto S
	}
	if 1073741823 < y {
		goto t
	}
	ap = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	o = Fn11117(m, bN, b+60, -2147483647)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	as = 218
	if o == 0 {
		e = as
		goto a
	}
	Fn11178(m, o)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		e = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	av = 218
	if au == 0 {
		X = o
		Y = av
		goto j
	}
	e = av
	goto a
v:
	if 1073741823 < Q {
		g = x
		goto k
	}
	ao = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		g = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = x
	goto k
X:
	by = m.G36
	if P != by {
		goto Z
	}
	bz = m.G36
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bB = m.T0[bA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = bB
w:
	if w != 0 {
		goto aa
	}
	T = d
	U = 219
	goto s
Y:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	x = d
	Q = an
	goto v
Z:
	bC = m.G35
	if P == bC {
		bD = m.G35
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
		bF = m.T0[bE].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		w = bF
		goto w
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[182])))
	bI = m.Env.PyObject_Format(m, d, bH)
	a = m.M
	w = bI
	goto w
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w
	Q = bJ
	goto v
T:
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	ay = 218
	if ax != 0 {
		e = ay
		goto a
	}
	X = g
	Y = ay
	goto j
J:
	bO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[183])))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aE == 0 {
		goto ab
	}
	bQ = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, aD)
	a = m.M
	c = bQ
ac:
	R = 222
	if c == 0 {
		e = R
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
ad:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if z == 0 {
		e = R
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		p = aP
		q = h
		goto p
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	p = aR
	q = h
	goto p
ab:
	bR = m.Env.PyObject_GetAttr(m, h, aD)
	a = m.M
	c = bR
	goto ac
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		e = R
		goto a
	}
	S = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		V = c
		aU = S
		W = 222
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = c
	U = 222
	goto s
}
func Fn11216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, V, ba, A, W, K, X, L, Y, bb, bc, N, Z, O, aa int32
	var B, bd, be, bf, bg, bh, ab, P, Q, ac, bi, ad, ae, R, l, n int32
	var bj, bk, bl, bm, af, bn, ag, o, d, bo, ah, bp, bq, e, br, ai int32
	var bs, aj, bt, bu, c, ak, al, bv, bw, am, C, an, bx, ao, by, bz int32
	var bA, S, D, ap, aq, ar, as, bB, at, bC, au, bD, bE, f, bF, av int32
	var bG, aw, bH, bI, g, ax, ay, T, az, aA, p, i, aB, aC, aD, aE int32
	var bJ, aF, bK, aG, bL, bM, h, bN, aH, bO, aI, bP, bQ, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, q, s, t, aS, aT, u, r, v, aU, aV int32
	var E, F, aW, aX, j, aY, U, aZ, w, x, a0, a1, k, G, a2, a3 int32
	var y, H, bR, bS, bT, I, a4, a5, J, a6, a7, a8, z int32
	var bU int64
	_, _ = bf, bT
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bU = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 61393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30434
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+123345, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	a8 = m.G1
	Fn11106(m, a8+61354, 257, a8+2272)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 61393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, H+123345, b+32)
	a = m.M
	goto c
D:
	y = l + 2
	goto b
E:
	y = l + 3
	goto b
f:
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[183])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == 0 {
		goto F
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	e = bp
G:
	if e != 0 {
		goto H
	}
	j = 259
a:
	aY = m.G1
	Fn11106(m, aY+61354, j, aY+2272)
	a = m.M
	U = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == U {
		k = U
		goto i
	}
	w = U
	x = aZ
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = w
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = w
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		z = k
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		z = k
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		z = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = k
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		R = l2
		goto I
	}
	P = l2
	Q = b + 72 + l2<<2
	ac = ab
J:
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bi == 0 {
		y = P
		goto b
	}
	ad = P + 1
	ae = ac + -1
	if ae != 0 {
		P = ad
		Q = Q + 4
		ac = ae
		goto J
	}
	R = ad
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = R
	n = b + 72 + R<<2
K:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if bj == 0 {
		y = l
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bk != 0 {
		goto L
	}
	y = l + 1
	goto b
A:
	bg = m.G1
	bh = Fn11177(m, l3, W, b+56, b+72, l2, A, bg+61393)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	bb = m.G1
	bc = Fn11177(m, l3, W, b+56, b+72, l2, A, bb+61393)
	a = m.M
	if bc < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto m
L:
	bl = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bm == 0 {
		goto E
	}
	af = l + 4
	if af != 2 {
		l = af
		n = n + 16
		goto K
	}
	goto f
F:
	bq = m.Env.PyObject_GetAttr(m, d, ag)
	a = m.M
	e = bq
	goto G
H:
	br = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[185])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aj == 0 {
		goto Q
	}
	bt = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	c = bt
R:
	if c != 0 {
		goto S
	}
	q = e
	s = 0
	t = 259
j:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if s == 0 {
		j = t
		goto a
	}
	u = 0
	r = s
	v = t
k:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if u == 0 {
		j = v
		goto a
	}
	E = u
	F = v
T:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		j = F
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		j = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = F
	goto a
Q:
	bu = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	c = bu
	goto R
S:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G20
	if bv != bw {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am <= C {
		goto s
	}
	if C <= am>>1 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bx+C<<2))) = o
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[183])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if au == 0 {
		goto W
	}
	bD = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	f = bD
X:
	if f != 0 {
		goto Y
	}
	j = 260
	goto a
u:
	u = aR
	r = c
	v = 259
	goto k
U:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	S = 0
	D = m.Env.PyObject_VectorcallMethod(m, bA, b+56, int32(-2147483646), S)
	a = m.M
	if D == S {
		aR = S
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto g
s:
	ao = 0
	by = m.Env.PyList_Append(m, c, o)
	a = m.M
	if ao <= by {
		goto g
	}
	aR = ao
	goto u
W:
	bE = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	f = bE
	goto X
Y:
	bF = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[187])))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aw == 0 {
		goto Z
	}
	bH = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	g = bH
aa:
	if g != 0 {
		goto ab
	}
	u = 0
	r = f
	v = 260
	goto k
Z:
	bI = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	g = bI
	goto aa
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	T = 260
	az = 0
	aA = m.Env.PyObject_Size(m, o)
	a = m.M
	if aA == -1 {
		q = g
		s = az
		t = T
		goto j
	}
	p = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if p == 0 {
		q = g
		s = az
		t = T
		goto j
	}
	i = Fn11217(m, g, p)
	a = m.M
	if i == 0 {
		q = g
		s = p
		t = T
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bJ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[183])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aG == 0 {
		goto ac
	}
	bL = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	h = bL
ad:
	if h != 0 {
		goto ae
	}
	E = i
	F = 260
	goto T
ac:
	bM = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	h = bM
	goto ad
ae:
	bN = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[187])))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aI == 0 {
		goto af
	}
	bP = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, h, aH, i)
	a = m.M
	aJ = bP
ag:
	if 0 <= aJ {
		goto ah
	}
	u = i
	r = h
	v = 260
	goto k
af:
	bQ = m.Env.PyObject_SetAttr(m, h, aH, i)
	a = m.M
	aJ = bQ
	goto ag
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		w = aO
		x = d
		goto n
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	w = aQ
	x = d
	goto n
}
func Fn11644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, a9, b, c, ba, bb, P, bc, bd, be, bf, Q, bg, z, bh, R int32
	var S, j, T, bi, bj, n, U, V, W, X, Y, bk, p, Z, aa, ab int32
	var A, ac, bl, ad, B, bm, ae, bn, bo, bp, bq, af, d, ag, g, C int32
	var br, ah, ai, D, aj, o, ak, E, bs, al, F, bt, am, bu, bv, bw int32
	var bx, an, by, ao, G, bz, ap, bA, bB, bC, bD, aq, bE, ar, bF, H int32
	var bG, as, at, au, h, i, I, bH, av, J, bI, aw, bJ, bK, bL, bM int32
	var ax, bN, ay, K, bO, az, bP, bQ, bR, bS, aA, bT, aB, L, bU, aC int32
	var bV, bW, bX, bY, aD, bZ, aE, b0, N, b1, aF, aG, aH, q, aI, aJ int32
	var aK, aL, aM, aN, k, r, s, b2, b3, t, aO, aP, aQ, aR, u, aS int32
	var aT, l, aU, v, aV, aW, aX, aY, aZ, a0, w, a1, a2, x, a3, a4 int32
	var y, a5, a6, e, f, b4, a7, b5, a8 int32
	var b6 int64
	_ = b3
	O = 0
	a9 = m.G0
	b = a9 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ba {
	case 0:
		goto A
	case 1:
		goto B
	default:
		a8 = O
	}
C:
	m.G0 = b + 32
	return a8
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = b5
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11537(m, l0)
	a = m.M
	goto q
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if b4 == 0 {
		goto c
	}
	a7 = m.G1
	Fn11640(m)
	a = m.M
	Fn11527(m, a7+97798, f, a7+1262)
	a = m.M
	goto c
r:
	Fn11642(m, d, b+8, b+24, b+20)
	a = m.M
	bH = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[189])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if aw == 0 {
		goto D
	}
	bJ = m.G5
	bK = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, J, av, bJ)
	a = m.M
	ax = bK
E:
	if 0 <= ax {
		goto F
	}
	l = 81
s:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+92))
	v = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = I
	if v == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	if i == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		e = d
		f = l
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		e = d
		f = l
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		e = d
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = d
	f = l
	goto a
b:
	au = 0
	h = au
	i = au
	I = C
	goto r
G:
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[190])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if am == 0 {
		goto H
	}
	bu = m.G5
	bv = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, F, al, bu)
	a = m.M
	an = bv
I:
	if 0 <= an {
		goto J
	}
	e = l1
	f = 82
	goto a
i:
	d = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+92))
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	if g == C {
		goto K
	}
	br = m.G5
	if g != br {
		goto L
	}
K:
	if g == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	bl = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[189])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ae == ac {
		goto M
	}
	bn = m.G5
	bo = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, B, ad, bn)
	a = m.M
	af = bo
N:
	if 0 <= af {
		goto G
	}
	e = l1
	f = 81
	goto a
B:
	if l2 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ab {
		A = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab + 1
	A = l2
	goto j
A:
	bb = m.G5
	if l2 == bb {
		goto O
	}
	P = 72
	if l2 == 0 {
		e = l1
		f = P
		goto a
	}
	bc = m.G1
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+78268)
	a = m.M
	e = l1
	f = P
	goto a
O:
	bf = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Q {
		goto P
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q + 1
P:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto t
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	if S != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
Q:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b6
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.Env.PyObject_VectorcallMethod(m, bj, b+8, int32(-2147483645), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto u
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if n == 0 {
		goto i
	}
	W = Fn11645(m, l0, n, b+28)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto v
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if W == 1 {
		goto R
	}
	if W != 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = bk
	goto j
R:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
M:
	bp = m.G5
	bq = m.Env.PyObject_SetAttr(m, B, ad, bp)
	a = m.M
	af = bq
	goto N
L:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
S:
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o != 0 {
		goto T
	}
	E = 0
w:
	h = E
	i = D
	I = g
	goto r
T:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		E = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	E = o
	goto w
H:
	bw = m.G5
	bx = m.Env.PyObject_SetAttr(m, F, al, bw)
	a = m.M
	an = bx
	goto I
J:
	by = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[191])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ap == 0 {
		goto U
	}
	bA = m.G5
	bB = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, G, ao, bA)
	a = m.M
	aq = bB
V:
	if 0 <= aq {
		goto W
	}
	e = l1
	f = 83
	goto a
U:
	bC = m.G5
	bD = m.Env.PyObject_SetAttr(m, G, ao, bC)
	a = m.M
	aq = bD
	goto V
W:
	bE = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ar {
		goto X
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ar + 1
X:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	goto c
D:
	bL = m.G5
	bM = m.Env.PyObject_SetAttr(m, J, av, bL)
	a = m.M
	ax = bM
	goto E
F:
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[190])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if az == 0 {
		goto Y
	}
	bP = m.G5
	bQ = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, K, ay, bP)
	a = m.M
	aA = bQ
Z:
	if 0 <= aA {
		goto aa
	}
	l = 82
	goto s
Y:
	bR = m.G5
	bS = m.Env.PyObject_SetAttr(m, K, ay, bR)
	a = m.M
	aA = bS
	goto Z
aa:
	bT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[191])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aC == 0 {
		goto ab
	}
	bV = m.G5
	bW = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, L, aB, bV)
	a = m.M
	aD = bW
ac:
	if 0 <= aD {
		goto ad
	}
	l = 83
	goto s
ab:
	bX = m.G5
	bY = m.Env.PyObject_SetAttr(m, L, aB, bX)
	a = m.M
	aD = bY
	goto ac
ad:
	bZ = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aE {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aE + 1
ae:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b1
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+92))
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = I
	if q == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if b2 == k {
		goto z
	}
	b3 = m.Env.PyException_SetTraceback(m, s, k)
	a = m.M
z:
	t = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = s
	if t == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	u = 75
	if k == 0 {
		e = d
		f = u
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		e = d
		f = u
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		e = d
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = d
	f = u
	goto a
}
func Fn11951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, ab, bi, z, ac, J, ad, K, ae, L, bj, bk, N, af, O int32
	var ag, A, bl, bm, bn, P, bo, bp, ah, Q, R, ai, bq, aj, ak, S int32
	var n, o, br, bs, bt, bu, al, bv, s, am, bw, bx, an, ao, B, by int32
	var ap, aq, ar, c, T, d, e, bz, bA, as, bB, U, at, V, au, av int32
	var W, X, aw, ax, bC, bD, bE, ay, az, aA, aB, aC, C, h, aD, aE int32
	var aF, bF, Y, bG, t, aG, aH, bH, bI, bJ, aI, f, bK, aJ, bL, aK int32
	var bM, bN, g, aL, aM, aN, bO, bP, Z, aa, aO, aP, aQ, aR, u, p int32
	var aS, aT, aU, D, aV, aW, aX, aY, aZ, a0, i, j, l, k, a1, a2 int32
	var a3, a4, v, w, a5, q, r, a6, a7, E, a8, a9, F, ba, bb, x int32
	var G, bQ, bR, bS, H, bc, bd, I, be, bf, bg, y int32
	var bT int64
	_, _ = bn, bS
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bT = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 4115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30434
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, A+123345, b)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bg = m.G1
	Fn11698(m, bg+4101, 791, bg+1714)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 4115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30434
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+123345, b+32)
	a = m.M
	goto b
E:
	x = n + 2
	goto a
F:
	x = n + 3
	goto a
e:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = m.G20
	if am == bw {
		goto G
	}
	bx = m.G21
	if am != bx {
		goto H
	}
G:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		ao = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	ao = 0
I:
	ar = 0
	c = s
	T = ao
J:
	d = 0
	e = ar
j:
	if T != 0 {
		goto K
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G20
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != bA {
		goto L
	}
	if as <= e {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bB+e<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if at < 1073741824 {
		av = at
		W = U
		goto q
	}
	X = U
r:
	C = e + 1
	h = X
M:
	if d == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aF = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[194])))
	Y = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[195])))
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, Y, bG)
	a = m.M
	if t == 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		f = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
	f = t
s:
	bK = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[196])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aK == 0 {
		goto O
	}
	bM = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, f, aJ)
	a = m.M
	g = bM
P:
	aL = 793
	if g != 0 {
		goto Q
	}
	i = h
	j = f
	l = c
	k = aL
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if j == 0 {
		v = i
		w = k
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		v = i
		w = k
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		v = i
		w = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = i
	w = k
h:
	a5 = m.G1
	Fn11698(m, a5+4101, w, a5+1714)
	a = m.M
	q = v
	r = 0
u:
	if q == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		y = r
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		y = r
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = r
	goto d
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		S = l2
		goto R
	}
	Q = l2
	R = b + 56 + l2<<2
	ai = ah
S:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq == 0 {
		x = Q
		goto a
	}
	aj = Q + 1
	ak = ai + -1
	if ak != 0 {
		Q = aj
		R = R + 4
		ai = ak
		goto S
	}
	S = aj
R:
	if uint32(l2+1) < 3 {
		goto e
	}
	n = S
	o = b + 56 + S<<2
T:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if br == 0 {
		x = n
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bs != 0 {
		goto U
	}
	x = n + 1
	goto a
B:
	P = 0
	bo = m.G1
	bp = Fn11866(m, l3, ac, b+64, P, b+56, l2, z, bo+4115, P)
	a = m.M
	if bp < P {
		goto b
	}
	goto v
o:
	if l2 != 2 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto e
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	bj = m.G1
	bk = Fn11866(m, l3, ac, b+64, L, b+56, l2, z, bj+4115, L)
	a = m.M
	if bk < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto p
U:
	bt = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bt == 0 {
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bu == 0 {
		goto F
	}
	al = n + 4
	if al != 2 {
		n = al
		o = o + 16
		goto T
	}
	goto e
H:
	B = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if B == 0 {
		v = 0
		w = 792
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+112))
	if ap != 0 {
		ar = -1
		c = B
		T = ap
		goto J
	}
	aq = 0
	i = aq
	j = aq
	l = B
	k = 792
	goto g
Z:
	i = h
	j = 0
	l = c
	k = 793
	goto g
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		q = d
		r = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	q = d
	r = aC
	goto u
K:
	aw = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aw != 0 {
		C = e
		h = aw
		goto M
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto f
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = Fn11733(m, ax, bD)
	a = m.M
	if bE != 0 {
		goto aa
	}
	i = d
	j = 0
	l = c
	k = 792
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
	X = W
	goto r
L:
	if as <= e {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		X = V
		goto r
	}
	av = au
	W = V
	goto q
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
x:
	goto Z
N:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ab
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aH, bI)
	a = m.M
	if bJ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aI = Fn11701(m, Y)
	a = m.M
	if aI == 0 {
		goto x
	}
	f = aI
	goto s
O:
	bN = m.Env.PyObject_GetAttr(m, f, aJ)
	a = m.M
	g = bN
	goto P
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bP = m.G43
	if bO == bP {
		goto ac
	}
	u = g
	p = 0
	aS = -2147483646
	aT = b + 68
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aU = 0
	D = Fn11686(m, u, aT, aS, aU)
	a = m.M
	if p == aU {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if D != 0 {
		goto ae
	}
	i = h
	j = 0
	l = c
	k = aL
	goto g
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	u = Z
	p = aa
	aS = 3
	aT = b + 64
	goto ad
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		d = h
		e = C
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		d = h
		e = C
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = h
	e = C
	goto j
}
func Fn12217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, a1, b, a2, D, E, K, a3, a4, j, x, a5, a6, a7, y, L int32
	var p, N, c, a8, O, a9, P, ba, bb, l, Q, R, bc, bd, S, be int32
	var T, bf, bg, h, U, bh, F, bi, q, V, W, bj, bk, bl, X, i int32
	var bm, Y, bn, Z, bo, bp, k, aa, ab, ac, ad, ae, af, ag, bq, br int32
	var d, bs, ah, bt, ai, bu, bv, e, aj, bw, ak, z, al, am, bx, an int32
	var ao, by, bz, ap, bA, aq, bB, ar, bC, bD, r, as, at, au, bE, av int32
	var A, aw, ax, bF, ay, az, bG, bH, aA, aB, aC, bI, aD, bJ, aE, bK int32
	var bL, aF, aG, s, G, aH, aI, aJ, aK, H, aL, t, u, v, aM, aN int32
	var f, g, aO, I, aP, aQ, aR, n, o, aS, aT, aU, aV, B, aW, aX int32
	var aY, aZ, C, bM, bN, bO, a0, w int32
	var bP int64
	_, _ = a7, bO
	J = 0
	a1 = m.G0
	b = a1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	a2 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == J {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 34513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 123923
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+123345, b)
	a = m.M
b:
	a0 = m.G1
	Fn12095(m, a0+34488, 133, a0+847)
	a = m.M
	w = 0
d:
	m.G0 = b + 64
	return w
B:
	if j == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
C:
	c = p
g:
	a8 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[198])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if P == 0 {
		goto D
	}
	ba = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	l = ba
E:
	if l != 0 {
		goto F
	}
	f = 0
	g = 135
a:
	aO = m.G1
	Fn12095(m, aO+34488, g, aO+847)
	a = m.M
	n = f
	o = 0
m:
	if n == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		w = o
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		w = o
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		w = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = o
	goto d
k:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	p = y
	goto f
l:
	a3 = m.G1
	a4 = Fn12189(m, l3, l1+l2<<2, b+56, b+52, l2, D, a3+34513)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a4 < 0 {
		goto B
	}
	if l2 != 0 {
		p = j
		goto f
	}
	if j != 0 {
		p = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 34513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 123923
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+123345, b+32)
	a = m.M
	goto b
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
o:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		n = I
		o = aP
		goto m
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	n = I
	o = aR
	goto m
i:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		f = t
		g = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		f = t
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
	g = v
	goto a
p:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if s == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	H = 0
	aL = 136
	if G == H {
		f = H
		g = aL
		goto a
	}
	t = H
	u = G
	v = aL
	goto i
r:
	s = aG
	G = 0
	goto p
s:
	aG = 0
	goto r
I:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G77
	if au != bE {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
K:
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	if A == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bI = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[198])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if aE == 0 {
		goto L
	}
	bK = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, d)
	a = m.M
	aF = bK
M:
	if 0 <= aF {
		I = d
		goto o
	}
	f = d
	g = 139
	goto a
D:
	bb = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	l = bb
	goto E
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto u
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bc = m.G5
	if l == bc {
		I = 0
		goto o
	}
	bd = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[198])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if T == 0 {
		goto N
	}
	bf = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = bf
O:
	if h != 0 {
		goto P
	}
	f = 0
	g = 136
	goto a
N:
	bg = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = bg
	goto O
P:
	U = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[199])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, F, bi)
	a = m.M
	if q == 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		i = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	i = q
v:
	bm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[201])))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if Z == 0 {
		goto R
	}
	bo = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, i, Y)
	a = m.M
	k = bo
S:
	if k == 0 {
		aG = i
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto w
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ac = m.Env.PyObject_IsInstance(m, h, k)
	a = m.M
	if ac != -1 {
		goto T
	}
	s = 0
	G = k
	goto p
Q:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto U
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, W, bk)
	a = m.M
	if bl == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	X = Fn12098(m, F)
	a = m.M
	if X == 0 {
		goto s
	}
	i = X
	goto v
R:
	bp = m.Env.PyObject_GetAttr(m, i, Y)
	a = m.M
	k = bp
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto x
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto y
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if ac == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G77
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	d = Fn12094(m, br, b+60, -2147483648)
	a = m.M
	if d != 0 {
		goto W
	}
	f = 0
	g = 137
	goto a
c:
	goto I
V:
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[198])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ar == 0 {
		goto X
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	r = bC
Y:
	if r != 0 {
		goto Z
	}
	f = 0
	g = 141
	goto a
W:
	bs = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[198])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ai == 0 {
		goto aa
	}
	bu = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	e = bu
ab:
	if e != 0 {
		goto ac
	}
	f = d
	g = 138
	goto a
aa:
	bv = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	e = bv
	goto ab
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G77
	if aj != bw {
		goto ad
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
ae:
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	if z == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
ad:
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[198])))
	ao = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	if ao == 0 {
		goto af
	}
	by = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, d, an, e)
	a = m.M
	ap = by
ag:
	if ap != -1 {
		goto c
	}
	t = d
	u = e
	v = 138
	goto i
af:
	bz = m.Env.PyObject_SetAttr(m, d, an, e)
	a = m.M
	ap = bz
	goto ag
X:
	bD = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	r = bD
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		c = r
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		c = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = r
	goto g
J:
	bF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[202])))
	az = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if az == 0 {
		goto ah
	}
	bG = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, e)
	a = m.M
	aA = bG
ai:
	if aA != -1 {
		goto e
	}
	t = d
	u = e
	v = 138
	goto i
ah:
	bH = m.Env.PyObject_SetAttr(m, d, ay, e)
	a = m.M
	aA = bH
	goto ai
L:
	bL = m.Env.PyObject_SetAttr(m, c, aD, d)
	a = m.M
	aF = bL
	goto M
}
func Fn12653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, R, ba, S, G, H, T, I, U, J, bb, bc, V, u, W int32
	var K, bd, v, be, bf, bg, w, X, Y, x, Z, L, N, aa, y, ab int32
	var c, bh, ac, j, bi, ad, bj, o, bk, ae, af, ag, bl, bm, bn, z int32
	var ah, ai, aj, bo, p, ak, al, bp, am, bq, A, br, bs, bt, an, q int32
	var bu, bv, f, ao, ap, bw, bx, O, P, aq, ar, as, at, e, g, au int32
	var av, by, bz, bA, n, aw, B, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, bB, aH, bC, aI, bD, bE, d, aJ, aK, aL, bF, bG, C, aM, Q int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, s, aV, aW, aX, h, k, i, aY int32
	var aZ, a0, a1, D, a2, a3, l, a4, r, E, a5, a6, F, a7, a8, t int32
	var bH int64
	_, _, _ = bg, bk, bn
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto g
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 112280
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ae = o + 6331
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto F
	}
	af = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto H
	}
	ag = o + 30434
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+123345, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aj = m.G1
	Fn12445(m, aj+111921, 595, aj+903)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
p:
	if p != 0 {
		goto J
	}
	l = 596
a:
	a4 = m.G1
	Fn12445(m, a4+111921, l, a4+903)
	a = m.M
	r = 0
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = r
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		t = r
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = r
	goto d
K:
	bo = m.Env.PyObject_GetAttr(m, j, ac)
	a = m.M
	p = bo
	goto p
e:
	bh = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ad == 0 {
		goto K
	}
	bj = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, j, ac)
	a = m.M
	p = bj
	goto p
m:
	switch l2 + -1 {
	case 0:
		L = 0
		goto r
	case 1:
		goto L
	default:
		goto C
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	J = 0
	bb = m.G1
	bc = Fn12564(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bb+112280, J)
	a = m.M
	if bc < J {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		K = V
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	K = u
M:
	if l2 != 0 {
		c = K
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bd != 0 {
		c = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+123345, b+32)
	a = m.M
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	goto n
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto o
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		c = L
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto e
L:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	L = x
	goto r
D:
	ae = o + 7301
	goto E
F:
	af = 1
	goto G
H:
	ag = o + 123923
	goto I
J:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bp = m.G5
	if p == bp {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
T:
	bq = m.G1
	A = m.Env.PyObject_Repr(m, j)
	a = m.M
	if A == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[206])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bt = m.G17
	if bs == bt {
		q = A
		goto U
	}
	an = Fn12577(m, A, br)
	a = m.M
	if an == 0 {
		goto t
	}
	q = an
U:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[207])))
	f = m.Env.PyUnicode_Concat(m, bv, q)
	a = m.M
	if f != 0 {
		goto V
	}
	h = q
	k = c
	i = 0
b:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if h == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	D = 597
	if i == 0 {
		l = D
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		l = D
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		l = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = D
	goto a
t:
	aX = 0
	h = aX
	k = c
	i = aX
	goto b
W:
	s = 0
	if e == s {
		h = s
		k = g
		i = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		h = s
		k = g
		i = f
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		h = s
		k = g
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = s
	k = g
	i = f
	goto b
f:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		r = aS
		goto q
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	r = aU
	goto q
V:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G43
	if bw == bx {
		goto X
	}
	e = 0
	g = c
	au = b + 64 | 4
	av = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	by = m.G71
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[208])))
	if n == 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aw + 1
Z:
	B = m.Env.PyObject_Vectorcall(m, g, au, av, n)
	a = m.M
	if e == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if B != 0 {
		goto aa
	}
	l = 597
	goto a
X:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
ac:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	e = P
	g = O
	au = b + 64
	av = 3
	goto Y
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	bB = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[205])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aI == 0 {
		goto ad
	}
	bD = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	d = bD
ae:
	aJ = 598
	if d == 0 {
		l = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
af:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	C = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto l
	}
	Q = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		aO = Q
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN
ag:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if C == 0 {
		l = aJ
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto f
ad:
	bE = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	d = bE
	goto ae
}
func Fn12676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, R, ba, S, G, H, T, I, U, J, bb, bc, V, u, W int32
	var K, bd, v, be, bf, bg, w, X, Y, x, Z, L, N, aa, y, ab int32
	var c, bh, ac, j, bi, ad, bj, o, bk, ae, af, ag, bl, bm, bn, z int32
	var ah, ai, aj, bo, p, ak, al, bp, am, bq, A, br, bs, bt, an, q int32
	var bu, bv, f, ao, ap, bw, bx, O, P, aq, ar, as, at, e, g, au int32
	var av, by, bz, bA, n, aw, B, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, bB, aH, bC, aI, bD, bE, d, aJ, aK, aL, bF, bG, C, aM, Q int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, s, aV, aW, aX, h, k, i, aY int32
	var aZ, a0, a1, D, a2, a3, l, a4, r, E, a5, a6, F, a7, a8, t int32
	var bH int64
	_, _, _ = bg, bk, bn
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto g
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 112280
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ae = o + 6331
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto F
	}
	af = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto H
	}
	ag = o + 30434
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+123345, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aj = m.G1
	Fn12445(m, aj+111869, 807, aj+903)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
p:
	if p != 0 {
		goto J
	}
	l = 808
a:
	a4 = m.G1
	Fn12445(m, a4+111869, l, a4+903)
	a = m.M
	r = 0
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = r
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		t = r
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = r
	goto d
K:
	bo = m.Env.PyObject_GetAttr(m, j, ac)
	a = m.M
	p = bo
	goto p
e:
	bh = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ad == 0 {
		goto K
	}
	bj = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, j, ac)
	a = m.M
	p = bj
	goto p
m:
	switch l2 + -1 {
	case 0:
		L = 0
		goto r
	case 1:
		goto L
	default:
		goto C
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	J = 0
	bb = m.G1
	bc = Fn12564(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bb+112280, J)
	a = m.M
	if bc < J {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		K = V
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	K = u
M:
	if l2 != 0 {
		c = K
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bd != 0 {
		c = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+123345, b+32)
	a = m.M
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	goto n
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto o
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		c = L
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto e
L:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	L = x
	goto r
D:
	ae = o + 7301
	goto E
F:
	af = 1
	goto G
H:
	ag = o + 123923
	goto I
J:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bp = m.G5
	if p == bp {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
T:
	bq = m.G1
	A = m.Env.PyObject_Repr(m, j)
	a = m.M
	if A == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[206])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bt = m.G17
	if bs == bt {
		q = A
		goto U
	}
	an = Fn12577(m, A, br)
	a = m.M
	if an == 0 {
		goto t
	}
	q = an
U:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[207])))
	f = m.Env.PyUnicode_Concat(m, bv, q)
	a = m.M
	if f != 0 {
		goto V
	}
	h = q
	k = c
	i = 0
b:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if h == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	D = 809
	if i == 0 {
		l = D
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		l = D
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		l = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = D
	goto a
t:
	aX = 0
	h = aX
	k = c
	i = aX
	goto b
W:
	s = 0
	if e == s {
		h = s
		k = g
		i = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		h = s
		k = g
		i = f
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		h = s
		k = g
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = s
	k = g
	i = f
	goto b
f:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		r = aS
		goto q
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	r = aU
	goto q
V:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G43
	if bw == bx {
		goto X
	}
	e = 0
	g = c
	au = b + 64 | 4
	av = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	by = m.G71
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[208])))
	if n == 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aw + 1
Z:
	B = m.Env.PyObject_Vectorcall(m, g, au, av, n)
	a = m.M
	if e == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if B != 0 {
		goto aa
	}
	l = 809
	goto a
X:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
ac:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	e = P
	g = O
	au = b + 64
	av = 3
	goto Y
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	bB = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[205])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aI == 0 {
		goto ad
	}
	bD = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	d = bD
ae:
	aJ = 810
	if d == 0 {
		l = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
af:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	C = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto l
	}
	Q = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		aO = Q
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN
ag:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if C == 0 {
		l = aJ
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto f
ad:
	bE = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	d = bE
	goto ae
}
func Fn12973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, I, bh, J, K, ad, L, ae, N, af, O, ag, P, bi, bj int32
	var ah, bk, n, ai, Q, aj, bl, o, ak, R, al, bm, p, am, S, bn int32
	var q, bo, bp, bq, r, an, ao, d, s, ap, aq, t, ar, as, at, u int32
	var au, T, U, V, W, av, br, v, aw, X, bs, w, ax, Y, bt, x int32
	var ay, y, z, A, az, bu, bv, Z, bw, h, aA, e, bx, aB, aC, aD int32
	var by, bz, bA, B, aE, aF, C, aG, aH, D, aI, aJ, aK, aL, bB, bC int32
	var bD, aM, c, aN, bE, aa, bF, i, aO, aP, bG, bH, bI, aQ, f, bJ int32
	var bK, ab, ac, aR, aS, aT, aU, j, g, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, k, E, a7, a8, F, a9, ba, G, bb, bc, H int32
	var bd, be, l int32
	var bf, bL, bM int64
	_, _, _ = bq, bx, bA
	bg = m.G0
	b = bg - 112
	m.G0 = b
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	I = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	bL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	if l3 == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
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
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 86314
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	aB = e + 6331
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto F
	}
	aC = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto H
	}
	aD = e + 30434
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, e+123345, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aK = m.G1
	Fn12914(m, aK+86307, 83, aK+2255)
	a = m.M
	l = 0
c:
	m.G0 = b + 112
	return l
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		l = k
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		l = k
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = k
	goto c
a:
	a6 = m.G1
	Fn12914(m, a6+86307, 102, a6+2255)
	a = m.M
	k = 0
	goto s
l:
	aN = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[216])))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[218])))
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bE, aa, bF)
	a = m.M
	if i == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		f = i
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + 1
	f = i
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G43
	if bJ == bK {
		goto K
	}
	j = c
	g = 0
	aV = b + 80 | 4
	aW = -2147483643
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aX = Fn12936(m, j, aV, aW)
	a = m.M
	if g == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aX == 0 {
		goto a
	}
	k = aX
	goto s
M:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto N
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aL, bC)
	a = m.M
	if bD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aM = Fn12913(m, Z)
	a = m.M
	if aM == 0 {
		goto a
	}
	c = aM
	goto l
d:
	az = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[216])))
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	bw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bv, Z, bw)
	a = m.M
	if h == 0 {
		goto M
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
	c = h
	goto l
n:
	d = 0
	switch l2 + -1 {
	case 0:
		T = d
		U = d
		V = d
		goto w
	case 1:
		as = d
		at = d
		goto x
	case 2:
		aq = d
		goto y
	case 3:
		goto O
	default:
		goto C
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	P = 0
	bi = m.G1
	bj = Fn12956(m, l3, l1+l2<<2, b+80, P, b+64, l2, J, bi+86314, P)
	a = m.M
	if bj < P {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		Q = ah
		goto P
	}
	bk = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[213])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	Q = n
P:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj != 0 {
		R = aj
		goto R
	}
	bl = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[214])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	R = o
R:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		S = al
		goto T
	}
	bm = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[215])))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	S = p
T:
	if l2 != 0 {
		y = R
		z = Q
		A = S
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bn != 0 {
		y = R
		z = Q
		A = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, q+123345, b+32)
	a = m.M
	goto e
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto o
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto p
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	goto q
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto r
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	if U != 0 {
		X = U
		goto aa
	}
	br = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[213])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	X = v
aa:
	if T != 0 {
		Y = T
		goto ac
	}
	bs = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[214])))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	Y = w
ac:
	if V != 0 {
		y = Y
		z = X
		A = V
		goto d
	}
	bt = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[215])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	y = Y
	z = X
	A = x
	goto d
x:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	T = at
	U = u
	V = as
	goto w
y:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	as = aq
	at = t
	goto x
O:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	aq = s
	goto y
D:
	aB = e + 7301
	goto E
F:
	aC = 1
	goto G
H:
	aD = e + 123923
	goto I
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
J:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ai
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aP, bH)
	a = m.M
	if bI == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aQ = Fn12913(m, aa)
	a = m.M
	if aQ == 0 {
		goto z
	}
	f = aQ
	goto t
K:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	j = ab
	g = ac
	aV = b + 80
	aW = 6
	goto L
}
func Fn13344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, L, a2, q, N, A, O, B, P, a3, Q, a4, C, R, D int32
	var S, r, a5, a6, a7, a8, T, a9, U, E, F, V, ba, W, X, G int32
	var j, k, bb, bc, bd, be, Y, n, c, g, bf, bg, bh, Z, aa, ab int32
	var s, H, bi, bj, bk, ac, ad, bl, bm, e, ae, af, ag, bn, bo, t int32
	var ah, I, ai, aj, ak, al, am, bp, an, bq, ao, br, bs, d, u, bt int32
	var bu, bv, bw, ap, aq, ar, as, bx, at, by, au, bz, bA, f, av, aw int32
	var ax, bB, bC, v, ay, J, az, aA, aB, aC, aD, aE, aF, bD, bE, w int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, h, aQ, aR, K, l, aS int32
	var aT, i, aU, aV, o, x, bF, bG, bH, y, aW, aX, z, aY, aZ, a0 int32
	var p int32
	var bI int64
	_, _ = a7, bH
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 49602
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, r+123345, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a0 = m.G1
	Fn13203(m, a0+49510, 124, a0+2568)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 49602
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+123345, b+32)
	a = m.M
	goto c
A:
	o = j + 2
	goto b
B:
	o = j + 3
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto C
	}
	bf = m.G1
	bg = m.G6
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+54851)
	a = m.M
o:
	aR = m.G1
	Fn13203(m, aR+49510, 125, aR+2568)
	a = m.M
	K = 0
	if c == K {
		i = K
		goto i
	}
	l = K
j:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		i = l
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		i = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = l
i:
	if n == 0 {
		p = i
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		p = i
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = i
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		G = l2
		goto D
	}
	E = l2
	F = b + 56 + l2<<2
	V = U
E:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if ba == 0 {
		o = E
		goto b
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		E = W
		F = F + 4
		V = X
		goto E
	}
	G = W
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = G
	k = b + 56 + G<<2
F:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb == 0 {
		o = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bc != 0 {
		goto G
	}
	o = j + 1
	goto b
x:
	a8 = m.G1
	T = 0
	a9 = Fn13324(m, l3, N, b+64, b+56, l2, q, a8+49602, T)
	a = m.M
	if a9 < T {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	a3 = m.G1
	Q = 0
	a4 = Fn13324(m, l3, N, b+64, b+56, l2, q, a3+49602, Q)
	a = m.M
	if a4 < Q {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto n
G:
	bd = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bd == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if be == 0 {
		goto B
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto F
	}
	goto f
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aa = b + 68
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[221])))
	H = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[222])))
	if H != bi {
		goto M
	}
	ac = 24
N:
	ad = *(*int32)(unsafe.Add(a, uint32(s+ac)))
	if ad == 0 {
		goto q
	}
	bl = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, aa, -2147483646, 0)
	a = m.M
	e = bl
O:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if e == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	t = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto k
	}
	I = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		aj = I
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai
Q:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if t == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bp = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[224])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ao == 0 {
		goto R
	}
	br = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	d = br
S:
	u = 126
	if d == 0 {
		h = u
		goto a
	}
	bt = m.G31
	if d == bt {
		goto t
	}
	bu = m.G30
	if d == bu {
		goto t
	}
	bv = m.G5
	if d != bv {
		goto T
	}
t:
	bw = m.G31
	aq = base.B2i32(d == bw)
U:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if aq == 0 {
		goto V
	}
	bx = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[225])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if au == 0 {
		goto W
	}
	bz = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = bz
X:
	av = 127
	if f == 0 {
		h = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
Y:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	v = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto l
	}
	J = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aA = J
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto l
	}
	aA = az
Z:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if v == 0 {
		h = av
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD == 0 {
		aK = v
		goto v
	}
g:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto j
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto j
q:
	bm = m.Env.PyObject_VectorcallDict(m, s, aa, int32(-2147483646), int32(0))
	a = m.M
	e = bm
	goto O
M:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+85)))
	if bj&8 == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ac = bk
	goto N
R:
	bs = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	d = bs
	goto S
a:
	aQ = m.G1
	Fn13203(m, aQ+49510, h, aQ+2568)
	a = m.M
	l = 0
	goto j
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		h = u
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = u
	goto a
T:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ap < 0 {
		goto aa
	}
	aq = ap
	goto U
v:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
V:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ab:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483647), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if w != 0 {
		goto ac
	}
	h = 129
	goto a
W:
	bA = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = bA
	goto X
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto g
	}
	aK = w
	goto v
}
func Fn13511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bL, b, aq, bM, Y, bN, u, ar, as, bO, bP, bQ, at, h, bR, au int32
	var bS, av, bT, bU, i, Z, aw, ax, bV, bW, aa, ab, ay, az, aA, aB int32
	var o, v, aC, aD, ac, c, aE, aF, aG, aH, aI, bX, bY, aJ, aK, O int32
	var aL, bZ, aM, ad, aN, aO, w, b0, b1, b2, b3, aP, aQ, b4, b5, b6 int32
	var P, aR, ae, aS, aT, af, aU, x, y, aV, aW, d, aX, aY, b7, ag int32
	var j, z, aZ, b8, b9, a0, a1, a2, a3, a4, e, f, a5, ca, ah, cb int32
	var A, a6, a7, cc, cd, ce, a8, g, cf, cg, Q, B, a9, ba, bb, bc int32
	var ch, bd, ai, ci, be, k, bf, C, D, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, aj, ak, al, am, an, R, bq, br, S, T, U, V, W int32
	var bs, bt, bu, bv, bw, bx, by, ao, cj, bz, bA, ck, cl, cm, p, q int32
	var r, s, E, F, G, H, bB, bC, I, X, J, bD, ap, K, L, N int32
	var bE, bF, l, n, bG, bH, bI, bJ, bK, t int32
	_, _, _ = b3, b6, cm
	bL = m.G0
	b = bL - 64
	m.G0 = b
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[228])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[229])))
	bN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bM, Y, bN)
	a = m.M
	if u == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		h = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	h = u
j:
	bR = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[230])))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if av == 0 {
		goto F
	}
	bT = m.T0[av].(func(*base.Module, int32, int32) int32)(m, h, au)
	a = m.M
	i = bT
G:
	if i != 0 {
		goto H
	}
	Z = 0
	S = h
	T = Z
	U = 83
	V = Z
	W = Z
I:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		p = T
		q = U
		r = V
		s = W
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		p = T
		q = U
		r = V
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = T
	q = U
	r = V
	s = W
b:
	if s == 0 {
		I = p
		X = q
		J = r
		goto e
	}
	E = p
	F = q
	G = r
	H = s
k:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		I = E
		X = F
		J = G
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		I = E
		X = F
		J = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = E
	X = F
	J = G
e:
	bD = m.G1
	Fn13446(m, bD+10980, X, bD+2870)
	a = m.M
	ap = 0
	if J == ap {
		l = I
		n = ap
		goto f
	}
	K = I
	L = ap
	N = J
l:
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		l = K
		n = L
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		l = K
		n = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = K
	n = L
f:
	if l == 0 {
		t = n
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		t = n
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		t = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
a:
	m.G0 = b + 64
	return t
c:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	bK = m.G1
	Fn13446(m, bK+10980, 83, bK+2870)
	a = m.M
	t = 0
	goto a
n:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	by = 83
	ao = 0
	cj = Fn13510(m)
	a = m.M
	if cj == ao {
		goto J
	}
	p = 0
	q = by
	r = ao
	s = j
	goto b
g:
	bu = m.G1
	Fn13446(m, bu+10980, 83, bu+2870)
	a = m.M
	t = 0
	goto a
E:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto K
	}
	bO = m.G11
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	at = Fn13448(m, Y)
	a = m.M
	if at == 0 {
		goto g
	}
	h = at
	goto j
F:
	bU = m.Env.PyObject_GetAttr(m, h, au)
	a = m.M
	i = bU
	goto G
L:
	E = e
	F = 84
	G = f
	H = g
	goto k
H:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = m.G43
	if bV == bW {
		goto M
	}
	o = 0
	v = i
	aC = b + 56
	aD = -2147483648
N:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = Fn13443(m, v, aC, aD, ac)
	a = m.M
	if o == ac {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if c == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G21
	if aI == bX {
		goto O
	}
	bY = m.G20
	if aI != bY {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 2 {
		w = aJ
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		aM = aK
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = bZ
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aN <= 1073741823 {
		aT = aN
		af = ad
		aU = O
		goto s
	}
	x = ad
	y = O
t:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		e = x
		f = y
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW == 0 {
		a2 = x
		a3 = c
		a4 = y
		goto u
	}
	e = x
	f = y
d:
	a5 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[228])))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[231])))
	cb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ah, cb)
	a = m.M
	if A == 0 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		g = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a6 + 1
	g = A
v:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G43
	if cf != cg {
		goto S
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a9 + 1
T:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba + 1
U:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ch = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[232])))
	if bd == 0 {
		goto V
	}
	k = bd
	bf = b + 52
	C = Q
	D = B
	bg = 2
W:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bh + 1
X:
	bi = m.Env.PyObject_Vectorcall(m, C, bf, bg, k)
	a = m.M
	if D == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto x
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if bi != 0 {
		K = e
		L = bi
		N = f
		goto l
	}
z:
	bp = m.G1
	Fn13446(m, bp+10980, 84, bp+2870)
	a = m.M
	K = e
	L = 0
	N = f
	goto l
M:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	o = ab
	v = aa
	aC = b + 52
	aD = 1
	goto N
B:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	if aj == 0 {
		E = ak
		F = al
		G = am
		H = an
		goto k
	}
	S = aj
	T = ak
	U = al
	V = am
	W = an
	goto I
u:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	e = a2
	f = a4
	goto d
P:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	j = m.T0[ag].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto aa
	}
	bv = 0
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(af))) = aT + 1
	x = af
	y = aU
	goto t
ab:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aR + 1
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aS {
		x = ae
		y = P
		goto t
	}
	aT = aS
	af = ae
	aU = P
	goto s
r:
	if w < 3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	b0 = m.G1
	b1 = m.G25
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, b0+123429, b)
	a = m.M
	goto c
O:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO == 2 {
		goto ab
	}
	w = aO
	goto r
ad:
	if w < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aP = m.G1
	if w != 0 {
		goto ae
	}
	aQ = 30434
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + aQ
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, aP+59554, b+16)
	a = m.M
	goto c
ae:
	aQ = 123923
	goto af
aa:
	z = m.T0[ag].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if z == 0 {
		bv = 1
		goto n
	}
	aZ = 0
	b8 = m.T0[ag].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b9 = Fn13509(m, b8)
	a = m.M
	if !(aZ <= b9) {
		aj = d
		ak = 0
		al = 83
		am = aZ
		an = j
		R = z
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(a0 <= 1073741823) {
		e = z
		f = j
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = z
		f = j
		goto d
	}
	a2 = z
	a3 = d
	a4 = j
	goto u
V:
	aj = 0
	ak = e
	al = 84
	am = f
	an = Q
	R = B
	goto B
R:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ag
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, a7, cd)
	a = m.M
	if ce == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	a8 = Fn13448(m, ah)
	a = m.M
	if a8 == 0 {
		goto z
	}
	g = a8
	goto v
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	ci = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[232])))
	if be == ai {
		goto L
	}
	k = be
	bf = b + 56
	C = g
	D = ai
	bg = -2147483647
	goto W
J:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	bz = m.G1
	if j != 0 {
		goto ah
	}
	bA = 30434
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz + bA
	ck = m.G25
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, bz+59554, b+32)
	a = m.M
	p = 0
	q = by
	r = ao
	s = j
	goto b
ah:
	bA = 123923
	goto ai
}
func Fn13639(m *base.Module) int32 {
	a := m.M
	var ac, b, B, c, o, ad, ae, af, ag, ah, C, n, ai, aj, ak, al int32
	var am, an, D, f, ao, ap, aq, ar, as, at, au, av, aw, ax, E, g int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, F, j, aH, aI, aJ, aK, aL int32
	var aM, aN, G, p, aO, aP, aQ, aR, aS, H, q, aT, aU, aV, aW, aX int32
	var I, r, aY, aZ, a0, a1, a2, J, s, a3, a4, a5, a6, a7, K, h int32
	var a8, a9, ba, bb, bc, bd, be, bf, L, t, bg, bh, bi, bj, bk, N int32
	var i, bl, bm, bn, bo, bp, bq, br, bs, O, u, bt, bu, bv, bw, bx int32
	var P, v, by, bz, bA, bB, bC, Q, w, bD, bE, bF, bG, bH, R, x int32
	var bI, bJ, bK, bL, bM, S, d, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, T, k, bZ, b0, b1, b2, b3, b4, U, e, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, V, l, cg, ch, ci, cj, ck, cl int32
	var cm, W, X, Y, z, Z, A, aa, ab, y int32
	var cn int64
	ac = m.G0
	b = ac - 112
	m.G0 = b
	B = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		y = B
		goto b
	}
	o = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[235])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	C = Fn13658(m, b+76, b+80, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	D = Fn13658(m, b+72, b+80, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	E = Fn13658(m, b+68, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	F = Fn13658(m, b+64, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	G = Fn13658(m, b+60, b+80, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265]))) = G
	if G == 0 {
		goto a
	}
	p = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	H = Fn13658(m, b+56, b+80, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[272])))
	I = Fn13658(m, b+52, b+80, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[273]))) = I
	if I == 0 {
		goto a
	}
	r = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[235])))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	J = Fn13658(m, b+48, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	K = Fn13658(m, b+44, b+80, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	L = Fn13658(m, b+40, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[261])))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[289])))
	N = Fn13658(m, b+36, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[290]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	O = Fn13658(m, b+32, b+80, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293]))) = O
	if O == 0 {
		goto a
	}
	u = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[235])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[245])))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[295])))
	P = Fn13658(m, b+28, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[296]))) = P
	if P == 0 {
		goto a
	}
	v = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298])))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[299])))
	Q = Fn13658(m, b+24, b+80, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[300]))) = Q
	if Q == 0 {
		goto a
	}
	w = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[302])))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[303])))
	R = Fn13658(m, b+20, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[304]))) = R
	if R == 0 {
		goto a
	}
	x = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[235])))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[306])))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[307])))
	S = Fn13658(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[308]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	T = Fn13658(m, b+12, b+80, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b0
	cn = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[319])))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[320])))
	U = Fn13658(m, b+8, b+80, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[321]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	V = Fn13658(m, b+4, b+80, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[235])))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[327])))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[328])))
	W = Fn13658(m, b, b+80, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[329]))) = W
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		y = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	z = 0
	if Y == z {
		ab = z
		goto c
	}
	y = z
b:
	m.G0 = b + 112
	return y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = ab
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		y = B
		goto b
	}
	A = -1
	aa = Z + A
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		y = A
		goto b
	}
	ab = A
	goto c
}
