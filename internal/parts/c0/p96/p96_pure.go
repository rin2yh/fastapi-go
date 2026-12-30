//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p95"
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
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aB, b, I, J, d, K, v, w, L, x, N, y, O, P, Q int32
	var aC, R, aD, S, T, z, A, aE, B, C, e, f, aF, aG, aH, aI int32
	var U, D, V, E, W, F, X, l, aJ, aK, aL, Y, G, aM, H, aN int32
	var i, Z, aa, aO, aP, aQ, ab, c, ac, ad, ae, af, aR, aS, aT, aU int32
	var g, ag, ah, ai, aj, h, n, ak, al, o, am, an, p, ao, ap, aq int32
	var ar, j, q, aV, aW, aX, r, as, at, s, au, av, t, aw, ax, ay int32
	var az, aA, k int32
	var aY, aZ int64
	_, _ = aL, aX
	u = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = 3
	if I < l2 {
		goto r
	}
	J = I
s:
	d = m.Env.PyTuple_FromArray(m, l1+12, J+-3)
	a = m.M
	if d == 0 {
		k = u
		goto a
	}
	K = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto l
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
t:
	P = 3
	if l2 < P {
		goto z
	}
	Q = P
A:
	aC = m.G1
	R = 0
	aD = Fn524(m, l3, l1+l2<<2, b+64, 0, b+80, Q, v, aC+80408, R)
	a = m.M
	if aD < R {
		goto l
	}
	if 2 < l2 {
		goto b
	}
	S = 3
	T = l2 & S
	if T == S {
		C = l2
		goto B
	}
	z = b + 80 + l2<<2
	A = 0
C:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if aE == 0 {
		goto D
	}
	B = A + 1
	if T^B != 3 {
		z = z + 4
		A = B
		goto C
	}
	C = l2 + B
B:
	if uint32(l2) < 3 {
		goto b
	}
	e = C
	f = b + 80 + C<<2
E:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF == 0 {
		j = e
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aG != 0 {
		goto F
	}
	j = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+122397, b+32)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aA = m.G1
	Fn388(m, aA+80239, 187, aA+2351)
	a = m.M
	k = u
a:
	m.G0 = b + 96
	return k
r:
	J = l2
	goto s
G:
	j = e + 2
	goto c
H:
	j = e + 3
	goto c
D:
	j = l2 + A
	goto c
b:
	Y = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[86])))
	aN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aM, H, aN)
	a = m.M
	if i == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		c = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	c = i
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ae == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto o
	}
	aR = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	g = aR
