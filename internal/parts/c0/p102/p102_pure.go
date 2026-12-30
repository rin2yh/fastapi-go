//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p101"
	"unsafe"
)

func Fn377(m *base.Module) int32 {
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
	R = Fn412(m, b)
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
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, N, a1, r, O, A, P, B, Q, C, a2, a3, D, R, E int32
	var S, s, a4, a5, a6, F, a7, a8, T, G, H, U, a9, V, W, I int32
	var l, n, ba, bb, bc, bd, X, be, c, e, bf, bg, bh, Y, Z, bi int32
	var aa, bj, ab, bk, bl, f, J, ac, bm, bn, ad, K, bo, ae, af, bp int32
	var bq, br, bs, bt, bu, bv, bw, ag, ah, bx, d, ai, aj, ak, al, by int32
	var bz, bA, bB, h, am, an, ao, ap, bC, aq, ar, as, at, au, av, bD int32
	var bE, aw, ax, ay, az, aA, aB, aC, aD, aE, bF, bG, o, aF, aG, t int32
	var aH, aI, u, v, aJ, aK, aL, aM, g, aN, L, aO, i, j, aP, aQ int32
	var k, w, aR, aS, p, x, bH, bI, bJ, y, aT, aU, z, aV, aW, aX int32
	var q int32
	var bK, bL, bM, aY, aZ int64
	var bN float64
	_, _ = a6, bJ
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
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
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 36915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+98279, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aX = m.G1
	Fn393(m, aX+36896, 1864, aX+1936)
	a = m.M
	q = 0
f:
	m.G0 = b + 80
	return q
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 36915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, x+98279, b+32)
	a = m.M
	goto d
D:
	p = l + 2
	goto b
E:
	p = l + 3
	goto b
g:
	be = m.G31
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == e {
		goto m
	}
	bf = m.G30
	if e == bf {
		goto m
	}
	bg = m.G5
	if e != bg {
		goto F
	}
m:
	bh = m.G31
	Z = base.B2i32(e == bh)
G:
	if Z == 0 {
		goto n
	}
	bi = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[47])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ab == 0 {
		goto H
	}
	bk = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	f = bk
I:
	J = 1866
	if f == 0 {
		g = J
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = m.G36
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	if ac != bm {
		goto J
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K&1 == 0 {
		goto K
	}
	bo = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = bo
c:
	if d == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if ak == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al == 0 {
		goto p
	}
	by = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	h = by
q:
	if h == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bC = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85])))
	if h != aq {
		goto L
	}
	as = 1
M:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if as != 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if aw != 0 {
		i = aw
		j = c
		goto h
	}
	g = 1867
a:
	aN = m.G1
	Fn393(m, aN+36896, g, aN+1936)
	a = m.M
	L = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == L {
		k = L
		goto j
	}
	i = L
	j = aO
h:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		k = i
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		k = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = k
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		q = k
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		q = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = k
	goto f
v:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto O
	}
	G = l2
	H = b + 72 + l2<<2
	U = T
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9 == 0 {
		p = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto P
	}
	I = V
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = I
	n = b + 72 + I<<2
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if ba == 0 {
		p = l
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bb != 0 {
		goto R
	}
	p = l + 1
	goto b
A:
	F = 0
	a7 = m.G1
	a8 = Fn529(m, l3, O, b+56, F, b+72, l2, r, a7+36915, F)
	a = m.M
	if a8 < F {
		goto d
	}
	goto v
k:
	if l2 != 2 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto g
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = 0
	a2 = m.G1
	a3 = Fn529(m, l3, O, b+56, C, b+72, l2, r, a2+36915, C)
	a = m.M
	if a3 < C {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
R:
	bc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bd == 0 {
		goto E
	}
	X = l + 4
	if X != 2 {
		l = X
		n = n + 16
		goto Q
	}
	goto g
F:
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto G
	}
	g = 1866
	goto a
w:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	g = aM
	goto a
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		g = v
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		g = v
		goto a
	}
	aL = u
	aM = v
	goto w
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if o != 0 {
		goto X
	}
	g = 1869
	goto a
H:
	bl = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	f = bl
	goto I
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != 0 {
		goto Z
	}
	ah = ag
aa:
	bx = m.Env.PyLong_FromLong(m, ah+-1)
	a = m.M
	d = bx
	goto c
J:
	bu = m.G35
	if ac != bu {
		goto ab
	}
	bN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bv = m.Env.PyFloat_FromDouble(m, base.F64_add(bN, float64(-1)))
	a = m.M
	d = bv
	goto c
K:
	ae = K & 2
	af = int32(uint32(K) >> 3)
	if af == 1 {
		goto Y
	}
	if af != 2 {
		goto ac
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	aY = bL<<30 | bM
	if ae != 0 {
		goto ad
	}
	aZ = aY
ae:
	bp = m.Env.PyLong_FromLongLong(m, aZ+-1)
	a = m.M
	d = bp
	goto c
ac:
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	d = bt
	goto c
ad:
	aZ = 0 - aY
	goto ae
ab:
	bw = m.Env.PyNumber_Subtract(m, e, ad)
	a = m.M
	d = bw
	goto c
Z:
	ah = 0 - ag
	goto aa
af:
	u = h
	v = 1866
	goto x
o:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if d == 0 {
		g = J
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		g = J
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	aD = 1866
	if aC == 0 {
		aL = d
		aM = aD
		goto w
	}
	g = aD
	goto a
p:
	if aj == 0 {
		goto ag
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bz != 0 {
		bA = Fn539(m, f, d)
		a = m.M
		h = bA
		goto q
	}
ag:
	bB = Fn540(m, f, d)
	a = m.M
	h = bB
	goto q
L:
	ar = m.Env.PyUnicode_Contains(m, aq, h)
	a = m.M
	if ar < 0 {
		goto af
	}
	as = base.B2i32(ar != 0)
	goto M
X:
	t = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if t == 0 {
		u = o
		v = 1869
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		i = t
		j = c
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		i = t
		j = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = t
	j = c
	goto h
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, W, a9, v, X, G, Y, H, Z, I, ba, bb, J, aa, K int32
	var ab, w, bc, bd, be, L, bf, bg, ac, N, O, ad, bh, ae, af, P int32
	var j, k, bi, bj, bk, bl, ag, c, ah, ai, bm, Q, bn, n, aj, ak int32
	var bo, bp, bq, al, d, br, bs, x, f, am, an, ao, ap, bt, bu, aq int32
	var bv, R, bw, ar, g, o, p, as, at, au, y, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, bx, S, by, q, aE, aF, bz, bA, bB, aG, e, bC int32
	var bD, T, U, aH, aI, aJ, aK, l, aL, r, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, z, V, aU, aV, h, i, aW, s, A, aX, aY, B, aZ, a0 int32
	var C, a1, a2, t, D, bE, bF, bG, E, a3, a4, F, a5, a6, a7, u int32
	var bH int64
	_, _ = be, bG
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bH = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	X = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 47977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+98279, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a7 = m.G1
	Fn393(m, a7+47958, 4391, a7+1936)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 47977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, D+98279, b+32)
	a = m.M
	goto c
D:
	t = j + 2
	goto b
E:
	t = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
F:
	ai = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	Q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90])))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bm, Q, bn)
	a = m.M
	if n == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		d = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	d = n
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G43
	if br != bs {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
I:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
J:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bt = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	if aq == 0 {
		goto K
	}
	g = aq
	o = x
	p = f
	as = b + 64
	at = 2
L:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
M:
	y = m.Env.PyObject_Vectorcall(m, o, as, at, g)
	a = m.M
	if p == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if y != 0 {
		goto N
	}
	h = 4401
	i = c
a:
	aW = m.G1
	Fn393(m, aW+47958, h, aW+1936)
	a = m.M
	s = 0
	A = i
O:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		u = s
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		u = s
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = s
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		P = l2
		goto P
	}
	N = l2
	O = b + 56 + l2<<2
	ad = ac
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if bh == 0 {
		t = N
		goto b
	}
	ae = N + 1
	af = ad + -1
	if af != 0 {
		N = ae
		O = O + 4
		ad = af
		goto Q
	}
	P = ae
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = P
	k = b + 56 + P<<2
R:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if bi == 0 {
		t = j
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bj != 0 {
		goto S
	}
	t = j + 1
	goto b
A:
	L = 0
	bf = m.G1
	bg = Fn529(m, l3, X, b+64, L, b+56, l2, v, bf+47977, L)
	a = m.M
	if bg < L {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto f
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = 0
	ba = m.G1
	bb = Fn529(m, l3, X, b+64, I, b+56, l2, v, ba+47977, I)
	a = m.M
	if bb < I {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto m
S:
	bk = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bk == 0 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bl == 0 {
		goto E
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto R
	}
	goto f
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto t
	}
	bo = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ak, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	h = 4401
	i = c
	goto a
t:
	al = Fn415(m, Q)
	a = m.M
	if al != 0 {
		d = al
		goto n
	}
	h = 4401
	i = c
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
j:
	h = 4402
	i = y
	goto a
u:
	V = 4401
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		h = V
		i = c
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		h = V
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = V
	i = c
	goto a
K:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	z = x
	goto u
H:
	bv = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[10])))
	if ar == R {
		z = d
		goto u
	}
	g = ar
	o = d
	p = R
	as = b + 68
	at = -2147483647
	goto L
N:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aD = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[89])))
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[91])))
	by = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bx, S, by)
	a = m.M
	if q == 0 {
		goto Y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		e = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	e = q
x:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G43
	if bC == bD {
		goto Z
	}
	l = 0
	aL = b + 68
	r = e
	aM = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aN = Fn404(m, r, aL, aM)
	a = m.M
	if l == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if aN == 0 {
		goto j
	}
	s = aN
	A = y
	goto O
Y:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ab
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aF, bA)
	a = m.M
	if bB == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aG = Fn415(m, S)
	a = m.M
	if aG == 0 {
		goto j
	}
	e = aG
	goto x
Z:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	l = U
	aL = b + 64
	r = T
	aM = 2
	goto aa
}
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, Z, be, z, aa, L, ab, N, ac, O, bf, bg, P, ad, Q int32
	var ae, A, bh, bi, bj, R, bk, bl, af, S, T, ag, bm, ah, ai, U int32
	var n, o, bn, bo, bp, bq, aj, br, ak, al, bs, am, c, d, an, B int32
	var ao, bt, bu, ap, V, bv, aq, ar, bw, bx, by, bz, bA, bB, bC, bD int32
	var as, at, bE, f, v, e, au, av, aw, bF, bG, ax, W, ay, az, aA int32
	var aB, bH, bI, bJ, bK, bL, bM, bN, bO, w, aC, aD, bP, C, X, aE int32
	var g, bQ, bR, aF, aG, aH, aI, bS, bT, bU, bV, Y, h, p, aJ, aK int32
	var aL, aM, q, aN, aO, aP, aQ, aR, aS, aT, aU, aV, r, i, s, j int32
	var t, u, aW, D, E, F, aX, aY, k, l, aZ, a0, G, a1, a2, H int32
	var a3, a4, x, I, bW, bX, bY, J, a5, a6, K, a7, a8, a9, y int32
	var bZ, b0, b1, ba, bb int64
	var b2, bc float64
	_, _ = bj, bY
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bZ = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto n
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 6847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24710
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+98279, b)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	a9 = m.G1
	Fn393(m, a9+6836, 5791, a9+1936)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 6847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24710
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, I+98279, b+32)
	a = m.M
	goto d
C:
	x = n + 2
	goto a
D:
	x = n + 3
	goto a
g:
	br = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = 0
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[12])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = m.Env.PyNumber_Lshift(m, bs, am)
	a = m.M
	if c != 0 {
		goto E
	}
	an = 0
F:
	B = 0
	r = B
	i = B
	s = an
	j = B
	t = B
	u = 5796
b:
	Fn373(m, s)
	a = m.M
	Fn373(m, r)
	a = m.M
	Fn373(m, t)
	a = m.M
	aW = m.G1
	Fn393(m, aW+6836, u, aW+1936)
	a = m.M
	if i == 0 {
		k = j
		l = al
		goto k
	}
	D = i
	E = j
	F = al
G:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		k = E
		l = F
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		k = E
		l = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = E
	l = F
k:
	if k == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		y = l
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		y = l
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		y = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	y = l
	goto f
p:
	af = (2 - l2) & 3
	if af == 0 {
		U = l2
		goto H
	}
	S = l2
	T = b + 72 + l2<<2
	ag = af
I:
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if bm == 0 {
		x = S
		goto a
	}
	ah = S + 1
	ai = ag + -1
	if ai != 0 {
		S = ah
		T = T + 4
		ag = ai
		goto I
	}
	U = ah
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = U
	o = b + 72 + U<<2
J:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn == 0 {
		x = n
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bo != 0 {
		goto K
	}
	x = n + 1
	goto a
z:
	R = 0
	bk = m.G1
	bl = Fn529(m, l3, aa, b+56, R, b+72, l2, z, bk+6847, R)
	a = m.M
	if bl < R {
		goto d
	}
	goto p
n:
	if l2 != 2 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto g
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bf = m.G1
	bg = Fn529(m, l3, aa, b+56, O, b+72, l2, z, bf+6847, O)
	a = m.M
	if bg < O {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto o
K:
	bp = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bp == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bq == 0 {
		goto D
	}
	aj = n + 4
	if aj != 2 {
		n = aj
		o = o + 16
		goto J
	}
	goto g
P:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G36
	bu = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[12])))
	if ao != bt {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto R
	}
	bv = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	f = bv
c:
	v = 5797
	if f != 0 {
		goto S
	}
	aC = 0
T:
	aD = 0
	r = aD
	i = c
	s = aC
	j = d
	t = aD
	u = v
	goto b
E:
	d = m.Env.PyNumber_Rshift(m, ak, am)
	a = m.M
	if d != 0 {
		goto P
	}
	an = c
	goto F
U:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq != 0 {
		goto V
	}
	at = as
W:
	bE = m.Env.PyLong_FromLong(m, at+-1)
	a = m.M
	f = bE
	goto c
Q:
	bB = m.G35
	if ao != bB {
		goto X
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = m.Env.PyFloat_FromDouble(m, base.F64_add(b2, float64(-1)))
	a = m.M
	f = bC
	goto c
R:
	aq = V & 2
	ar = int32(uint32(V) >> 3)
	if ar == 1 {
		goto U
	}
	if ar != 2 {
		goto Y
	}
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ba = b0<<30 | b1
	if aq != 0 {
		goto Z
	}
	bb = ba
aa:
	bw = m.Env.PyLong_FromLongLong(m, bb+-1)
	a = m.M
	f = bw
	goto c
Y:
	bx = m.G36
	by = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bA = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	f = bA
	goto c
Z:
	bb = 0 - ba
	goto aa
X:
	bD = m.Env.PyNumber_Subtract(m, c, ap)
	a = m.M
	f = bD
	goto c
V:
	at = 0 - as
	goto W
q:
	aV = 0
	r = aU
	i = c
	s = aV
	j = d
	t = aV
	u = v
	goto b
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G36
	if bQ != bR {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF&1 == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	h = d
r:
	p = Fn595(m, g, h, 0)
	a = m.M
	if p != 0 {
		goto ad
	}
	r = g
	i = c
	s = h
	j = d
	t = 0
	u = v
	goto b
s:
	if 1073741823 < X {
		g = C
		goto h
	}
	aE = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		g = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = C
	goto h
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	C = w
	X = bP
	goto s
S:
	e = Fn707(m, ak, f)
	a = m.M
	if e == 0 {
		aU = f
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = m.G36
	bG = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[94])))
	if aw != bF {
		goto af
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W&1 == 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay <= 1073741823 {
		goto ah
	}
	g = e
	goto h
i:
	if w != 0 {
		goto ae
	}
	aC = e
	goto T
af:
	bM = m.G35
	if aw != bM {
		goto ai
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bN = m.Env.PyFloat_FromDouble(m, base.F64_add(bc, bc))
	a = m.M
	w = bN
	goto i
ag:
	if W&-8 != 8 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if W&2 != 0 {
		goto ak
	}
	aB = aA
al:
	bH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aB)<<1)
	a = m.M
	w = bH
	goto i
ah:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	C = e
	X = az
	goto s
aj:
	bI = m.G36
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ax, e)
	a = m.M
	w = bL
	goto i
ak:
	aB = 0 - aA
	goto al
ai:
	bO = m.Env.PyNumber_Multiply(m, ax, e)
	a = m.M
	w = bO
	goto i
u:
	if Y == 0 {
		aU = g
		goto q
	}
	h = Y
	goto r
ab:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[12])))
	bV = m.Env.PyNumber_And(m, d, bU)
	a = m.M
	Y = bV
	goto u
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF&2 == 0 {
		aI = aH
		goto am
	}
	aI = 1073741824 - aH
am:
	bS = m.Env.PyLong_FromLong(m, aI&1)
	a = m.M
	Y = bS
	goto u
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	q = Fn890(m, p, c)
	a = m.M
	if q == 0 {
		aN = 0
		r = aN
		i = c
		s = aN
		j = d
		t = p
		u = v
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aQ = 0
	aR = Fn595(m, d, q, aQ)
	a = m.M
	if aR == 0 {
		r = aQ
		i = c
		s = q
		j = d
		t = 0
		u = v
		goto b
	}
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
	D = c
	E = d
	F = aR
	goto G
}
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, ba, J, K, X, L, bb, bc, n, A, bd, be, bf, B int32
	var Y, e, Z, g, C, bg, bh, bi, aa, ab, bj, ac, bk, bl, bm, ad int32
	var bn, bo, ae, bp, af, ag, ah, ai, o, aj, ak, bq, br, N, O, al int32
	var am, bs, D, E, q, P, Q, h, an, ao, ap, c, d, F, bt, r int32
	var aq, ar, as, f, at, au, av, bu, bv, aw, ax, bw, R, bx, s, ay int32
	var az, by, bz, bA, aA, i, bB, bC, S, T, aB, aC, aD, aE, p, t int32
	var aF, aG, bD, aH, aI, aJ, aK, U, u, bE, V, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, v, w, x, aT, aU, aV, aW, j, k, aX, aY, aZ, a0 int32
	var y, G, a1, a2, H, a3, a4, a5, l, I, a6, a7, a8, z int32
	var bF int64
	_, _, _ = bf, bi, bm
	W = 0
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ba = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == W {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 52685
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 98896
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, C+98279, b+16)
	a = m.M
a:
	a8 = m.G1
	Fn1375(m, a8+52671, 1150, a8+2201)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		z = l
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		z = l
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		z = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = l
	goto e
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	a5 = m.G1
	Fn1375(m, a5+52671, y, a5+2201)
	a = m.M
	l = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bj = m.G5
	if e != bj {
		goto E
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 20833
	bk = m.G4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, ac+98539, b)
	a = m.M
F:
	j = 0
	k = 1157
d:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if j == 0 {
		y = k
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		y = k
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = k
	goto c
G:
	if n == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
j:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto D
	}
	y = 1155
	goto c
q:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	e = B
	goto j
r:
	L = 0
	bb = m.G1
	bc = Fn1500(m, l3, l1+l2<<2, b+72, L, b+68, l2, J, bb+52685, L)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc < L {
		goto G
	}
	if l2 != 0 {
		e = n
		goto j
	}
	if n != 0 {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 52685
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, A+98279, b+48)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto r
t:
	ap = 0
	c = ap
	d = ap
	F = b + 88
k:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	bt = Fn1514(m, h, an, b+92, b+88, b+84, ao)
	a = m.M
	switch bt + 1 {
	case 0:
		v = c
		w = d
		x = 1157
		goto u
	case 1:
		goto J
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == as {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&16 == av {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	u = f
M:
	bE = m.Env.PyDict_SetItem(m, g, r, u)
	a = m.M
	if bE != 0 {
		goto f
	}
	V = b + 84
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		c = r
		d = f
		F = V
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		c = r
		d = f
		F = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = r
	d = f
	F = V
	goto k
v:
	h = o
	an = 0
	ao = ai
	goto t
E:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G9
	bo = m.G1
	if ad == bn {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[96])))
	bp = m.G28
	if ad != bp {
		goto O
	}
N:
	af = m.Env.PyDict_Size(m, e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		q = e
		P = af
		Q = 1
		goto w
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + ah
	q = e
	P = af
	Q = ah
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	if q != 0 {
		h = q
		an = P
		ao = Q
		goto t
	}
	goto F
O:
	if ae == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ai = 0
	o = m.Env.PyObject_VectorcallMethod(m, ae, b+72, int32(-2147483647), ai)
	a = m.M
	if o != 0 {
		goto Q
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	j = aj
	k = 1157
	goto d
g:
	q = D
	P = E
	Q = 0
	goto w
P:
	bs = m.Env.PyObject_GetIter(m, e)
	a = m.M
	D = bs
	E = 0
	goto g
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bq = m.G21
	if ak == bq {
		goto v
	}
	br = m.G20
	if ak == br {
		goto v
	}
	N = m.Env.PyObject_GetIter(m, o)
	a = m.M
	O = 0
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		D = N
		E = O
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		D = N
		E = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	D = N
	E = O
	goto g
u:
	if v == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if w == 0 {
		j = h
		k = x
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		j = h
		k = x
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		j = h
		k = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	k = x
	goto d
f:
	v = r
	w = f
	x = 1156
	goto u
J:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if c == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		l = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		l = g
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		l = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = g
	goto b
K:
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[97])))
	R = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[98])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if s == 0 {
		goto R
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		i = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	i = s
y:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G43
	if bB == bC {
		goto S
	}
	p = 0
	t = i
	aF = -2147483647
	aG = b + 76
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	bD = Fn1367(m, t, aG, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	if p == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	u = U
	goto M
R:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto U
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, az, bz)
	a = m.M
	if bA == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aA = Fn1378(m, R)
	a = m.M
	if aA == 0 {
		goto f
	}
	i = aA
	goto y
S:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
V:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	p = T
	t = S
	aF = 2
	aG = b + 72
	goto T
}
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, U, a2, z, V, H, W, I, X, J, a3, a4, K, Y, L int32
	var Z, A, a5, a6, a7, N, a8, a9, aa, O, P, ab, ba, ac, ad, Q int32
	var p, q, bb, bc, bd, be, ae, bf, i, af, v, j, ag, r, R, d int32
	var c, ah, ai, bg, bh, aj, bi, bj, bk, bl, ak, al, bm, am, bn, an int32
	var bo, bp, l, B, k, ao, ap, aq, bq, ar, br, as, bs, bt, n, at int32
	var au, av, bu, bv, aw, bw, bx, ax, w, ay, az, by, bz, aA, S, bA int32
	var aB, bB, bC, bD, aC, bE, T, bF, bG, bH, bI, aD, aE, bJ, o, aF int32
	var aG, aH, aI, f, g, h, e, aJ, aK, aL, aM, aN, s, t, u, aO int32
	var aP, aQ, aR, C, aS, aT, D, aU, aV, x, E, bK, bL, bM, F, aW int32
	var aX, G, aY, aZ, a0, y int32
	var bN int64
	_, _, _, _ = a7, bl, bD, bM
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	U = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	bN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 42159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, A+98279, b+32)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	a0 = m.G1
	Fn1639(m, a0+42155, 229, a0+787)
	a = m.M
	y = 0
f:
	m.G0 = b + 112
	return y
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E + 42159
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E + 24710
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+98279, b+64)
	a = m.M
	goto d
B:
	x = p + 2
	goto b
C:
	x = p + 3
	goto b
g:
	bf = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[101])))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
D:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = 0
	r = ag
	R = 16
	d = ag