p:
	if g == 0 {
		ai = c
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		h = g
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		h = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aq {
		k = h
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = h
	goto a
k:
	if l2 < 3 {
		goto J
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto b
z:
	Q = l2
	goto A
F:
	aH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aH == 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aI == 0 {
		goto H
	}
	U = e + 4
	if U != 3 {
		e = U
		f = f + 16
		goto E
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, l+122397, b)
	a = m.M
	goto d
q:
	Fn368(m, ai)
	a = m.M
	aj = m.G1
	Fn388(m, aj+80239, 188, aj+2351)
	a = m.M
	h = 0
	goto g
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto N
	}
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, aa, aP)
	a = m.M
	if aQ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ab = Fn410(m, H)
	a = m.M
	if ab != 0 {
		c = ab
		goto n
	}
O:
	ai = 0
	goto q
o:
	if ad == 0 {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if aS != 0 {
		aT = Fn534(m, c, G)
		a = m.M
		g = aT
		goto p
	}
P:
	aU = Fn535(m, c, G)
	a = m.M
	g = aU
	goto p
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
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bV = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56699
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ae = o + 6181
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
	ag = o + 30144
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, o+122397, b)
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
	Fn388(m, aj+56680, 3220, aj+2351)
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
	bc = Fn524(m, l3, l1+l2<<2, b+56, H, b+72, l2, E, bb+56699, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 56699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, x+122397, b+32)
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
	ae = o + 7131
	goto F
G:
	af = 1
	goto H
I:
	ag = o + 122975
	goto J
a:
	a2 = m.G1
	Fn388(m, a2+56680, h, a2+2351)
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
	bC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[85])))
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[90])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[89])))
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
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bH = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 56805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+122397, b)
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
	Fn388(m, a7+56786, 4391, a7+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 56805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, D+122397, b+32)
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
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	Q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[93])))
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
	Fn388(m, aW+56786, h, aW+2351)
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
	bg = Fn524(m, l3, X, b+64, L, b+56, l2, v, bf+56805, L)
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
	bb = Fn524(m, l3, X, b+64, I, b+56, l2, v, ba+56805, I)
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
	al = Fn410(m, Q)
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
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[85])))
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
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
	aN = Fn399(m, r, aL, aM)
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
	aG = Fn410(m, S)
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
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	bY = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 7012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+122397, b)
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
	Fn388(m, bj+7001, 5776, bj+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 7012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30144
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, F+122397, b+32)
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
	Fn388(m, a6+7001, h, a6+2351)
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
	bt = Fn524(m, l3, ae, b+56, O, b+72, l2, x, bs+7012, O)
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
	bo = Fn524(m, l3, ae, b+56, K, b+72, l2, x, bn+7012, K)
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[97])))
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
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bZ = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 7037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30144
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+122397, b)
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
	Fn388(m, a9+7026, 5791, a9+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 7037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30144
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, I+122397, b+32)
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
	Fn368(m, s)
	a = m.M
	Fn368(m, r)
	a = m.M
	Fn368(m, t)
	a = m.M
	aW = m.G1
	Fn388(m, aW+7026, u, aW+2351)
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
	bl = Fn524(m, l3, aa, b+56, R, b+72, l2, z, bk+7037, R)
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
	bg = Fn524(m, l3, aa, b+56, O, b+72, l2, z, bf+7037, O)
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
	p = Fn590(m, g, h, 0)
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
	e = Fn702(m, ak, f)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[100])))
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
	q = Fn885(m, p, c)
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
	aR = Fn590(m, d, q, aQ)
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
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 62508
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 122975
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, C+122397, b+16)
	a = m.M
a:
	a8 = m.G1
	Fn1370(m, a8+62494, 1150, a8+2711)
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
	Fn1370(m, a5+62494, y, a5+2711)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 25064
	bk = m.G4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, ac+122618, b)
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
	bc = Fn1495(m, l3, l1+l2<<2, b+72, L, b+68, l2, J, bb+62508, L)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 62508
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 122975
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, A+122397, b+48)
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
	bt = Fn1509(m, h, an, b+92, b+88, b+84, ao)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[102])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[103])))
	R = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[104])))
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
	bD = Fn1362(m, t, aG, aF)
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
	aA = Fn1373(m, R)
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
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, bo, b, y, bp, bq, ab, br, bs, bt, ac, bu, Q, bv, z, ad int32
	var ae, bw, bx, by, af, ag, i, bz, ah, bA, ai, bB, bC, c, A, R int32
	var S, aj, ak, al, bD, am, bE, e, an, ao, bF, bG, bH, bI, bJ, bK int32
	var ap, T, bL, aq, bM, bN, f, ar, bO, as, U, bP, at, bQ, bR, g int32
	var bS, bT, V, W, au, av, aw, ax, j, h, ay, az, bU, bV, bW, r int32
	var aA, B, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, bX, H, aR, aS, I, bY, bZ, b0, aT, b1, k, aU, b2, J int32
	var b3, aV, b4, aW, b5, b6, s, b7, b8, t, aX, b9, ca, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, l, n, o, p, q, bb int32
	var bc, C, D, E, F, G, X, Y, Z, bd, K, L, N, O, P, be int32
	var bf, u, v, w, x, bg, bh, bi, bj, bk, bl, d, cb, bm, cc, bn int32
	_, _ = bE, bJ
	aa = 0
	bo = m.G0
	b = bo - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bp {
	case 0:
		goto A
	case 1:
		goto B
	default:
		bn = aa
	}
C:
	m.G0 = b + 48
	return bn
m:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bn = cc
	goto C
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto m
a:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto e
	}
	Fn2880(m, 0)
	a = m.M
	bm = m.G1
	Fn2373(m, bm+94887, d, bm+2228)
	a = m.M
	goto e
c:
	if x == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if v == 0 {
		d = u
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		d = u
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = u
	goto a
n:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		u = L
		v = N
		w = O
		x = P
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		u = L
		v = N
		w = O
		x = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = L
	v = N
	w = O
	x = P
	goto c
h:
	bd = 0
	K = X
	L = Y
	N = bd
	O = bd
	P = Z
	goto n
d:
	if C == 0 {
		u = D
		v = E
		w = F
		x = G
		goto c
	}
	K = C
	L = D
	N = E
	O = F
	P = G
	goto n
b:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		C = l
		D = o
		E = R
		F = p
		G = q
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		C = l
		D = o
		E = R
		F = p
		G = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	C = l
	D = o
	E = R
	F = p
	G = q
	goto d
D:
	if h == 0 {
		l = j
		n = e
		o = A
		p = g
		q = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		l = j
		n = e
		o = A
		p = g
		q = f
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		l = j
		n = e
		o = A
		p = g
		q = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = j
	n = e
	o = A
	p = g
	q = f
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = I
	bY = m.G5
	if I != bY {
		goto E
	}
	bZ = m.G63
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aT = 0
	b1 = m.G5
	Fn2408(m, b0, aT, aT, b1)
	a = m.M
	d = 277
	goto a
j:
	bz = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[107])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ai == 0 {
		goto F
	}
	bB = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	c = bB
G:
	A = 273
	R = 0
	if c != 0 {
		goto H
	}
	S = 0
	l = S
	n = i
	o = A
	p = S
	q = S
	goto b
B:
	if l2 != 0 {
		goto I
	}
	d = 273
	goto a
A:
	bq = m.G5
	if l2 == bq {
		goto J
	}
	ab = 272
	if l2 == 0 {
		d = ab
		goto a
	}
	br = m.G1
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+77816)
	a = m.M
	d = ab
	goto a
J:
	ac = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	Q = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106])))
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bu, Q, bv)
	a = m.M
	if z == 0 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		i = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
	i = z
	goto j
K:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ae, bx)
	a = m.M
	if by != 0 {
		goto L
	}
	d = 273
	goto a
o:
	af = Fn2376(m, Q)
	a = m.M
	if af != 0 {
		i = af
		goto j
	}
	d = 273
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ag {
		I = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag + 1
	I = l2
	goto i
F:
	bC = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	c = bC
	goto G
H:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	al = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[108])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[109])))
	bE = m.Env.PyObject_GetOptionalAttr(m, bD, am, b+16)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto M
	}
	an = 0
	ao = 274
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		X = c
		Y = ao
		Z = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	bG = m.G1
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+88525, b)
	a = m.M
	X = c
	Y = ao
	Z = an
	goto h
M:
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[110])))
	T = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aq == 0 {
		goto N
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, T, ap)
	a = m.M
	f = bM
O:
	if f != 0 {
		goto P
	}
	ar = 0
	l = c
	n = e
	o = 274
	p = ar
	q = ar
	goto b
N:
	bN = m.Env.PyObject_GetAttr(m, T, ap)
	a = m.M
	f = bN
	goto O
P:
	bO = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[111])))
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if at == 0 {
		goto Q
	}
	bQ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, U, as)
	a = m.M
	g = bQ
R:
	if g != 0 {
		goto S
	}
	l = c
	n = e
	o = 274
	p = 0
	q = f
	goto b
Q:
	bR = m.Env.PyObject_GetAttr(m, U, as)
	a = m.M
	g = bR
	goto R
S:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G43
	if bS == bT {
		goto T
	}
	j = c
	h = 0
	ay = b + 16 | 4
	az = -2147483645
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	bU = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	bW = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[112])))
	if r == 0 {
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
V:
	B = m.Env.PyObject_Vectorcall(m, j, ay, az, r)
	a = m.M
	if h == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aN = 273
	if B == 0 {
		d = aN
		goto a
	}
	aO = Fn2879(m, l0, B, b+44)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if aO == 1 {
		goto W
	}
	if aO != 0 {
		d = aN
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	I = bX
	goto i
T:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
X:
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	j = V
	h = W
	ay = b + 16
	az = 4
	goto U
W:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
E:
	k = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		J = k
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	J = b2
Z:
	b3 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[111])))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aW == 0 {
		goto aa
	}
	b5 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, J, aV)
	a = m.M
	s = b5