E:
	c = *(*int32)(unsafe.Add(a, uint32(i+R)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
F:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G17
	if ai == bg {
		goto q
	}
	bh = m.G5
	if c == bh {
		goto q
	}
	aj = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, aj+24481, b+16)
	a = m.M
	f = r
	g = d
	h = 234
	e = c
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if e == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aN = m.G1
	Fn1639(m, aN+42155, h, aN+787)
	a = m.M
	s = f
	t = 0
	u = g
s:
	if s == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		y = t
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		y = t
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		y = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = t
	goto f
t:
	aa = (2 - l2) & 3
	if aa == 0 {
		Q = l2
		goto G
	}
	O = l2
	P = b + 104 + l2<<2
	ab = aa
H:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba == 0 {
		x = O
		goto b
	}
	ac = O + 1
	ad = ab + -1
	if ad != 0 {
		O = ac
		P = P + 4
		ab = ad
		goto H
	}
	Q = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = Q
	q = b + 104 + Q<<2
I:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if bb == 0 {
		x = p
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bc != 0 {
		goto J
	}
	x = p + 1
	goto b
y:
	N = 0
	a8 = m.G1
	a9 = Fn1757(m, l3, V, b+88, N, b+104, l2, z, a8+42159, N)
	a = m.M
	if a9 < N {
		goto d
	}
	goto t
o:
	if l2 != 2 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = 0
	a3 = m.G1
	a4 = Fn1757(m, l3, V, b+88, J, b+104, l2, z, a3+42159, J)
	a = m.M
	if a4 < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto p
J:
	bd = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bd == 0 {
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if be == 0 {
		goto C
	}
	ae = p + 4
	if ae != 2 {
		p = ae
		q = q + 16
		goto I
	}
	goto g
O:
	f = c
	g = w
	h = 242
	e = k
	goto a
P:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		s = c
		t = j
		u = o
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
	s = c
	t = j
	u = o
	goto s
q:
	if r == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if an == 0 {
		goto Q
	}
	bo = m.T0[an].(func(*base.Module, int32, int32) int32)(m, v, am)
	a = m.M
	l = bo
R:
	B = 235
	k = 0
	if l == k {
		f = c
		g = d
		h = B
		e = k
		goto a
	}
	ao = m.Env.PySequence_Contains(m, l, c)
	a = m.M
	if 0 <= ao {
		goto S
	}
	f = c
	g = d
	h = B
	e = l
	goto a
Q:
	bp = m.Env.PyObject_GetAttr(m, v, am)
	a = m.M
	l = bp
	goto R
S:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ao != 1 {
		o = d
		goto c
	}
	bq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if as == 0 {
		goto T
	}
	bs = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	n = bs
U:
	if n == 0 {
		f = c
		g = d
		h = B
		e = k
		goto a
	}
	at = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if 0 <= at {
		goto V
	}
	f = c
	g = d
	h = B
	e = n
	goto a
c:
	aF = R + 4
	if aF != 32 {
		r = c
		R = aF
		d = o
		goto E
	}
	goto P
T:
	bt = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	n = bt
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if at != 1 {
		o = d
		goto c
	}
	bu = m.Env.PyObject_GetOptionalAttr(m, v, c, b+88)
	a = m.M
	if bu != 0 {
		goto W
	}
	bv = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aw {
		goto X
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aw + 1
X:
	bx = m.G5
	w = bx
Y:
	if d == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	by = m.G5
	if w != by {
		goto x
	}
	bz = m.Env.PyObject_HasAttrWithError(m, v, c)
	a = m.M
	aA = m.G5
	S = 240
	switch bz + 1 {
	case 0:
		f = c
		g = aA
		h = S
		e = k
		goto a
	case 1:
		o = aA
		goto c
	default:
	}
	bA = m.G5
	if c != bA {
		goto Z
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 50461
	bB = m.G4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, aB+98539, b)
	a = m.M
	aC = m.G5
	f = aC
	g = aC
	h = S
	e = k
	goto a
W:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax != 0 {
		w = ax
		goto Y
	}
	f = c
	g = d
	h = 236
	e = k
	goto a
x:
	bJ = m.Env.PyObject_SetAttr(m, j, c, w)
	a = m.M
	if bJ == -1 {
		goto O
	}
	o = w
	goto c
Z:
	bE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[103])))
	bF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if bG&4 == 0 {
		goto aa
	}
	bH = Fn1802(m, c, T)
	a = m.M
	aD = bH
ab:
	aE = m.G5
	switch aD + 1 {
	case 0:
		f = c
		g = aE
		h = S
		e = k
		goto a
	case 1:
		o = aE
		goto c
	default:
		goto x
	}
aa:
	bI = m.Env.PyUnicode_Tailmatch(m, c, T, int32(0), int32(2147483647), int32(-1))
	a = m.M
	aD = bI
	goto ab
}
func Fn2130(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, aU, aV, aW, aX, aY, b, H, I, c, J, K, d, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, i, W, X, j int32
	var Y, Z, k, aa, ab, l, ac, ad, n, ae, af, o, ag, ah, p, ai int32
	var aj, q, ak, al, r, am, an, s, ao, ap, t, aq, ar, u, as, at int32
	var v, au, av, w, aw, ax, x, ay, az, y, aA, aB, z, aC, aD, A int32
	var aE, aF, B, aG, aH, C, aI, aJ, D, aK, aL, E, aM, aN, F, aO int32
	var aP, aZ, aQ, G, a0, aR, a1 int32
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+196))
	if aT == 0 {
		goto a
	}
	aU = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if aX != aV+1016 {
		goto a
	}
	aY = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aY != 0 {
		goto F
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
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
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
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
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	aZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
	if 7 < G {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if a0 != 136 {
		goto G
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[104]))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(aR+787972+G<<2)+uint32(_consts[105]))) = l0
	return
F:
	return
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto F
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bc, b, bd, D, E, T, F, be, bf, n, v, bg, bh, bi, w int32
	var U, c, V, G, bj, bk, d, W, X, Y, bl, bm, bn, bo, x, bp int32
	var bq, br, Z, aa, ab, ac, ad, ae, af, ag, H, bs, bt, r, ah, ai int32
	var bu, o, y, p, I, aj, ak, al, J, bv, am, bw, bx, z, an, by int32
	var bz, ao, K, bA, ap, L, aq, bB, g, ar, bC, N, bD, s, as, at int32
	var bE, bF, bG, au, av, aw, O, ax, h, bH, ay, bI, az, bJ, bK, j int32
	var A, aA, bL, bM, P, Q, aB, aC, aD, aE, q, t, aF, aG, aH, i int32
	var aI, aJ, aK, aL, aM, aN, aO, bN, bO, B, aP, R, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, e, f, a3, a4, a5, a6, k int32
	var l, a7, a8, C, a9, ba, bb, u int32
	var bP int64
	_, _ = bi, br
	S = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	bd = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == S {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 75649
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+98279, b)
	a = m.M
c:
	bb = m.G1
	Fn1958(m, bb+75629, 183, bb+1003)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
d:
	if k == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		u = l
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		u = l
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = l
	goto e
b:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 <= 1073741823 {
		goto C
	}
	k = r
	l = a4
	goto d
a:
	a3 = m.G1
	Fn1958(m, a3+75629, f, a3+1003)
	a = m.M
	k = e
	l = 0
	goto d
n:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	e = a0
	f = a2
	goto a
h:
	bH = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[107])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if az == 0 {
		goto D
	}
	bJ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, h, ay)
	a = m.M
	j = bJ
E:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto F
	}
	if 1073741823 < A {
		goto o
	}
	aA = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = m.G43
	if bL == bM {
		goto G
	}
	q = 0
	t = j
	aF = b + 60
	aG = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aH = 0
	i = Fn1968(m, t, aF, aG, aH)
	a = m.M
	if q == aH {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aM = 190
	if i == 0 {
		e = g
		f = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aN + 1
I:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	B = m.Env.PyObject_VectorcallMethod(m, bO, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto j
	}
	R = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		aR = R
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ
J:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if B == 0 {
		e = g
		f = aM
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		k = g
		l = aV
		goto d
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	k = g
	l = aX
	goto d
K:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		e = ab
		f = Y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	O = 0
	ax = 184
	if aw == O {
		a0 = O
		a1 = d
		a2 = ax
		goto n
	}
	e = O
	f = ax
	goto a
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if ad != 0 {
		g = 0
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
L:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), H)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if r != 0 {
		goto M
	}
	e = H
	f = 185
	goto a
N:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ac < ab {
		goto K
	}
	ad = ac
	goto r
O:
	if n == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), G)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto v
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	Y = 184
	if d == 0 {
		e = G
		f = Y
		goto a
	}
	bl = m.G31
	if d == bl {
		goto w
	}
	bm = m.G30
	if d == bm {
		goto w
	}
	bn = m.G5
	if d != bn {
		goto N
	}
w:
	bo = m.G31
	ad = base.B2i32(d == bo)
	goto r
l:
	if l2 != 1 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto k
m:
	F = 0
	be = m.G1
	bf = Fn2256(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, be+75649, F)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < F {
		goto O
	}
	if l2 != 0 {
		c = n
		goto k
	}
	if n != 0 {
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 75649
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+98279, b+32)
	a = m.M
	goto c
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto m
t:
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[111])))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[112])))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bC, N, bD)
	a = m.M
	if s == 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		h = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	h = s
	goto h
M:
	bu = m.G64
	o = *(*int32)(unsafe.Add(a, uint32(r)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bu)))
	if o == y {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if p != 0 {
		goto T
	}
	I = o
U:
	if I == 0 {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if aj != y {
		I = aj
		goto U
	}
	goto b
f:
	g = r
	goto t
W:
	L = o
X:
	if L == 0 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aq == z {
		goto b
	}
	L = aq
	goto X
Z:
	ao = an
	K = p + 16
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if bA == z {
		goto b
	}
	ap = ao + -1
	if ap == 0 {
		goto f
	}
	ao = ap
	K = K + 4
	goto aa
ab:
	by = m.G65
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if o == bz {
		goto b
	}
	goto f
x:
	bx = m.G65
	z = *(*int32)(unsafe.Add(a, uint32(bx)))
	if o == z {
		goto b
	}
	if p == 0 {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if an < 1 {
		goto f
	}
	goto Z
V:
	bw = m.G14
	if y == bw {
		goto b
	}
	goto x
T:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ak < 1 {
		goto ab
	}
	al = ak
	J = p + 16
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if bv == y {
		goto b
	}
	am = al + -1
	if am == 0 {
		goto x
	}
	al = am
	J = J + 4
	goto ac
Y:
	bB = m.G14
	if z == bB {
		goto b
	}
	goto f
S:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto y
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, at, bF)
	a = m.M
	if bG != 0 {
		goto ad
	}
	e = g
	f = 190
	goto a
y:
	au = Fn1978(m, N)
	a = m.M
	if au != 0 {
		h = au
		goto h
	}
	e = g
	f = 190
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
D:
	bK = m.Env.PyObject_GetAttr(m, h, ay)
	a = m.M
	j = bK
	goto E
F:
	if A <= 1073741823 {
		goto ae
	}
	e = g
	f = 190
	goto a
G:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
af:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	q = Q
	t = P
	aF = b + 56
	aG = 2
	goto H
ae:
	aY = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	aZ = 190
	if aY != 0 {
		e = g
		f = aZ
		goto a
	}
	a0 = g
	a1 = h
	a2 = aZ
	goto n
C:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	k = r
	l = a6
	goto d
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, au, b, c, l, n, G, o, H, p, I, q, J, r, K, s int32
	var av, aw, ax, ay, L, az, aA, aB, aC, N, aD, aE, aF, aG, O, aH int32
	var aI, aJ, aK, P, aL, aM, aN, aO, Q, aP, aQ, aR, aS, R, aT, aU int32
	var aV, aW, S, aX, aY, aZ, a0, T, a1, a2, a3, a4, U, a5, a6, a7 int32
	var t, a8, u, a9, v, ba, w, V, W, x, X, y, Y, z, Z, A int32
	var aa, bb, ab, bc, bd, be, ac, bf, bg, bh, d, bi, ad, ae, bj, af int32
	var bk, bl, ag, B, bm, bn, ah, f, bo, ai, aj, bp, bq, br, bs, bt int32
	var C, bu, bv, bw, bx, ak, by, bz, bA, al, bB, bC, g, bD, bE, am int32
	var D, h, an, ao, ap, i, j, bF, bG, bH, E, k, aq, ar, as, at int32
	var e, bI, bJ, bK, bL, bM, bN, bO int64
	_, _, _ = bo, br, bH
	F = 0
	au = m.G0
	b = au - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	c = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == F {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7915
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24710
	bo = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto q
	}
	ai = f + 5792
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 4 {
		goto s
	}
	aj = 5
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, f+98279, b)
	a = m.M
c:
	E = 0
u:
	k = *(*int32)(unsafe.Add(a, uint32(b+128+E)))
	if k == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	as = E + 4
	if as != 52 {
		E = as
		goto u
	}
	at = m.G1
	Fn1958(m, at+7881, 508, at+1003)
	a = m.M
v:
	m.G0 = b + 192
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 7915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 24710
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, j+98279, b+32)
	a = m.M
	goto c
a:
	g = 0
	bD = m.G57
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	Fn2007(m, bE, g, g, g)
	a = m.M
	am = m.G1
	Fn1958(m, am+7881, 517, am+1003)
	a = m.M
	D = g
w:
	h = *(*int32)(unsafe.Add(a, uint32(b+128+D)))
	if h == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ap = D + 4
	if ap != 52 {
		D = ap
		goto w
	}
	goto v
l:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	if 1073741823 < C {
		goto x
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = C + 1
x:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ak {
		goto y
	}
	by = m.G31
	*(*int32)(unsafe.Add(a, uint32(by))) = ak + 1
y:
	bz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < al {
		goto z
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = al + 1
z:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bC
	goto a
m:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	C = bt
	goto l
f:
	switch l2 + -4 {
	case 0:
		W = 1
		goto n
	case 1:
		goto A
	default:
		goto p
	}
g:
	s = 0
	av = m.G1
	aw = Fn2256(m, l3, l1+l2<<2, b+64, s, b+128, l2, l, av+7915, s)
	a = m.M
	if aw < s {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax != 0 {
		goto B
	}
	ay = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < L {
		goto C
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = L + 1
C:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB != 0 {
		goto D
	}
	aC = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto E
	}
	aD = m.G30
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
E:
	aE = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aF != 0 {
		goto F
	}
	aG = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < O {
		goto G
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = O + 1
G:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aN != 0 {
		goto J
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Q {
		goto K
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q + 1
K:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR != 0 {
		goto L
	}
	aS = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < R {
		goto M
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = R + 1
M:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
L:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aV != 0 {
		goto N
	}
	aW = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < S {
		goto O
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = S + 1
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ != 0 {
		goto P
	}
	a0 = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < T {
		goto Q
	}
	a1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a1))) = T + 1
Q:
	a2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a3 != 0 {
		goto R
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto S
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
S:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
R:
	if 3 < uint32(l2) {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if a7 != 0 {
		goto T
	}
	i = l2
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	goto h
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto j
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	goto k
T:
	t = l2 + 1
	if t == 4 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+128+t<<2)))
	if a8 == 0 {
		i = t
		goto b
	}
	u = l2 + 2
	if u == 4 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+128+u<<2)))
	if a9 == 0 {
		i = u
		goto b
	}
	v = l2 + 3
	if v == 4 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+128+v<<2)))
	if ba == 0 {
		i = v
		goto b
	}
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	if W == 0 {
		goto ad
	}
	bb = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ab {
		goto ae
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab + 1
ae:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
ad:
	be = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto af
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
af:
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	bh = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	if d < 1073741824 {
		goto ag
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
ah:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = bj
ai:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	if 1073741823 < B {
		goto m
	}
	bn = m.G5
	ah = B + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ah
	C = ah
	goto l
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	W = 0
	goto n
ak:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if d < 1073741822 {
		goto al
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	goto m
ag:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	if d != 1073741823 {
		goto ak
	}
	goto ah
al:
	bl = m.G5
	ag = d + 3
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	B = ag
	goto ai
q:
	ai = f + 6863
	goto r
s:
	aj = 4
	goto t
}
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, G, aY, p, H, w, I, x, J, y, aZ, a0, z, K, A int32
	var L, q, a1, a2, a3, B, a4, a5, N, C, D, O, a6, P, Q, E int32
	var i, j, a7, a8, a9, ba, R, bb, S, e, c, bc, T, bd, be, f int32
	var U, V, bf, bg, r, W, F, X, Y, Z, aa, ab, ac, ad, bh, bi int32
	var d, ae, af, ag, bj, bk, bl, bm, ah, ai, aj, ak, al, bn, am, bo int32
	var an, bp, bq, g, ao, ap, br, bs, l, aq, ar, bt, bu, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, h, aN, k, aO, aP, aQ, aR, n, t, bv, bw, bx, u int32
	var aS, aT, v, aU, aV, aW, o int32
	var by int64
	_, _ = a3, bx
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	by = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 48660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, q+98279, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aW = m.G1
	Fn1958(m, aW+48626, 561, aW+1003)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 48660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, t+98279, b+32)
	a = m.M
	goto c
B:
	n = i + 2
	goto b
C:
	n = i + 3
	goto b
f:
	bb = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[122])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if T == 0 {
		goto D
	}
	bd = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = bd
E:
	U = 562
	if f == 0 {
		h = U
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	F = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		Y = F
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto j
	}
	Y = X
G:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if r == 0 {
		h = U
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ag = 563
	if d == 0 {
		h = ag
		goto a
	}
	bj = m.G31
	if d == bj {
		goto o
	}
	bk = m.G30
	if d == bk {
		goto o
	}
	bl = m.G5
	if d != bl {
		goto I
	}
o:
	bm = m.G31
	ai = base.B2i32(d == bm)
J:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ai != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
K:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[125])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto L
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = bp
M:
	if g == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
N:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	l = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if l == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if s != 0 {
		goto P
	}
	h = 564
a:
	aN = m.G1
	Fn1958(m, aN+48626, h, aN+1003)
	a = m.M
	k = 0
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e == 0 {
		o = k
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		o = k
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = k
	goto e
w:
	N = (2 - l2) & 3
	if N == 0 {
		E = l2
		goto Q
	}
	C = l2
	D = b + 56 + l2<<2
	O = N
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 == 0 {
		n = C
		goto b
	}
	P = C + 1
	Q = O + -1
	if Q != 0 {
		C = P
		D = D + 4
		O = Q
		goto R
	}
	E = P
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 56 + E<<2
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		n = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto T
	}
	n = i + 1
	goto b
y:
	B = 0
	a4 = m.G1
	a5 = Fn2256(m, l3, H, b+64, B, b+56, l2, p, a4+48660, B)
	a = m.M
	if a5 < B {
		goto c
	}
	goto w
k:
	if l2 != 2 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aZ = m.G1
	a0 = Fn2256(m, l3, H, b+64, y, b+56, l2, p, aZ+48660, y)
	a = m.M
	if a0 < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
z:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto C
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto S
	}
	goto f
D:
	be = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = be
	goto E
x:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	h = aM
	goto a
h:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto Y
	}
	h = 564
	goto a
O:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		h = ag
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 563
	if aE == 0 {
		aL = d
		aM = aF
		goto x
	}
	h = aF
	goto a
I:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto Z
	}
	ai = ah
	goto J
g:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		k = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	k = aC
	goto u
L:
	bq = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = bq
	goto M
P:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
Y:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aK = 564
	if aJ != 0 {
		h = aK
		goto a
	}
	aL = c
	aM = aK
	goto x
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bI = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89170
	bm = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ab = o + 5792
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
	ad = o + 24710
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, o+98279, b)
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
	Fn2586(m, ag+88712, 132, ag+1061)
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
	Fn2586(m, a6+88712, l, a6+1061)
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
	Z = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[130])))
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
	be = Fn2696(m, l3, l1+l2<<2, b+64, H, b+56, l2, E, bd+89170, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+98279, b+32)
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
	ab = o + 6863
	goto F
G:
	ac = 1
	goto H
I:
	ad = o + 98896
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[131])))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	by = m.G17
	if bx == by {
		p = z
		goto u
	}
	ao = Fn2731(m, z, bw)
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
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[132])))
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
	bD = m.G69
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[133])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[134])))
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
func Fn2767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, A+98279, b)
	a = m.M
b:
	a2 = m.G1
	Fn2586(m, a2+84951, 308, a2+1061)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[136])))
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
	Fn2564(m, o)
	a = m.M
	Fn2564(m, k)
	a = m.M
	Fn2564(m, n)
	a = m.M
	Fn2564(m, l)
	a = m.M
	aZ = m.G1
	Fn2586(m, aZ+84951, 309, aZ+1061)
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
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[137])))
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
	a6 = Fn2696(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, a5+85637, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+98279, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[138])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[131])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[139])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[131])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[131])))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bW = m.G17
	if bV == bW {
		j = F
		goto V
	}
	ax = Fn2731(m, F, bU)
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
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(t+297072+X<<2)))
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
	m.Env.PyErr_SetString(m, ca, b8+52967)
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
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aY, b, aZ, C, D, L, a0, a1, i, t, a2, a3, a4, u, N int32
	var g, a5, O, a6, P, a7, v, a8, a9, ba, Q, R, bb, d, bc, bd int32
	var be, bf, S, T, U, V, W, X, Y, Z, p, bg, E, j, bh, aa int32
	var F, ab, G, ac, bi, k, l, n, bj, ad, bk, ae, bl, bm, o, H int32
	var h, af, ag, ah, ai, c, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var bn, bo, f, at, au, bp, bq, br, bs, bt, w, x, bu, bv, bw, y int32
	var av, aw, ax, bx, ay, by, bz, bA, bB, bC, bD, az, aA, aB, aC, aD int32
	var aE, aF, bE, bF, bG, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var A, I, aQ, aR, aS, J, q, r, aT, aU, e, B, aV, aW, aX, s int32
	var bH int64
	_, _, _ = a4, ba, bt
	K = 0
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aZ = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	if l3 == K {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 5777
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 98896
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+98279, b+16)
	a = m.M
b:
	aX = m.G1
	Fn3033(m, aX+5758, 144, aX+1449)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	if d != 0 {
		goto C
	}
	aA = 146
D:
	aB = m.G1
	Fn3033(m, aB+5758, aA, aB+1449)
	a = m.M
	e = 0
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		s = e
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		s = e
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		s = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = e
	goto c
E:
	bb = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	d = bb
	goto n
F:
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	a5 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[145])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if P == 0 {
		goto E
	}
	a7 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	d = a7
	goto n
l:
	if l2 != 1 {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	g = u
	goto f
m:
	a0 = m.G1
	a1 = Fn3205(m, l3, l1+l2<<2, b+72, b+68, l2, C, a0+5777)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 < 0 {
		goto F
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 5777
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 98896
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+98279, b+48)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto m
d:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		e = q
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aS = m.G1
	Fn3033(m, aS+5758, aP, aS+1449)
	a = m.M
	J = 0
	if I == J {
		e = J
		goto a
	}
	q = J
	r = I
	goto d
q:
	aO = m.G1
	Fn3033(m, aO+5758, aN, aO+1449)
	a = m.M
	q = 0
	r = c
	goto d
r:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if aC != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
I:
	bE = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bG, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if z != 0 {
		goto J
	}
	aN = 155
	goto q
C:
	bc = m.G31
	if d == bc {
		goto u
	}
	bd = m.G30
	if d == bd {
		goto u
	}
	be = m.G5
	if d != be {
		goto K
	}
u:
	bf = m.G31
	U = base.B2i32(d == bf)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto v
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if U != 0 {
		goto M
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto a
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto a
K:
	S = 0
	T = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if S <= T {
		U = T
		goto L
	}
	aP = 146
	A = d
	I = S
	goto o
M:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(p)+92))
	E = bg
N:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto O
	}
	bh = m.G5
	if j != bh {
		goto P
	}
O:
	aa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aa != 0 {
		E = aa
		goto N
	}
	F = 0
	k = F
	l = F
	n = F
Q:
	bj = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[145])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ae == 0 {
		goto R
	}
	bl = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	o = bl
S:
	H = 0
	if o != 0 {
		goto T
	}
	w = 0
	x = H
g:
	Fn2999(m, x)
	a = m.M
	Fn2999(m, w)
	a = m.M
	bu = m.G22
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = Fn3230(m, p, bv)
	a = m.M
	if bw == 0 {
		goto U
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+88))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = av
	if y == av {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bx = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ay {
		goto V
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ay + 1
V:
	Fn3226(m, p, l, k, n)
	a = m.M
	bz = m.G5
	e = bz
	goto a
P:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
W:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
X:
	bi = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = G
	n = bi
	goto Q
R:
	bm = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	o = bm
	goto S
U:
	Fn3226(m, p, l, k, n)
	a = m.M
	aA = 149
	goto D
Y:
	bA = m.G31
	if f == bA {
		goto w
	}
	bB = m.G30
	if f == bB {
		goto w
	}
	bC = m.G5
	if f != bC {
		goto Z
	}
w:
	bD = m.G31
	aC = base.B2i32(f == bD)
	goto r
T:
	h = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if h == 0 {
		w = 0
		x = o
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto x
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if ai == 0 {
		goto aa
	}
	c = m.T0[ai].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if c != 0 {
		goto ab
	}
	Fn3229(m)
	a = m.M
	w = h
	x = H
	goto g
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = m.G1
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+30277, b)
	a = m.M
	w = h
	x = H
	goto g
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if l == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
ac:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bo, b+72, int32(-2147483647), as)
	a = m.M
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
	if f != 0 {
		goto Y
	}
	aN = 154
	goto q
Z:
	az = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= az {
		aC = az
		goto r
	}
	aP = 154
	A = f
	I = c
	goto o
e:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		q = aK
		r = c
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	q = aM
	r = c
	goto d
J:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn4233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, u, L, B, N, C, O, aZ, a0, D, P, E, Q int32
	var v, a1, a2, a3, a4, a5, R, F, G, S, a6, T, U, H, k, l int32
	var a7, a8, a9, ba, V, bb, W, e, c, bc, X, bd, be, Y, I, bf int32
	var bg, bh, Z, bi, J, bj, n, aa, ab, bk, bl, bm, ac, f, bn, ad int32
	var bo, ae, bp, bq, i, w, af, ag, ah, ai, br, aj, bs, ak, bt, bu int32
	var g, bv, al, bw, am, bx, by, an, ao, ap, bz, aq, bA, ar, bB, bC int32
	var h, bD, as, bE, at, bF, bG, au, av, aw, bH, ax, bI, ay, bJ, bK int32
	var bL, bM, az, bN, aA, bO, aB, bP, bQ, bR, bS, aC, aD, aE, aF, aG int32
	var aH, o, p, aI, aJ, aK, aL, d, aM, aN, q, r, aO, aP, j, x int32
	var aQ, aR, s, y, bT, bU, bV, z, aS, aT, A, aU, aV, aW, t int32
	var bW int64
	_, _ = a3, bV
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bW = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto j
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 45683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+98279, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aW = m.G1
	Fn4117(m, aW+45654, 353, aW+1880)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 45683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+98279, b+32)
	a = m.M
	goto c