ab:
	if s != 0 {
		goto ac
	}
	X = k
	Y = 279
	Z = 0
	goto h
aa:
	b6 = m.Env.PyObject_GetAttr(m, J, aV)
	a = m.M
	s = b6
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	b8 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[113])))
	if t == 0 {
		a6 = k
		a7 = s
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
ae:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[114])))
	aY = m.Env.PyObject_VectorcallMethod(m, ca, b+16, int32(-2147483646), t)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if aY != 0 {
		goto af
	}
	a5 = 0
	a6 = a5
	a7 = a5
ad:
	a8 = 0
	C = a6
	D = 279
	E = a7
	F = a8
	G = a8
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	goto e
}
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, be, b, E, F, G, Z, H, aa, I, ab, J, ac, K, ad, bf int32
	var ae, bg, af, bh, ag, bi, ah, h, ai, bj, aj, bk, ak, i, bl, L int32
	var bm, N, bn, p, al, am, q, an, O, P, Q, ao, R, ap, S, aq int32
	var bo, ar, bp, as, T, bq, at, br, au, j, bs, av, aw, bt, bu, bv int32
	var d, e, ax, r, U, V, W, ay, bw, az, aA, g, bx, by, aB, aC int32
	var aD, aE, c, aF, aG, aH, aI, aJ, bz, k, bA, bB, bC, bD, bE, s int32
	var aK, aL, l, aM, aN, aO, aP, aQ, aR, f, t, aS, aT, u, aU, aV int32
	var v, aW, aX, w, aY, aZ, x, a0, a1, X, y, bF, bG, bH, z, a2 int32
	var a3, A, a4, a5, B, a6, a7, C, a8, a9, D, ba, bb, bc, n int32
	var bd, bI, bJ, bK, Y int64
	_, _, _, _ = bs, bv, bx, bH
	o = 0
	be = m.G0
	b = be - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	E = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == o {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 90138
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30144
	bs = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	av = j + 6181
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 3 {
		goto D
	}
	aw = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, j+122397, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bc = m.G1
	Fn5024(m, bc+90104, 202, bc+2153)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 90138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30144
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+122397, b+32)
	a = m.M
	goto e
a:
	ax = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[118])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[119])))
	if ay < 1 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bw != 28 {
		goto v
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[119]))) = aA
	g = *(*int32)(unsafe.Add(a, uint32(az+924980+aA<<2)+1972))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bx = m.Env.PyObject_Init(m, g, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
K:
	bz = m.G2
	k = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	s = Fn5250(m, bA, bz+3167, bB, c, bC, bD, bE)
	a = m.M
	if s == 0 {
		l = c
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		f = s
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = s
		goto w
	}
	f = s
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		n = f
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		n = f
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = f
	goto c
p:
	switch l2 + -3 {
	case 0:
		O = o
		P = 0
		goto x
	case 1:
		am = o
		goto y
	case 2:
		goto L
	default:
		goto A
	}
q:
	bf = m.G1
	ae = 0
	bg = Fn5240(m, l3, l1+l2<<2, b+64, b+96, l2, F, bf+90138, ae)
	a = m.M
	if bg < ae {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		h = af
		goto M
	}
	bh = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ag {
		goto N
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = ag + 1
N:
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	h = ah
M:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		i = ai
		goto O
	}
	bj = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aj {
		goto P
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aj + 1
P:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	i = ak
O:
	if 2 < uint32(l2) {
		d = i
		e = h
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bl != 0 {
		goto Q
	}
	X = l2
	goto j
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto s
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto t
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto u
Q:
	L = l2 + 1
	if L == 3 {
		d = i
		e = h
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bm == 0 {
		X = L
		goto j
	}
	N = l2 + 2
	if N == 3 {
		d = i
		e = h
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bn == 0 {
		X = N
		goto j
	}
	d = i
	e = h
	goto a
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if P != 0 {
		T = P
		goto Z
	}
	bo = m.G30
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto aa
	}
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
aa:
	as = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	T = as
Z:
	if O != 0 {
		d = O
		e = T
		goto a
	}
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < at {
		goto ab
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	d = au
	e = T
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	O = am
	P = q
	goto x
L:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	am = p
	goto y
B:
	av = j + 7131
	goto C
D:
	aw = 3
	goto E
w:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	f = aR
	goto d
k:
	aM = m.G1
	Fn5024(m, aM+90104, 202, aM+2153)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		f = 0
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	aP = 0
	if aO != 0 {
		f = aP
		goto d
	}
	aQ = l
	aR = aP
	goto w
v:
	by = *(*int32)(unsafe.Add(a, uint32(r)+152))
	aB = m.T0[by].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if aB != 0 {
		c = aB
		goto F
	}
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		l = aC
		goto k
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	l = aE
	goto k
}
func Fn8302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a3, b, a4, C, D, O, a5, a6, i, u, a7, a8, a9, v, P int32
	var h, Q, ba, E, bb, p, R, w, bc, bd, be, S, T, U, bf, bg int32
	var bh, V, W, f, bi, X, bj, Y, bk, bl, d, Z, aa, bm, ab, bn int32
	var ac, bo, bp, j, bq, br, F, G, ad, ae, af, ag, q, k, ah, ai int32
	var x, aj, ak, al, am, an, ao, ap, aq, ar, bs, H, bt, r, as, at int32
	var bu, bv, bw, au, av, aw, ax, g, bx, ay, by, az, bz, bA, e, aA int32
	var aB, bB, aC, bC, aD, bD, bE, l, bF, bG, I, J, aE, aF, aG, aH int32
	var n, s, aI, aJ, y, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, z, A, aY, aZ, K, L, c, a0, o, B, a1, a2, t int32
	var bH int64
	_, _ = a9, be
	N = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a4 = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	if l3 == N {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 2967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+122397, b)
	a = m.M
b:
	W = m.G1
	Fn8197(m, W+2938, 110, W+2042)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = o
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		t = o
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = o
	goto c
a:
	a0 = m.G1
	Fn8197(m, a0+2938, c, a0+2042)
	a = m.M
	o = 0
	goto d
e:
	bi = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[128])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Y == 0 {
		goto A
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	d = bk
B:
	if d != 0 {
		goto C
	}
	z = 111
	A = f
D:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		c = z
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		c = z
		goto a
	}
	K = z
	L = A
l:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = K
	goto a
E:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto m
	}
	bf = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, U, bg)
	a = m.M
	if bh != 0 {
		goto F
	}
	c = 111
	goto a
G:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	Q = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[127])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, E, bb)
	a = m.M
	if p == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	f = p
	goto e
j:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	h = v
	goto f
k:
	a5 = m.G1
	a6 = Fn8286(m, l3, l1+l2<<2, b+56, b+52, l2, C, a5+2967)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		h = i
		goto f
	}
	if i != 0 {
		h = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 2967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+122397, b+32)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto k
m:
	V = Fn8199(m, E)
	a = m.M
	if V != 0 {
		f = V
		goto e
	}
	c = 111
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
A:
	bl = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	d = bl
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bm = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[129])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ac == 0 {
		goto J
	}
	bo = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, h, ab)
	a = m.M
	j = bo
K:
	if j == 0 {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G43
	if bq == br {
		goto M
	}
	q = d
	k = 0
	ah = b + 60
	ai = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	x = Fn8195(m, q, ah, ai)
	a = m.M
	if k == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if x != 0 {
		goto O
	}
	c = 111
	goto a
J:
	bp = m.Env.PyObject_GetAttr(m, h, ab)
	a = m.M
	j = bp
	goto K
h:
	bx = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[128])))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if az == 0 {
		goto P
	}
	bz = m.T0[az].(func(*base.Module, int32, int32) int32)(m, g, ay)
	a = m.M
	e = bz
Q:
	if e != 0 {
		goto R
	}
	z = 112
	A = g
	goto D
L:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= 1073741823 {
		goto S
	}
	c = 111
	goto a
M:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
U:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	q = F
	k = G
	ah = b + 56
	ai = 2
	goto N
O:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	ar = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[126])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[130])))
	bt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bs, H, bt)
	a = m.M
	if r == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		g = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	g = r
	goto h
V:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto s
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, at, bv)
	a = m.M
	if bw != 0 {
		goto W
	}
	c = 112
	goto a
s:
	au = Fn8199(m, H)
	a = m.M
	if au != 0 {
		g = au
		goto h
	}
	c = 112
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	ax = 111
	if aw != 0 {
		c = ax
		goto a
	}
	K = ax
	L = d
	goto l
P:
	bA = m.Env.PyObject_GetAttr(m, g, ay)
	a = m.M
	e = bA
	goto Q
R:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aD == 0 {
		goto X
	}
	bD = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	l = bD
Y:
	if l == 0 {
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF == bG {
		goto aa
	}
	n = 0
	s = e
	aI = b + 60
	aJ = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	y = Fn8195(m, s, aI, aJ)
	a = m.M
	if n == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if y != 0 {
		goto ac
	}
	c = 112
	goto a
X:
	bE = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	l = bE
	goto Y
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV <= 1073741823 {
		goto ad
	}
	c = 112
	goto a
aa:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aE + 1
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	n = J
	s = I
	aI = b + 56
	aJ = 2
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		o = aS
		goto d
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	o = aU
	goto d
ad:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	aX = 112
	if aW == 0 {
		K = aX
		L = e
		goto l
	}
	c = aX
	goto a
}
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	bN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 50459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30144
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, A+122397, b+32)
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
	Fn8628(m, a0+50455, 229, a0+726)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E + 50459
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E + 30144
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+122397, b+64)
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
	i = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 30210
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, aj+29915, b+16)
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
	Fn8628(m, aN+50455, h, aN+726)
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
	a9 = Fn8746(m, l3, V, b+88, N, b+104, l2, z, a8+50459, N)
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
	a4 = Fn8746(m, l3, V, b+88, J, b+104, l2, z, a3+50459, J)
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
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[135])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 60234
	bB = m.G4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, aB+122618, b)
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
	T = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[136])))
	bF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if bG&4 == 0 {
		goto aa
	}
	bH = Fn8791(m, c, T)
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
func Fn9280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 92454
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+122397, b)
	a = m.M
c:
	bb = m.G1
	Fn8947(m, bb+92434, 183, bb+918)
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
	Fn8947(m, a3+92434, f, a3+918)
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
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[138])))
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
	i = Fn8957(m, t, aF, aG, aH)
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[139])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[140])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[141])))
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
	bf = Fn9245(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, be+92454, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92454
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+122397, b+32)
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
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[142])))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[143])))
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
	bu = m.G74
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
	by = m.G75
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if o == bz {
		goto b
	}
	goto f
x:
	bx = m.G75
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
	au = Fn8967(m, N)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	bI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 6922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30144
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+122397, b)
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
	Fn8947(m, aY+6784, 236, aY+918)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 6922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30144
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, z+122397, b+32)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[146])))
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
	Fn8947(m, aP+6784, g, aP+918)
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
	a7 = Fn9245(m, l3, R, b+56, H, b+72, l2, r, a6+6922, H)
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
	a2 = Fn9245(m, l3, R, b+56, E, b+72, l2, r, a1+6922, E)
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
	t = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[146])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[147])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[148])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[149])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[150])))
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[148])))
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
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30144
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, h+122397, b)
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
	Fn9575(m, a5+9374, 87, a5+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+122397, b+32)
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
	Fn9575(m, aC+9374, 88, aC+1036)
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
	bb = Fn9693(m, ak, b+64, G, b+124, ba+9422)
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
	be = Fn9695(m, l3, b+64, b+96, l2, g, bd+9422, 1)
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
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bI = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111673
	bm = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ab = o + 6181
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
	ad = o + 30144
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, o+122397, b)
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
	Fn9575(m, ag+111108, 132, ag+1036)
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
	Fn9575(m, a6+111108, l, a6+1036)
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
	Z = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[157])))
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
	be = Fn9685(m, l3, l1+l2<<2, b+64, H, b+56, l2, E, bd+111673, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+122397, b+32)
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
	ab = o + 7131
	goto F