y:
	s = k + 2
	goto b
z:
	s = k + 3
	goto b
f:
	bb = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[150])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if X == 0 {
		goto A
	}
	bd = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = bd
B:
	I = 0
	if I <= Y {
		goto C
	}
	d = 354
a:
	aM = m.G1
	Fn4117(m, aM+45654, d, aM+1880)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		j = I
		goto h
	}
	q = aN
	r = I
k:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		j = r
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		j = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		t = j
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		t = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = j
	goto e
l:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto D
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a6 == 0 {
		s = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto E
	}
	H = T
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = H
	l = b + 72 + H<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a7 == 0 {
		s = k
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a8 != 0 {
		goto G
	}
	s = k + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn4188(m, l3, L, b+56, b+72, l2, u, a4+45683)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aZ = m.G1
	a0 = Fn4188(m, l3, L, b+56, b+72, l2, u, aZ+45683)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto j
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ba == 0 {
		goto z
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto F
	}
	goto f
A:
	be = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = be
	goto B
C:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[151])))
	bh = m.Env.PyObject_HasAttrWithError(m, e, bg)
	a = m.M
	switch bh + 1 {
	case 0:
		d = 356
		goto a
	case 1:
		goto m
	default:
	}
	Z = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[152])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[153])))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bi, J, bj)
	a = m.M
	if n == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		f = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	f = n
n:
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[154])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ae == 0 {
		goto M
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	i = bp
N:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto O
	}
	if 1073741823 < w {
		goto o
	}
	af = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ag = m.Env.PyObject_IsInstance(m, e, i)
	a = m.M
	if ag != -1 {
		goto P
	}
	o = i
	p = 357
p:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		d = p
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		d = p
		goto a
	}
	aK = o
	aL = p
Q:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	d = aL
	goto a
O:
	if w <= 1073741823 {
		goto R
	}
	d = 357
	goto a
q:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = c
		r = aD
		goto k
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = c
	r = aF
	goto k
m:
	bN = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[155])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aB == 0 {
		goto S
	}
	bP = m.G30
	bQ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, bP)
	a = m.M
	aC = bQ
T:
	if 0 <= aC {
		goto q
	}
	d = 362
	goto a
L:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ab, bl)
	a = m.M
	if bm != 0 {
		goto U
	}
	d = 357
	goto a
r:
	ac = Fn4133(m, J)
	a = m.M
	if ac != 0 {
		f = ac
		goto n
	}
	d = 357
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bq = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	i = bq
	goto N
P:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if ag == 0 {
		goto m
	}
	br = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[151])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ak == 0 {
		goto V
	}
	bt = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	g = bt
W:
	if g != 0 {
		goto X
	}
	d = 358
	goto a
V:
	bu = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	g = bu
	goto W
X:
	bv = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[156])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if am == 0 {
		goto Y
	}
	bx = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = bx
Z:
	if 0 <= an {
		goto aa
	}
	o = g
	p = 358
	goto p
Y:
	by = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = by
	goto Z
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bz = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[157])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ar == 0 {
		goto ab
	}
	bB = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bB
ac:
	if h != 0 {
		goto ad
	}
	d = 359
	goto a
ab:
	bC = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bC
	goto ac
ad:
	bD = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[158])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if at == 0 {
		goto ae
	}
	bF = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, h)
	a = m.M
	au = bF
af:
	if 0 <= au {
		goto ag
	}
	o = h
	p = 359
	goto p
ae:
	bG = m.Env.PyObject_SetAttr(m, c, as, h)
	a = m.M
	au = bG
	goto af
ag:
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
	bH = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[155])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if ay == 0 {
		goto ah
	}
	bJ = m.G31
	bK = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, bJ)
	a = m.M
	az = bK
ai:
	if 0 <= az {
		goto q
	}
	d = 360
	goto a
ah:
	bL = m.G31
	bM = m.Env.PyObject_SetAttr(m, c, ax, bL)
	a = m.M
	az = bM
	goto ai
S:
	bR = m.G30
	bS = m.Env.PyObject_SetAttr(m, c, aA, bR)
	a = m.M
	aC = bS
	goto T
R:
	aG = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	aH = 357
	if aG != 0 {
		d = aH
		goto a
	}
	aK = f
	aL = aH
	goto Q
}
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 30606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+98279, b)
	a = m.M
b:
	a0 = m.G1
	Fn5106(m, a0+30581, 133, a0+883)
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
	O = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[160])))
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
	Fn5106(m, aO+30581, g, aO+883)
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
	a4 = Fn5200(m, l3, l1+l2<<2, b+56, b+52, l2, D, a3+30606)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 30606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+98279, b+32)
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
	bE = m.G70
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
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[160])))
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
	S = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[160])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[162])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[163])))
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
	X = Fn5109(m, F)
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
	bq = m.G70
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	d = Fn5105(m, br, b+60, -2147483648)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[160])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[160])))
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
	bw = m.G70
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
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[160])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[164])))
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
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aZ, b, L, z, A, N, B, O, C, P, a0, a1, Q, a2, R int32
	var a3, S, D, T, a4, U, a5, V, E, a6, l, a7, a8, a9, n, W int32
	var X, o, Y, Z, p, aa, F, G, H, ab, ba, ac, bb, ad, I, bc int32
	var ae, bd, af, q, g, e, be, bf, bg, h, bh, ag, ah, ai, bi, bj int32
	var bk, r, aj, ak, s, al, am, an, c, ao, ap, aq, t, J, bl, bm int32
	var bn, ar, as, bo, bp, d, at, au, av, aw, bq, br, u, ax, K, ay int32
	var az, aA, aB, aC, bs, bt, bu, bv, bw, bx, aD, by, aE, bz, bA, aF int32
	var bB, aG, bC, aH, bD, bE, bF, bG, aI, aJ, aK, bH, bI, v, aL, aM int32
	var aN, aO, aP, aQ, aR, f, aS, i, w, aT, aU, x, aV, aW, y, aX int32
	var aY, j int32
	var bJ, bK int64
	_, _, _ = a9, bh, bk
	k = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == k {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81865
	bh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ag = h + 5792
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto B
	}
	ah = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto D
	}
	ai = h + 24710
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+98279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	an = m.G1
	Fn5247(m, an+80929, 272, an+910)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		j = i
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		j = i
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	j = i
	goto c
a:
	aS = m.G1
	Fn5247(m, aS+80929, f, aS+910)
	a = m.M
	i = 0
	goto h
F:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[167])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[168])))
	if J != bl {
		goto H
	}
	ar = 24
I:
	as = *(*int32)(unsafe.Add(a, uint32(t+ar)))
	if as == 0 {
		goto p
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ap, -2147483646, 0)
	a = m.M
	d = bo
J:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	av = 273
	if d == 0 {
		f = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto k
	}
	K = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		az = K
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto k
	}
	az = ay
L:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if u == 0 {
		f = av
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[170])))
	if bt == 0 {
		goto s
	}
	bu = m.G5
	if g != bu {
		goto s
	}
	bv = m.G23
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn5295(m, bw)
	a = m.M
	f = 274
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	be = m.G1
	bf = m.G6
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+46286)
	a = m.M
	f = 273
	goto a
l:
	switch l2 + -1 {
	case 0:
		F = 0
		G = k
		goto t
	case 1:
		Z = k
		goto u
	case 2:
		goto M
	default:
		goto y
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	a0 = m.G1
	a1 = Fn5288(m, l3, l1+l2<<2, b+64, b+80, l2, z, a0+81865)
	a = m.M
	if a1 < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		D = Q
		goto N
	}
	a2 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < R {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	D = S
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		E = T
		goto P
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
Q:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	E = V
P:
	if l2 != 0 {
		q = D
		g = E
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 != 0 {
		q = D
		g = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, l+98279, b+32)
	a = m.M
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		I = F
		goto V
	}
	ba = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ac {
		goto W
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac + 1
W:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	I = ad
V:
	if G != 0 {
		q = I
		g = G
		goto d
	}
	bc = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ae {
		goto X
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ae + 1
X:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	q = I
	g = af
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	F = p
	G = Z
	goto t
M:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	Z = o
	goto u
z:
	ag = h + 6863
	goto A
B:
	ah = 1
	goto C
D:
	ai = h + 98896
	goto E
p:
	bp = m.Env.PyObject_VectorcallDict(m, t, ap, int32(-2147483646), int32(0))
	a = m.M
	d = bp
	goto J
H:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bm&8 == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bn
	goto I
s:
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[171])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aE == 0 {
		goto aa
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, g)
	a = m.M
	aF = bz
ab:
	if 0 <= aF {
		goto ac
	}
	f = 275
	goto a
aa:
	bA = m.Env.PyObject_SetAttr(m, c, aD, g)
	a = m.M
	aF = bA
	goto ab
ac:
	bB = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[172])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aH == 0 {
		goto ad
	}
	bD = m.G30
	bE = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, bD)
	a = m.M
	aI = bE
ae:
	if 0 <= aI {
		goto af
	}
	f = 276
	goto a
ad:
	bF = m.G30
	bG = m.Env.PyObject_SetAttr(m, c, aG, bF)
	a = m.M
	aI = bG
	goto ae
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ag:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483647), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if v == 0 {
		f = 277
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		i = aP
		goto h
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	i = aR
	goto h
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, q, U, B, V, C, W, D, X, E, a5, a6, F int32
	var Y, G, Z, H, aa, r, a7, a8, a9, I, ba, bb, ab, ac, J, K int32
	var bc, L, N, f, g, bd, be, bf, bg, ad, ae, bh, bi, bj, O, bk int32
	var k, af, ag, bl, bm, bn, ah, d, bo, ai, bp, aj, bq, br, c, ak int32
	var al, am, bs, P, bt, l, an, ao, bu, bv, bw, ap, e, bx, aq, by int32
	var ar, bz, bA, h, as, at, bB, bC, Q, R, au, av, aw, ax, i, n int32
	var ay, az, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, t int32
	var aM, aN, aO, aP, aQ, j, u, aR, aS, v, aT, aU, w, aV, aW, o int32
	var x, bD, bE, bF, y, aX, aY, z, aZ, a0, A, a1, a2, a3, p int32
	var bG, bH int64
	_, _ = a9, bF
	S = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == S {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 20134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, r+98279, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a3 = m.G1
	Fn5456(m, a3+20091, 451, a3+939)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 20134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, x+98279, b+32)
	a = m.M
	goto c
E:
	o = g + 2
	goto b
F:
	o = g + 3
	goto b
G:
	o = l2 + K
	goto b
f:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[176])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177])))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bj, O, bk)
	a = m.M
	if k == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		d = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	d = k
p:
	bo = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[178])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aj == 0 {
		goto I
	}
	bq = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	c = bq
J:
	if c == 0 {
		t = d
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[176])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[177])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if l == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
	e = l
s:
	bx = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[179])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ar == 0 {
		goto L
	}
	bz = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bz
M:
	if h == 0 {
		t = e
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G43
	if bB == bC {
		goto N
	}
	i = 0
	n = c
	ay = b + 80 | 4
	az = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aA = 0
	s = Fn5445(m, n, ay, az, aA)
	a = m.M
	if i == aA {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if s == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		j = aJ
		goto x
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	j = aL
x:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		p = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		p = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = j
	goto e
y:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto P
	}
	J = b + 64 + l2<<2
	K = 0
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if bc == 0 {
		goto G
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto Q
	}
	N = l2 + L
P:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 64 + N<<2
	g = N
R:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		o = g
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto S
	}
	o = g + 1
	goto b
B:
	I = 0
	ba = m.G1
	bb = Fn5575(m, l3, U, b+80, I, b+64, l2, q, ba+20134, I)
	a = m.M
	if bb < I {
		goto c
	}
	goto y
m:
	if l2 != 3 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = 0
	a5 = m.G1
	a6 = Fn5575(m, l3, U, b+80, E, b+64, l2, q, a5+20134, E)
	a = m.M
	if a6 < E {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto y
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
S:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto F
	}
	ad = g + 4
	if ad != 3 {
		f = f + 16
		g = ad
		goto R
	}
	goto f
a:
	aQ = m.G1
	Fn5456(m, aQ+20091, 453, aQ+939)
	a = m.M
	j = 0
	goto x
H:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Z
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, ag, bm)
	a = m.M
	if bn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ah = Fn5459(m, O)
	a = m.M
	if ah == 0 {
		goto a
	}
	d = ah
	goto p
I:
	br = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	c = br
	goto J
l:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
q:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	goto l
K:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto aa
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ao, bv)
	a = m.M
	if bw == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ap = Fn5459(m, P)
	a = m.M
	if ap == 0 {
		goto l
	}
	e = ap
	goto s
L:
	bA = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bA
	goto M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	i = R
	n = Q
	ay = b + 80
	az = 4
	goto O
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89170
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ae = o + 5792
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
	ag = o + 24710
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+98279, b)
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
	Fn5456(m, aj+88918, 595, aj+939)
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
	Fn5456(m, a4+88918, l, a4+939)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[182])))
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
	bc = Fn5575(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bb+89170, J)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+98279, b+32)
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
	ae = o + 6863
	goto E
F:
	af = 1
	goto G
H:
	ag = o + 98896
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[183])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bt = m.G17
	if bs == bt {
		q = A
		goto U
	}
	an = Fn5588(m, A, br)
	a = m.M
	if an == 0 {
		goto t
	}
	q = an
U:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[184])))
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
	by = m.G69
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[185])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[182])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[186])))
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
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89170
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ae = o + 5792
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
	ag = o + 24710
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+98279, b)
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
	Fn5456(m, aj+88866, 807, aj+939)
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
	Fn5456(m, a4+88866, l, a4+939)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[182])))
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
	bc = Fn5575(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bb+89170, J)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+98279, b+32)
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
	ae = o + 6863
	goto E
F:
	af = 1
	goto G
H:
	ag = o + 98896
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[183])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bt = m.G17
	if bs == bt {
		q = A
		goto U
	}
	an = Fn5588(m, A, br)
	a = m.M
	if an == 0 {
		goto t
	}
	q = an
U:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[184])))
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
	by = m.G69
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[185])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[182])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[186])))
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
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a4, b, S, E, F, T, a5, a6, U, a7, V, a8, W, G, X int32
	var a9, s, Y, H, ba, t, bb, bc, bd, u, Z, aa, I, ab, be, ac int32
	var bf, bg, bh, v, ad, bi, J, K, ae, bj, bk, L, bl, o, af, w int32
	var bm, bn, bo, x, ag, ah, y, ai, aj, ak, al, bp, bq, br, am, f int32
	var bs, an, bt, ao, bu, bv, c, ap, aq, ar, bw, N, bx, p, as, at int32
	var by, bz, bA, au, g, bB, av, bC, aw, bD, bE, d, ax, ay, bF, bG int32
	var O, P, az, aA, aB, aC, h, e, aD, aE, bH, n, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, z, aP, aQ, A, Q, aR, aS, i, k, j int32
	var aT, aU, aV, aW, l, aX, q, B, aY, aZ, C, a0, a1, D, a2, a3 int32
	var r int32
	var bI, bJ int64
	_, _ = bd, bo
	R = 0
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	if l3 == R {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 68311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+98279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	ak = m.G1
	Fn5725(m, ak+68304, 251, ak+2436)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = q
	goto d
a:
	aX = m.G1
	Fn5725(m, aX+68304, l, aX+2436)
	a = m.M
	q = 0
	goto o
j:
	bs = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[192])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ao == 0 {
		goto C
	}
	bu = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	c = bu
D:
	if c != 0 {
		goto E
	}
	A = f
	Q = 252
F:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if c == 0 {
		l = Q
		goto a
	}
	i = 0
	k = c
	j = Q
b:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if i == 0 {
		l = j
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		l = j
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		l = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto a
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto r
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, al, bq)
	a = m.M
	if br != 0 {
		goto H
	}
	l = 252
	goto a
k:
	ae = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[190])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[191])))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, L, bl)
	a = m.M
	if o == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
	f = o
	goto j
m:
	if l2 != 1 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	be = m.G31
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto J
	}
	bf = m.G31
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
J:
	bg = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[189])))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	bi = m.G31
	J = v
	K = bi
	goto k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
n:
	a5 = m.G1
	a6 = Fn5771(m, l3, l1+l2<<2, b+80, b+64, l2, E, a5+68311)
	a = m.M
	if a6 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U != 0 {
		G = U
		goto L
	}
	a7 = m.G31
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < V {
		goto M
	}
	a8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a8))) = V + 1
M:
	W = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	G = W
L:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		H = X
		goto N
	}
	a9 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[189])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	H = s
N:
	if l2 != 0 {
		J = H
		K = G
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba != 0 {
		J = H
		K = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 68311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+98279, b+32)
	a = m.M
	goto e
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	goto n
r:
	am = Fn5731(m, L)
	a = m.M
	if am != 0 {
		f = am
		goto j
	}
	l = 252
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
C:
	bv = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	c = bv
	goto D
E:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ar = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[190])))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[191])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bw, N, bx)
	a = m.M
	if p == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		g = p
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
	g = p
t:
	bB = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[193])))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aw == 0 {
		goto R
	}
	bD = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	d = bD
S:
	if d != 0 {
		goto T
	}
	A = g
	Q = 253
	goto F
u:
	i = 0
	k = c
	j = 253
	goto b
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto U
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, at, bz)
	a = m.M
	if bA == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	au = Fn5731(m, N)
	a = m.M
	if au == 0 {
		goto u
	}
	g = au
	goto t
R:
	bE = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	d = bE
	goto S
T:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G43
	if bF == bG {
		goto V
	}
	h = c
	e = 0
	aD = b + 80 | 4
	aE = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bH = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[194])))
	if n == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
Y:
	aG = m.Env.PyObject_Vectorcall(m, h, aD, aE, n)
	a = m.M
	if e == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aG != 0 {
		q = aG
		goto o
	}
	l = 252
	goto a
V:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	h = O
	e = P
	aD = b + 80
	aE = 2
	goto W
X:
	z = 252
	if e == 0 {
		i = d
		k = h
		j = z
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		i = d
		k = h
		j = z
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		i = d
		k = h
		j = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = z
	goto b
}
func Fn5805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, G, H, I, X, ba, bb, Y, bc, Z, bd, aa, J, ab int32
	var be, n, ac, K, ad, bf, ae, bg, af, L, ag, bh, ah, bi, ai, N int32
	var bj, o, bk, bl, bm, p, aj, ak, O, al, bn, am, bo, bp, bq, q int32
	var an, br, r, bs, ao, bt, s, P, Q, R, S, ap, bu, bv, T, bw int32
	var h, aq, t, bx, by, bz, u, ar, as, v, at, au, w, av, aw, x int32
	var ax, ay, az, aA, bA, bB, bC, aB, d, bD, aC, bE, aD, bF, bG, f int32
	var y, aE, bH, bI, i, j, aF, aG, U, V, aH, aI, c, e, z, A int32
	var bJ, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, k, B, aY, aZ, C, a0, a1, D, a2, a3, E, a4, a5, F, a6 int32
	var a7, l int32
	var a8, bK, bL, bM int64
	_, _ = bm, bz
	W = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	G = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == W {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 68558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, t+98279, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	az = m.G1
	Fn5725(m, az+68551, 313, az+2436)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		l = k
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		l = k
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = k
	goto c
a:
	aX = m.G1
	Fn5725(m, aX+68551, 333, aX+2436)
	a = m.M
	k = 0
	goto t
m:
	bD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[198])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aD == 0 {
		goto B
	}
	bF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	f = bF
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto D
	}
	if 1073741823 < y {
		goto u
	}
	aE = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G43
	if bH == bI {
		goto E
	}
	c = 0
	e = f
	z = b + 96 | 4
	A = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bJ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[199])))
	if g == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
G:
	aK = m.Env.PyObject_Vectorcall(m, e, z, A, g)
	a = m.M
	if c == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aK == 0 {
		goto a
	}
	k = aK
	goto t
H:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto I
	}
	bA = m.G11
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aA, bB)
	a = m.M
	if bC == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aB = Fn5731(m, T)
	a = m.M
	if aB == 0 {
		goto a
	}
	d = aB
	goto m
p:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[190])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[191])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if h == 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		d = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	d = h
	goto m
r:
	if l2 != 1 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bn = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < am {
		goto K
	}
	bo = m.G30
	*(*int32)(unsafe.Add(a, uint32(bo))) = am + 1
K:
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[189])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	br = m.G30
	r = *(*int32)(unsafe.Add(a, uint32(br)))
	if r < 1073741824 {
		goto M
	}
	bs = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
x:
	s = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	P = s
	Q = q
	R = s
	S = s
	goto p
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	ba = m.G1
	bb = Fn5771(m, l3, l1+l2<<2, b+96, b+64, l2, H, ba+68558)
	a = m.M
	if bb < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		J = Y
		goto N
	}
	bc = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Z {
		goto O
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z + 1
O:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	J = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		K = ab
		goto P
	}
	be = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[189])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	K = n
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad != 0 {
		L = ad
		goto R
	}
	bf = m.G30
	ae = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ae {
		goto S
	}
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(bg))) = ae + 1
S:
	af = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	L = af
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag != 0 {
		N = ag
		goto T
	}
	bh = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto U
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
U:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	N = ai
T:
	if l2 != 0 {
		P = N
		Q = K
		R = J
		S = L
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj != 0 {
		P = N
		Q = K
		R = J
		S = L
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 68558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+98279, b+32)
	a = m.M
	goto d
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto s
M:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(ao))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if r == 1073741823 {
		goto x
	}
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(bt))) = r + 2
	goto x
B:
	bG = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	f = bG
	goto C
y:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
D:
	if 1073741823 < y {
		goto a
	}
	aV = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto a
	}
	aW = d
	goto y
E:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
W:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
X:
	U = 2
	V = b + 96
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	z = V
	A = U
	goto n
F:
	if c == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU == 0 {
		aW = e
		goto y
	}
	goto a
	goto a
}
func Fn5806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, G, H, I, X, ba, bb, Y, bc, Z, bd, aa, J, ab int32
	var be, ac, bf, ad, K, ae, bg, n, af, L, ag, bh, ah, bi, ai, N int32
	var bj, o, bk, bl, bm, p, aj, ak, O, al, bn, q, bo, am, bp, bq int32
	var br, r, an, bs, ao, bt, s, P, Q, R, S, ap, bu, bv, T, bw int32
	var h, aq, t, bx, by, bz, u, ar, as, v, at, au, w, av, aw, x int32
	var ax, ay, az, aA, bA, bB, bC, aB, d, bD, aC, bE, aD, bF, bG, f int32
	var y, aE, bH, bI, i, j, aF, aG, U, V, aH, aI, c, e, z, A int32
	var bJ, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, k, B, aY, aZ, C, a0, a1, D, a2, a3, E, a4, a5, F, a6 int32
	var a7, l int32
	var a8, bK, bL, bM int64
	_, _ = bm, bz
	W = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	G = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == W {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 68800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, t+98279, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	az = m.G1
	Fn5725(m, az+68793, 336, az+2436)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		l = k
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		l = k
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = k
	goto c
a:
	aX = m.G1
	Fn5725(m, aX+68793, 357, aX+2436)
	a = m.M
	k = 0
	goto t
m:
	bD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[204])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aD == 0 {
		goto B
	}
	bF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	f = bF
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto D
	}
	if 1073741823 < y {
		goto u
	}
	aE = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G43
	if bH == bI {
		goto E
	}
	c = 0
	e = f
	z = b + 96 | 4
	A = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bJ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[205])))
	if g == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
G:
	aK = m.Env.PyObject_Vectorcall(m, e, z, A, g)
	a = m.M
	if c == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aK == 0 {
		goto a
	}
	k = aK
	goto t
H:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto I
	}
	bA = m.G11
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aA, bB)
	a = m.M
	if bC == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aB = Fn5731(m, T)
	a = m.M
	if aB == 0 {
		goto a
	}
	d = aB
	goto m
p:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[190])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[191])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if h == 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		d = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	d = h
	goto m
r:
	if l2 != 1 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bn = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(bn)))
	if q < 1073741824 {
		goto K
	}
	bo = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
x:
	bq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[203])))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bs = m.G30
	ao = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ao {
		goto M
	}
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(bt))) = ao + 1
M:
	s = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	P = s
	Q = r
	R = s
	S = s
	goto p
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	ba = m.G1
	bb = Fn5771(m, l3, l1+l2<<2, b+96, b+64, l2, H, ba+68800)
	a = m.M
	if bb < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		J = Y
		goto N
	}
	bc = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Z {
		goto O
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z + 1
O:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	J = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		K = ab
		goto P
	}
	be = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto Q
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
Q:
	ad = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	K = ad
P:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae != 0 {
		L = ae
		goto R
	}
	bg = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[203])))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	L = n
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag != 0 {
		N = ag
		goto T
	}
	bh = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto U
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
U:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	N = ai
T:
	if l2 != 0 {
		P = N
		Q = L
		R = J
		S = K
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj != 0 {
		P = N
		Q = L
		R = J
		S = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 68800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+98279, b+32)
	a = m.M
	goto d
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto s
K:
	am = m.G30
	*(*int32)(unsafe.Add(a, uint32(am))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	if q == 1073741823 {
		goto x
	}
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(bp))) = q + 2
	goto x
B:
	bG = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	f = bG
	goto C
y:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
D:
	if 1073741823 < y {
		goto a
	}
	aV = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto a
	}
	aW = d
	goto y
E:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
W:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
X:
	U = 2
	V = b + 96
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	z = V
	A = U
	goto n
F:
	if c == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU == 0 {
		aW = e
		goto y
	}
	goto a
	goto a
}
func Fn5984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	bL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 70651
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	aB = e + 5792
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
	aD = e + 24710
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, e+98279, b)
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
	Fn5925(m, aK+70644, 83, aK+1863)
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
	Fn5925(m, a6+70644, 102, a6+1863)
	a = m.M
	k = 0
	goto s
l:
	aN = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[212])))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[214])))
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
	aX = Fn5947(m, j, aV, aW)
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
	aM = Fn5924(m, Z)
	a = m.M
	if aM == 0 {
		goto a
	}
	c = aM
	goto l
d:
	az = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[212])))
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[213])))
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
	bj = Fn5967(m, l3, l1+l2<<2, b+80, P, b+64, l2, J, bi+70651, P)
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
	n = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[209])))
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
	o = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[210])))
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
	p = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[211])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 70651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, q+98279, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[209])))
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
	w = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[210])))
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
	x = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[211])))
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
	aB = e + 6863
	goto E
F:
	aC = 1
	goto G
H:
	aD = e + 98896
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
	aQ = Fn5924(m, aa)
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
func Fn7304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, S, a6, u, T, C, U, D, V, E, a7, a8, F, W, G int32
	var X, v, a9, ba, bb, H, bc, bd, Y, I, J, Z, be, aa, ab, K int32
	var h, i, bf, bg, bh, bi, ac, g, L, ad, bj, c, bk, bl, ae, af int32
	var bm, bn, d, w, ag, bo, N, bp, n, ah, ai, bq, br, bs, aj, e int32
	var bt, ak, bu, al, bv, bw, j, bx, by, O, P, am, an, ao, ap, o int32
	var k, aq, ar, as, p, at, au, av, aw, ax, ay, f, az, aA, aB, aC int32
	var aD, aE, bz, bA, Q, R, aF, aG, aH, aI, q, aJ, l, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, r, x, aW, aX, y, aY, aZ int32
	var s, z, bB, bC, bD, A, a0, a1, B, a2, a3, a4, t int32
	var bE int64
	_, _ = bb, bD
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bE = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 69872
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+98279, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a4 = m.G1
	Fn7225(m, a4+69867, 220, a4+772)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 69872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+98279, b+32)
	a = m.M
	goto b
B:
	s = h + 2
	goto a
C:
	s = h + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		c = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bj
D:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[217])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if af == 0 {
		goto E
	}
	bm = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	d = bm
F:
	w = 0
	if d == w {
		f = w
		goto f
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[218])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[219])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if n == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		e = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	e = n
o:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[220])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto H
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	j = bv
I:
	if j != 0 {
		goto J
	}
	f = e
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aV = m.G1
	Fn7225(m, aV+69867, 221, aV+772)
	a = m.M
	r = 0
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = r
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		t = r
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = r
	goto d
q:
	Y = (2 - l2) & 3
	if Y == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	Z = Y
M:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be == 0 {
		s = I
		goto a
	}
	aa = I + 1
	ab = Z + -1
	if ab != 0 {
		I = aa
		J = J + 4
		Z = ab
		goto M
	}
	K = aa
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = K
	i = b + 56 + K<<2
N:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf == 0 {
		s = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bg != 0 {
		goto O
	}
	s = h + 1
	goto a
y:
	H = 0
	bc = m.G1
	bd = Fn7273(m, l3, T, b+64, H, b+56, l2, u, bc+69872, H)
	a = m.M
	if bd < H {
		goto b
	}
	goto q
m:
	if l2 != 2 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	a7 = m.G1
	a8 = Fn7273(m, l3, T, b+64, E, b+56, l2, u, a7+69872, E)
	a = m.M
	if a8 < E {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
O:
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bh == 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bi == 0 {
		goto C
	}
	ac = h + 4
	if ac != 2 {
		h = ac
		i = i + 16
		goto N
	}
	goto e
E:
	bn = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	d = bn
	goto F
T:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G43
	if bz == bA {
		goto U
	}
	q = c
	aJ = b + 68
	l = 0
	aK = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aL = 0
	aM = Fn7227(m, q, aJ, aK, aL)
	a = m.M
	if l == aL {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aM != 0 {
		r = aM
		goto K
	}
	goto g
G:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs == 0 {
		f = w
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn7228(m, N)
	a = m.M
	if aj == 0 {
		f = w
		goto f
	}
	e = aj
	goto o
H:
	bw = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	j = bw
	goto I
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G43
	if bx == by {
		goto X
	}
	o = e
	k = 0
	aq = b + 68
	ar = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	as = 0
	p = Fn7227(m, o, aq, ar, as)
	a = m.M
	if k == as {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p != 0 {
		goto T
	}
	f = 0
	goto f
X:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	o = O
	k = P
	aq = b + 64
	ar = 3
	goto Y
U:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ac:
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
	q = Q
	aJ = b + 64
	l = R
	aK = 3
	goto V
}
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aW, b, Q, q, R, B, S, C, T, D, U, aX, aY, E, V int32
	var F, W, G, X, r, aZ, a0, a1, a2, a3, Y, Z, H, I, a4, J int32
	var K, j, k, a5, a6, a7, a8, aa, a9, ab, c, i, ac, ba, bb, ad int32
	var ae, af, ag, ah, bc, bd, g, ai, aj, be, ak, bf, al, bg, bh, e int32
	var n, am, an, L, bi, ao, bj, bk, d, ap, aq, ar, as, at, au, bl int32
	var bm, s, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, l, aF, bn int32
	var t, N, O, aG, aH, aI, h, u, aJ, aK, v, aL, aM, w, aN, aO int32
	var o, x, bo, bp, bq, y, aP, aQ, z, aR, aS, A, aT, aU, aV, p int32
	var br, bs int64
	_, _ = a1, bq
	P = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == P {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 29869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+98279, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aV = m.G1
	Fn7320(m, aV+29861, 46, aV+2004)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 29869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+98279, b+32)
	a = m.M
	goto d
B:
	o = k + 2
	goto b
C:
	o = k + 3
	goto b
D:
	o = l2 + I
	goto b
g:
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[223])))
	if c != i {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ad = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if ad != 0 {
		f = ad
		goto c
	}
	aH = 48
G:
	aI = m.G1
	Fn7320(m, aI+29861, aH, aI+2004)
	a = m.M
	h = 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = h
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		p = h
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		p = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto f
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		K = l2
		goto H
	}
	H = b + 80 + l2<<2
	I = 0
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		goto D
	}
	J = I + 1
	if Z^J != 3 {
		H = H + 4
		I = J
		goto I
	}
	K = l2 + J
H:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + K<<2
	k = K
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5 == 0 {
		o = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a6 != 0 {
		goto K
	}
	o = k + 1
	goto b
y:
	a2 = m.G1
	a3 = Fn7360(m, l3, R, b+64, b+80, l2, q, a2+29869)
	a = m.M
	if a3 < 0 {
		goto d
	}
	goto q
m:
	if l2 != 3 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aX = m.G1
	aY = Fn7360(m, l3, R, b+64, b+80, l2, q, aX+29869)
	a = m.M
	if aY < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto q
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto n
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto o
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a7 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a8 == 0 {
		goto C
	}
	aa = k + 4
	if aa != 3 {
		j = j + 16
		k = aa
		goto J
	}
	goto g
r:
	if 1073741823 < N {
		h = t
		goto h
	}
	aG = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aG
	if aG != 0 {
		h = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = t
	goto h
a:
	aF = m.G1
	Fn7320(m, aF+29861, l, aF+2004)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 0
	N = bn
	O = g
	goto r
s:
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
	if d == 0 {
		l = n
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		l = n
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		l = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = n
	goto a
c:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az <= 1073741823 {
		goto R
	}
	h = f
	goto h
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g == 0 {
		aH = 50
		goto G
	}
	be = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[225])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if al == 0 {
		goto T
	}
	bg = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	e = bg
U:
	n = 51
	if e == 0 {
		l = n
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[225])))
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[223])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ao == 0 {
		goto V
	}
	bj = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	d = bj
W:
	if d == 0 {
		goto s
	}
	ap = Fn7372(m, e, d)
	a = m.M
	if ap < 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if ap == 0 {
		f = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483645), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if s != 0 {
		goto Y
	}
	l = 52
	goto a
T:
	bh = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	e = bh
	goto U
V:
	bk = m.Env.PyObject_GetAttr(m, L, an)
	a = m.M
	d = bk
	goto W
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		f = g
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		f = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = g
	goto c
R:
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	t = f
	N = aA
	O = f
	goto r
}
func Fn8490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, O, a3, s, P, D, Q, E, R, a4, a5, F, S, G, T int32
	var t, a6, a7, a8, a9, ba, U, H, I, V, bb, W, X, J, i, j int32
	var bc, bd, be, bf, Y, Z, k, c, bg, K, bh, o, aa, ab, bi, bj int32
	var bk, ac, e, bl, ad, bm, ae, bn, bo, f, u, af, bp, bq, L, N int32
	var ag, ah, ai, aj, p, l, ak, al, v, am, an, ao, ap, aq, ar, br int32
	var bs, bt, bu, as, at, au, av, aw, ax, bv, bw, g, ay, az, bx, aA int32
	var by, aB, bz, bA, aC, aD, aE, h, bB, aF, bC, aG, bD, bE, aH, aI int32
	var aJ, aK, aL, aM, aN, w, x, aO, aP, aQ, aR, d, aS, n, y, aT int32
	var aU, z, aV, aW, q, A, bF, bG, bH, B, aX, aY, C, aZ, a0, a1 int32
	var r int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+98279, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn8378(m, a1+78680, 520, a1+1789)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, A+98279, b+32)
	a = m.M
	goto d
D:
	q = i + 2
	goto b
E:
	q = i + 3
	goto b
g:
	Z = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[228])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[229])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if o == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		e = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	e = o
m:
	bl = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[230])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ae == 0 {
		goto G
	}
	bn = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	f = bn
H:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto I
	}
	if 1073741823 < u {
		goto n
	}
	af = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G43
	if bp == bq {
		goto J
	}
	p = f
	l = 0
	ak = b + 68
	al = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	v = Fn8385(m, p, ak, al)
	a = m.M
	if l == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if v != 0 {
		goto L
	}
	d = 521
a:
	aS = m.G1
	Fn8378(m, aS+78680, d, aS+1789)
	a = m.M
	n = 0
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = n
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		r = n
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = n
	goto f
q:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto M
	}
	H = l2
	I = b + 56 + l2<<2
	V = U
N:
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if bb == 0 {
		q = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto N
	}
	J = W
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = J
	j = b + 56 + J<<2
O:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if bc == 0 {
		q = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bd != 0 {
		goto P
	}
	q = i + 1
	goto b
A:
	a9 = m.G1
	ba = Fn8419(m, l3, P, b+64, b+56, l2, s, a9+81865)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a4 = m.G1
	a5 = Fn8419(m, l3, P, b+64, b+56, l2, s, a4+81865)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
P:
	be = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bf == 0 {
		goto E
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto O
	}
	goto g
F:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ab, bj)
	a = m.M
	if bk != 0 {
		goto U
	}
	d = 521
	goto a
r:
	ac = Fn8384(m, K)
	a = m.M
	if ac != 0 {
		e = ac
		goto m
	}
	d = 521
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
G:
	bo = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	f = bo
	goto H
s:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	goto a
t:
	if av == 0 {
		goto V
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
W:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g != 0 {
		goto X
	}
	d = 523
	goto a
I:
	if u <= 1073741823 {
		goto Y
	}
	d = 521
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	p = L
	l = N
	ak = b + 64
	al = 3
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	br = m.G31
	if k == br {
		goto x
	}
	bs = m.G30
	if k == bs {
		goto x
	}
	bt = m.G5
	if k != bt {
		goto ab
	}
x:
	bu = m.G31
	av = base.B2i32(k == bu)
	goto t
ab:
	as = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= as {
		av = as
		goto t
	}
	d = 522
	goto a
Y:
	at = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 521
	if at != 0 {
		d = au
		goto a
	}
	aQ = au
	aR = e
	goto s
y:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		d = w
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		d = w
		goto a
	}
	aQ = w
	aR = x
	goto s
c:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		n = aL
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	n = aN
	goto p
z:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto c
V:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto ac
	}
	d = 525
	goto a
X:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[232])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aB == 0 {
		goto ad
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, g)
	a = m.M
	aC = bz
ae:
	if 0 <= aC {
		goto af
	}
	w = 523
	x = g
	goto y
ad:
	bA = m.Env.PyObject_SetAttr(m, c, aA, g)
	a = m.M
	aC = bA
	goto ae
af:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE == 0 {
		aK = g
		goto z
	}
	goto c
ac:
	bB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[232])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aG == 0 {
		goto ag
	}
	bD = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, h)
	a = m.M
	aH = bD
ah:
	if 0 <= aH {
		goto ai
	}
	w = 525
	x = h
	goto y
ag:
	bE = m.Env.PyObject_SetAttr(m, c, aF, h)
	a = m.M
	aH = bE
	goto ah
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto c
	}
	aK = h
	goto z
}
func Fn8495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, ae, bg, z, af, Q, ag, R, ah, bh, bi, S, ai, T, aj int32
	var A, bj, bk, bl, bm, bn, ak, U, V, al, bo, am, an, W, o, p int32
	var bp, bq, br, bs, ao, bt, ap, i, X, bu, aq, bv, bw, d, ar, bx int32
	var by, as, at, au, av, aw, B, bz, ax, bA, Y, C, D, E, ay, F int32
	var c, q, g, h, bB, bC, az, bD, Z, aA, aa, aB, ab, aC, ac, aD int32
	var aE, bE, bF, bG, aF, aG, aH, e, r, aI, aJ, bH, aK, bI, aL, bJ int32
	var bK, j, aM, aN, aO, bL, aP, bM, aQ, bN, bO, f, aR, aS, bP, bQ int32
	var G, aT, ad, aU, aV, aW, aX, aY, H, s, I, J, aZ, a0, k, l int32
	var n, a1, a2, t, u, a3, v, w, a4, a5, K, a6, a7, L, a8, a9 int32
	var x, N, bR, bS, bT, O, ba, bb, P, bc, bd, be, y int32
	var bU int64
	_, _ = bl, bT
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bU = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 90841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24710
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+98279, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	be = m.G1
	Fn8378(m, be+90783, 554, be+1789)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 90841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24710
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, N+98279, b+32)
	a = m.M
	goto b
C:
	x = o + 2
	goto a
D:
	x = o + 3
	goto a
e:
	bt = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[232])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aq == 0 {
		goto E
	}
	bv = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, X, ap)
	a = m.M
	d = bv
F:
	if d != 0 {
		goto G
	}
	t = 0
	u = 556
f:
	a3 = m.G1
	Fn8378(m, a3+90783, u, a3+1789)
	a = m.M
	v = t
	w = 0
H:
	if v == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		y = w
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		y = w
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = w
	goto d
s:
	ak = (2 - l2) & 3
	if ak == 0 {
		W = l2
		goto I
	}
	U = l2
	V = b + 72 + l2<<2
	al = ak
J:
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if bo == 0 {
		x = U
		goto a
	}
	am = U + 1
	an = al + -1
	if an != 0 {
		U = am
		V = V + 4
		al = an
		goto J
	}
	W = am
I:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = W
	p = b + 72 + W<<2
K:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp == 0 {
		x = o
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bq != 0 {
		goto L
	}
	x = o + 1
	goto a
z:
	bm = m.G1
	bn = Fn8419(m, l3, af, b+56, b+72, l2, z, bm+90841)
	a = m.M
	if bn < 0 {
		goto b
	}
	goto s
q:
	if l2 != 2 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	bh = m.G1
	bi = Fn8419(m, l3, af, b+56, b+72, l2, z, bh+90841)
	a = m.M
	if bi < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto r
L:
	br = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if br == 0 {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bs == 0 {
		goto D
	}
	ao = o + 4
	if ao != 2 {
		o = ao
		p = p + 16
		goto K
	}
	goto e
E:
	bw = m.Env.PyObject_GetAttr(m, X, ap)
	a = m.M
	d = bw
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G20
	if ar == bx {
		goto Q
	}
	by = m.G21
	if ar != by {
		goto R
	}
Q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto S
	}
	F = 0
	c = d
	q = 0
m:
	g = 0
	h = F
g:
	if q != 0 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G20
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB != bC {
		goto U
	}
	if az <= h {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bD+h<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aA < 1073741824 {
		ab = Z
		aC = aA
		goto t
	}
	ac = Z
u:
	e = ac
	r = h + 1
V:
	if g == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[232])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aL == 0 {
		goto W
	}
	bJ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = bJ
X:
	if j != 0 {
		goto Y
	}
	k = e
	l = c
	n = 557
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		t = k
		u = n
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		t = k
		u = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = k
	u = n
	goto f
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if I == 0 {
		t = H
		u = J
		goto f
	}
	k = H
	l = I
	n = J
	goto i
w:
	if 1073741823 < Y {
		F = C
		c = D
		q = E
		goto m
	}
	ay = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		F = C
		c = D
		q = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = C
	c = D
	q = E
	goto m
R:
	av = 0
	aw = 556
	B = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if B != 0 {
		goto Z
	}
	H = av
	s = d
	I = 0
	J = aw
	goto o
S:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = 0
	Y = at
	C = au
	D = d
	E = au
	goto w
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if ax == 0 {
		H = av
		s = d
		I = B
		J = aw
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bA
	C = -1
	D = B
	E = ax
	goto w
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
aa:
	v = g
	w = i
	goto H
T:
	aD = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aD != 0 {
		e = aD
		r = h
		goto V
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto h
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = Fn8457(m, aE, bF)
	a = m.M
	if bG != 0 {
		goto ab
	}
	k = g
	l = c
	n = 556
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
	ac = ab
	goto u
U:
	if az <= h {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		ac = aa
		goto u
	}
	ab = aa
	aC = aB
	goto t
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
W:
	bK = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = bK
	goto X
Y:
	aM = m.Env.PySequence_Contains(m, j, e)
	a = m.M
	if !(0 <= aM) {
		H = e
		s = j
		I = c
		J = 557
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if aM != 1 {
		g = e
		h = r
		goto g
	}
	bL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[232])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aQ == 0 {
		goto ac
	}
	bN = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	f = bN
ad:
	aR = 558
	if f != 0 {
		goto ae
	}
	k = e
	l = c
	n = aR
	goto i
ac:
	bO = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	f = bO
	goto ad
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	G = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto p
	}
	ad = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		aV = ad
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU
ag:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if G == 0 {
		k = e
		l = c
		n = aR
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		g = e
		h = r
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		g = e
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	g = e
	h = r
	goto g
}
func Fn9588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a6, b, d, K, L, i, N, O, a7, E, F, P, Q, R, a8 int32
	var a9, j, S, T, U, V, W, X, Y, Z, aa, ab, u, ac, v, ba int32
	var bb, bc, g, bd, ad, be, bf, bg, w, e, bh, bi, ae, af, ag, G int32
	var x, H, ah, k, bj, ai, bk, aj, bl, bm, ak, al, am, an, bn, ao int32
	var bo, ap, bp, bq, br, bs, aq, p, bt, bu, bv, ar, as, at, y, I int32
	var bw, bx, by, au, av, bz, bA, l, aw, ax, bB, ay, bC, az, bD, bE int32
	var c, aA, aB, h, bF, aC, J, bG, bH, aD, bI, bJ, bK, bL, aE, z int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, n, q, r, aP, aQ, A int32
	var B, aR, aS, f, aT, t, C, aU, aV, aW, aX, aY, aZ, a0, D, bM int32
	var bN, bO, a1, a2, a3, a4, a5, s int32
	var bP int64
	_, _ = bc, bO
	o = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == o {
		s = o
		goto c
	}
	K = 1
	if K < l2 {
		goto y
	}
	L = K
z:
	i = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if i != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		s = o
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		a0 = o
		goto h
	}
	s = o
c:
	m.G0 = b + 80
	return s
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	a5 = m.G1
	Fn9448(m, a5+12171, 363, a5+741)
	a = m.M
	s = o
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 98896
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+98279, b+32)
	a = m.M
	goto b
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = a0
	goto c
A:
	a7 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	if l2 == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
B:
	Q = 1
	if l2 < Q {
		goto D
	}
	R = Q
E:
	a8 = m.G1
	a9 = Fn9537(m, l3, l1+l2<<2, b+64, d, b+60, R, E, a8+12525, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 < 0 {
		goto F
	}
	if 0 < l2 {
		g = j
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto G
	}
	T = l2
	U = S
H:
	if j == 0 {
		goto k
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto H
	}
	X = V
G:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	Y = X + -1
I:
	if j == 0 {
		goto k
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto I
	}
	g = j
e:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[237])))
	be = m.Env.PyDict_Pop(m, d, ad, b+64)
	a = m.M
	if be != 0 {
		goto J
	}
	bf = m.G54
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetObject(m, bg, ad)
	a = m.M
	f = 364
a:
	aT = m.G1
	Fn9448(m, aT+12171, f, aT+741)
	a = m.M
	t = 0
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		s = t
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		s = t
		goto c
	}
	a0 = t
	goto h
y:
	L = l2
	goto z
l:
	if l2 < 1 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	g = u
	goto e
D:
	R = l2
	goto E
F:
	if j == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, v+98279, b)
	a = m.M
	goto b
J:
	w = 364
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e == 0 {
		f = w
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G21
	if bh != bi {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto N
	}
	k = e
g:
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[238])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto O
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, g, ai, k)
	a = m.M
	ak = bl
P:
	al = 0
	if al <= ak {
		goto Q
	}
	n = k
	q = al
	r = 364
d:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if q == 0 {
		f = r
		goto a
	}
	A = q
	B = r
R:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		f = B
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
S:
	if 1073741823 < G {
		f = w
		goto a
	}
	aO = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = w
	goto a
p:
	if 1073741823 < H {
		k = x
		goto g
	}
	ah = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		k = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = x
	goto g
M:
	ag = m.Env.PySequence_Tuple(m, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto S
	}
	x = ag
	H = G
	goto p
N:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	x = e
	H = af
	goto p
O:
	bm = m.Env.PyObject_SetAttr(m, g, ai, k)
	a = m.M
	ak = bm
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[239])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ap == 0 {
		goto T
	}
	bp = m.G5
	bq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, g, ao, bp)
	a = m.M
	aq = bq
U:
	if 0 <= aq {
		goto V
	}
	f = 365
	goto a
T:
	br = m.G5
	bs = m.Env.PyObject_SetAttr(m, g, ao, br)
	a = m.M
	aq = bs
	goto U
V:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		bt = m.G1
		bu = m.G6
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		m.Env.PyErr_SetString(m, bv, bt+46286)
		a = m.M
		f = 366
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	as = b + 68
	at = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[240])))
	I = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[241])))
	if I != bw {
		goto X
	}
	au = 24
Y:
	av = *(*int32)(unsafe.Add(a, uint32(y+au)))
	if av == 0 {
		goto r
	}
	bz = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, as, -2147483646, 0)
	a = m.M
	l = bz
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if l != 0 {
		goto aa
	}
	f = 366
	goto a
r:
	bA = m.Env.PyObject_VectorcallDict(m, y, as, int32(-2147483646), int32(0))
	a = m.M
	l = bA
	goto Z
X:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bx&8 == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)+28))
	au = by
	goto Y
aa:
	bB = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[242])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if az == 0 {
		goto ab
	}
	bD = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, ay)
	a = m.M
	c = bD
ac:
	if c != 0 {
		goto ad
	}
	n = l
	q = 0
	r = 366
	goto d
ab:
	bE = m.Env.PyObject_GetAttr(m, l, ay)
	a = m.M
	c = bE
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h == 0 {
		A = c
		B = 366
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aC == 0 {
		goto ae
	}
	J = 366
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+15237)
	a = m.M
	if bH != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		z = aD
		goto u
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	bJ = m.G1
	bK = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+46857)
	a = m.M
	n = h
	q = c
	r = J
	goto d
u:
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
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		t = aL
		goto m
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	t = aN
	goto m
ae:
	aE = m.Env.PyObject_Call(m, c, i, h)
	a = m.M
	if aE != 0 {
		z = aE
		goto u
	}
	n = h
	q = c
	r = 366
	goto d
}