G:
	ac = 1
	goto H
I:
	ad = o + 122975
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[158])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[159])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[160])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[161])))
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
	cb = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[162])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 122975
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, A+122397, b)
	a = m.M
b:
	a2 = m.G1
	Fn9575(m, a2+105354, 308, a2+1036)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[163])))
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
	Fn9575(m, aZ+105354, 309, aZ+1036)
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
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[164])))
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
	a6 = Fn9685(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, a5+106022, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122975
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+122397, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[165])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[158])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[166])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[158])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[158])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(t+473264+X<<2)))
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
	m.Env.PyErr_SetString(m, ca, b8+62629)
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
func Fn10217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bH = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 6166
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 122975
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+122397, b+16)
	a = m.M
b:
	aX = m.G1
	Fn10022(m, aX+6147, 144, aX+1667)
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
	Fn10022(m, aB+6147, aA, aB+1667)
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
	O = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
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
	a1 = Fn10194(m, l3, l1+l2<<2, b+72, b+68, l2, C, a0+6166)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 6166
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 122975
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+122397, b+48)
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
	Fn10022(m, aS+6147, aP, aS+1667)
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
	Fn10022(m, aO+6147, aN, aO+1667)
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[173])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[172])))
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
	Fn9988(m, x)
	a = m.M
	Fn9988(m, w)
	a = m.M
	bu = m.G22
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = Fn10219(m, p, bv)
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
	Fn10215(m, p, l, k, n)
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
	Fn10215(m, p, l, k, n)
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
	Fn10218(m)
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
	bt = m.Env.PyErr_Format(m, bs, bq+33861, b)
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[174])))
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
	bU = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 53738
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 122975
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, z+122397, c)
	a = m.M
d:
	aM = m.G1
	Fn10459(m, aM+53717, 114, aM+1733)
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
	Fn10459(m, aI+53717, p, aI+1733)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[176])))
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
	aQ = Fn10565(m, l3, l1+l2<<2, c+56, c+52, l2, A, aP+53738)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 53738
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+122397, c+32)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[177])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[178])))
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
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[176])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bT = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 4007
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30144
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, A+122397, b)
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
	Fn11698(m, bg+3993, 791, bg+1643)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 4007
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+122397, b+32)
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
	bF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[181])))
	Y = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[182])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[183])))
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
	Fn11698(m, a5+3993, w, a5+1643)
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
	bp = Fn11866(m, l3, ac, b+64, P, b+56, l2, z, bo+4007, P)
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
	bk = Fn11866(m, l3, ac, b+64, L, b+56, l2, z, bj+4007, L)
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
	bP = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 34180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 122975
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+122397, b)
	a = m.M
b:
	a0 = m.G1
	Fn12095(m, a0+34155, 133, a0+798)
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
	O = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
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
	Fn12095(m, aO+34155, g, aO+798)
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
	a4 = Fn12189(m, l3, l1+l2<<2, b+56, b+52, l2, D, a3+34180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 34180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+122397, b+32)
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
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[185])))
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
	S = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[185])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[188])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[185])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[185])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[185])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[189])))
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
func Fn12307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[191])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 102489
	bh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ag = h + 6181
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
	ai = h + 30144
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+122397, b)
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
	Fn12236(m, an+101008, 272, an+825)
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
	Fn12236(m, aS+101008, f, aS+825)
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
	t = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[192])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[193])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[194])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[195])))
	if bt == 0 {
		goto s
	}
	bu = m.G5
	if g != bu {
		goto s
	}
	bv = m.G23
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn12284(m, bw)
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
	m.Env.PyErr_SetString(m, bg, be+54429)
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
	a1 = Fn12277(m, l3, l1+l2<<2, b+64, b+80, l2, z, a0+102489)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, l+122397, b+32)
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
	ag = h + 7131
	goto A
B:
	ah = 1
	goto C
D:
	ai = h + 122975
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
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[196])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[197])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[198])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111673
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ae = o + 6181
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
	ag = o + 30144
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+122397, b)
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
	Fn12445(m, aj+111314, 595, aj+854)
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
	Fn12445(m, a4+111314, l, a4+854)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[201])))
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
	bc = Fn12564(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bb+111673, J)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+122397, b+32)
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
	ae = o + 7131
	goto E
F:
	af = 1
	goto G
H:
	ag = o + 122975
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[202])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[203])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[204])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[201])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[205])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111673
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ae = o + 6181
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
	ag = o + 30144
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+122397, b)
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
	Fn12445(m, aj+111262, 807, aj+854)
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
	Fn12445(m, a4+111262, l, a4+854)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[201])))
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
	bc = Fn12564(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bb+111673, J)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+122397, b+32)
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
	ae = o + 7131
	goto E
F:
	af = 1
	goto G
H:
	ag = o + 122975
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[202])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[203])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[204])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[201])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[205])))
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
func Fn12788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[207])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 82213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+122397, b)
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
	Fn12714(m, ak+82206, 251, ak+2921)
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
	Fn12714(m, aX+82206, l, aX+2921)
	a = m.M
	q = 0
	goto o
j:
	bs = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[211])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[209])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[210])))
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
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[208])))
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
	a6 = Fn12760(m, l3, l1+l2<<2, b+80, b+64, l2, E, a5+82213)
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
	s = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[208])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 82213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+122397, b+32)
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
	am = Fn12720(m, L)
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
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[209])))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[210])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[212])))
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
	au = Fn12720(m, N)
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
	n = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[213])))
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
func Fn12794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[216])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, t+122397, b)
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
	Fn12714(m, az+82277, 313, az+2921)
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
	Fn12714(m, aX+82277, 333, aX+2921)
	a = m.M
	k = 0
	goto t
m:
	bD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[217])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[218])))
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
	aB = Fn12720(m, T)
	a = m.M
	if aB == 0 {
		goto a
	}
	d = aB
	goto m
p:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[209])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[210])))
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
	q = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[208])))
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
	bb = Fn12760(m, l3, l1+l2<<2, b+96, b+64, l2, H, ba+82284)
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
	n = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[208])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+122397, b+32)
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
func Fn12795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, t+122397, b)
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
	Fn12714(m, az+82464, 336, az+2921)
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
	Fn12714(m, aX+82464, 357, aX+2921)
	a = m.M
	k = 0
	goto t
m:
	bD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[223])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[224])))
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
	aB = Fn12720(m, T)
	a = m.M
	if aB == 0 {
		goto a
	}
	d = aB
	goto m
p:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[209])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[210])))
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
	r = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[222])))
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
	bb = Fn12760(m, l3, l1+l2<<2, b+96, b+64, l2, H, ba+82471)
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
	n = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+122397, b+32)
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
	bh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	bL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 85747
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	aB = e + 6181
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
	aD = e + 30144
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, e+122397, b)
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
	Fn12914(m, aK+85740, 83, aK+2184)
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
	Fn12914(m, a6+85740, 102, a6+2184)
	a = m.M
	k = 0
	goto s
l:
	aN = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[231])))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[233])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[231])))
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[232])))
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
	bj = Fn12956(m, l3, l1+l2<<2, b+80, P, b+64, l2, J, bi+85747, P)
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
	n = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[228])))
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
	o = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[229])))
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
	p = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 85747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, q+122397, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[228])))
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
	w = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[229])))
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
	x = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[230])))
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
	aB = e + 7131
	goto E
F:
	aC = 1
	goto G
H:
	aD = e + 122975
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
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[234])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[235])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[236])))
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
	Fn13446(m, bD+10810, X, bD+2762)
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
	Fn13446(m, bK+10810, 83, bK+2762)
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
	Fn13446(m, bu+10810, 83, bu+2762)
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
	ca = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[234])))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[237])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[238])))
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
	Fn13446(m, bp+10810, 84, bp+2762)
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
	b3 = m.Env.PyErr_Format(m, b2, b0+122481, b)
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
	aQ = 30144
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + aQ
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, aP+59132, b+16)
	a = m.M
	goto c
ae:
	aQ = 122975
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
	be = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[238])))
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
	bA = 30144
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz + bA
	ck = m.G25
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, bz+59132, b+32)
	a = m.M
	p = 0
	q = by
	r = ao
	s = j
	goto b
ah:
	bA = 122975
	goto ai
}
