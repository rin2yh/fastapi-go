//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p113"
	"unsafe"
)

func Fn240(m *base.Module) int32 {
	a := m.M
	var az, b, j, aA, aB, aC, B, C, aD, D, f, aE, aF, aG, aH, E int32
	var k, aI, aJ, aK, aL, F, G, aM, H, s, aN, aO, I, l, aP, aQ int32
	var aR, aS, J, n, aT, aU, aV, aW, K, g, aX, aY, aZ, a0, a1, L int32
	var N, a2, O, e, a3, a4, a5, a6, a7, a8, P, h, a9, ba, bb, bc int32
	var bd, Q, R, be, S, T, bf, U, o, bg, bh, bi, V, d, bj, bk int32
	var bl, bm, bn, bo, bp, W, c, bq, br, bs, bt, bu, bv, bw, bx, X int32
	var t, by, Y, u, bz, bA, Z, v, bB, bC, aa, w, bD, bE, ab, x int32
	var bF, bG, ac, y, bH, bI, ad, ae, bJ, af, p, bK, bL, ag, i, bM int32
	var bN, bO, bP, bQ, ah, bR, bS, ai, aj, bT, ak, z, bU, bV, al, bW int32
	var bX, am, q, an, bY, bZ, ao, A, ap, r, aq, b0, ar, as, b1, at int32
	var au, b2, av, b3, aw, b4, ax, ay int32
	var b5, b6, b7, b8, b9, ca int64
	az = m.G0
	b = az - 32
	m.G0 = b
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	b5 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b5
	B = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	E = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	F = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12]))) = H
	if H == 0 {
		goto a
	}
	s = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	J = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = J
	if J == 0 {
		goto a
	}
	n = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	K = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	L = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	P = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = P
	if P == 0 {
		goto a
	}
	h = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	W = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = W
	if W == 0 {
		goto a
	}
	c = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	X = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	b7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55]))) = ab
	if ab == 0 {
		goto a
	}
	x = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58]))) = ac
	if ac == 0 {
		goto a
	}
	y = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62]))) = af
	if af == 0 {
		goto a
	}
	p = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	b8 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	ag = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))) = ag
	if ag == 0 {
		goto a
	}
	i = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	ah = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))) = ah
	if ah == 0 {
		goto a
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[70]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[71]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	al = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74]))) = al
	if al == 0 {
		goto a
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bW
	bX = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	an = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[76]))) = an
	if an == 0 {
		goto a
	}
	bY = m.G14
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = m.G1
	ao = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[77]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	ap = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	aq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	ar = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[81]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[83]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[85]))) = av
	if av == 0 {
		goto a
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	aw = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86]))) = ax
	if ax != 0 {
		ay = 0
		goto b
	}
a:
	ay = -1
b:
	m.G0 = b + 32
	return ay
}
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, af, be, u, ag, J, ah, K, ai, L, bf, bg, N, aj, O int32
	var ak, v, bh, bi, bj, P, bk, bl, al, Q, R, am, bm, an, ao, S int32
	var k, l, bn, bo, bp, bq, ap, aq, ar, f, br, T, i, bs, as, U int32
	var at, V, au, bt, w, c, d, W, bu, av, x, X, bv, bw, bx, aw int32
	var ax, by, bz, g, bA, ay, y, az, aA, aB, aC, aD, aE, n, bB, j int32
	var h, bC, aF, bD, bE, bF, bG, bH, Y, aG, Z, aH, bI, aI, aa, aJ int32
	var bJ, bK, ab, bL, z, aK, A, aL, aM, aN, B, aO, aP, aQ, aR, aS int32
	var aT, ac, bM, aU, C, ad, bN, aV, D, aW, aX, aY, aZ, o, p, a0 int32
	var a1, bO, bP, a2, a3, bQ, bR, ae, bS, q, r, bT, e, E, a4, a5 int32
	var F, a6, a7, s, G, bU, bV, bW, H, a8, a9, I, ba, bb, bc, t int32
	var bX int64
	_, _ = bj, bW
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bX = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto t
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto u
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+106803, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bc = m.G1
	Fn277(m, bc+70595, 73, bc+2009)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 70599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, G+106803, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto a
E:
	s = k + 3
	goto a
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)+92))
	T = br
F:
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	if i == 0 {
		goto G
	}
	bs = m.G5
	if i != bs {
		goto H
	}
G:
	as = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if as != 0 {
		T = as
		goto F
	}
	U = 0
	w = U
	c = U
	d = U
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	av = b + 64 | 4
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[90])))
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	if X != bv {
		goto J
	}
	aw = 24
K:
	ax = *(*int32)(unsafe.Add(a, uint32(x+aw)))
	if ax == 0 {
		goto v
	}
	by = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, av, -2147483645, 0)
	a = m.M
	g = by
L:
	bA = m.G1
	if g == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = w
	if y == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		e = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = g
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = e
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		t = e
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		t = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = e
	goto e
w:
	al = (2 - l2) & 3
	if al == 0 {
		S = l2
		goto N
	}
	Q = l2
	R = b + 56 + l2<<2
	am = al
O:
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if bm == 0 {
		s = Q
		goto a
	}
	an = Q + 1
	ao = am + -1
	if ao != 0 {
		Q = an
		R = R + 4
		am = ao
		goto O
	}
	S = an
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = S
	l = b + 56 + S<<2
P:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if bn == 0 {
		s = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bo != 0 {
		goto Q
	}
	s = k + 1
	goto a
A:
	P = 0
	bk = m.G1
	bl = Fn411(m, l3, ag, b+64, P, b+56, l2, u, bk+70599, P)
	a = m.M
	if bl < P {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	bf = m.G1
	bg = Fn411(m, l3, ag, b+64, L, b+56, l2, u, bf+70599, L)
	a = m.M
	if bg < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto u
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bp == 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bq == 0 {
		goto E
	}
	ap = k + 4
	if ap != 2 {
		k = ap
		l = l + 16
		goto P
	}
	goto f
H:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
V:
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
W:
	bt = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	w = i
	c = V
	d = bt
	goto I
v:
	bz = m.Env.PyObject_VectorcallDict(m, x, av, int32(-2147483645), int32(0))
	a = m.M
	g = bz
	goto L
J:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if bw&8 == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aw = bx
	goto K
M:
	n = *(*int32)(unsafe.Add(a, uint32(f)+88))
	bB = m.G37
	if n == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	if j != h {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	A = n
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = w
	if B == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	aU = b + 64 | 4
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[90])))
	ad = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[91])))
	if ad != bN {
		goto Z
	}
	a2 = 24
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(C+a2)))
	if a3 == 0 {
		goto x
	}
	bQ = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, aU, -2147483645, 0)
	a = m.M
	ae = bQ
ab:
	bS = m.G1
	if ae != 0 {
		e = ae
		goto b
	}
	q = bS + 2009
	r = 84
h:
	bT = m.G1
	Fn277(m, bT+70595, r, q)
	a = m.M
	e = 0
	goto b
x:
	bR = m.Env.PyObject_VectorcallDict(m, C, aU, int32(-2147483645), int32(0))
	a = m.M
	ae = bR
	goto ab
Z:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if bO&8 == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	a2 = bP
	goto aa
g:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	if D == 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if g != 0 {
		goto ac
	}
	o = 81
ad:
	if g != 0 {
		goto ae
	}
	p = bA + 2009
af:
	if d == 0 {
		q = p
		r = o
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		q = p
		r = o
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		q = p
		r = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = p
	r = o
	goto h
X:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	if aF&67108864 == 0 {
		goto ag
	}
	bD = Fn412(m, j, h)
	a = m.M
	ab = bD
y:
	if ab == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+88))
	z = bL
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aK
	if z == aK {
		goto n
	}
	A = z
	goto Y
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if -1 < bF {
		goto i
	}
	if -1 < aF {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bG&1073741824 == 0 {
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if bH&64 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Y == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aG < 1 {
		goto g
	}
	Z = Y + 16
	aH = aG
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bI == h {
		z = n
		goto z
	}
	aI = aH + -1
	if aI == 0 {
		goto g
	}
	Z = Z + 4
	aH = aI
	goto ai
i:
	bK = m.Env.PyErr_GivenExceptionMatches(m, j, h)
	a = m.M
	ab = bK
	goto y
ah:
	aa = j
aj:
	if aa == 0 {
		goto ak
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aJ != h {
		aa = aJ
		goto aj
	}
	z = n
	goto z
ak:
	bJ = m.G23
	ab = base.B2i32(h == bJ)
	goto y
ac:
	o = 0
	goto ad
ae:
	p = 0
	goto af
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, G, bm, H, I, aa, J, ab, K, ac, L, ad, bn, bo, ae int32
	var bp, af, bq, ag, N, ah, br, ai, bs, aj, O, ak, bt, al, bu, am int32
	var P, bv, t, bw, bx, by, u, an, ao, j, v, ap, aq, w, ar, as int32
	var at, x, au, Q, R, S, T, av, bz, aw, bA, ax, U, bB, ay, bC int32
	var az, V, bD, aA, bE, aB, k, d, l, aC, bF, bG, W, bH, p, aD int32
	var n, bI, aE, aF, aG, bJ, bK, bL, y, aH, aI, z, aJ, aK, A, aL int32
	var aM, aN, aO, bM, bN, bO, aP, e, aQ, aR, aS, aT, X, bP, bQ, bR int32
	var bS, q, aU, aV, B, Y, c, aW, aX, aY, aZ, bT, Z, bU, r, a0 int32
	var a1, bV, bW, bX, a2, f, bY, a3, a4, a5, a6, a7, a8, a9, ba, g int32
	var h, i, bb, o, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj int32
	var s int32
	var bk, bZ, b0 int64
	_, _, _ = by, bI, bL
	bl = m.G0
	b = bl - 112
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	G = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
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
		goto s
	case 4:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12596
	bI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	aE = n + 7696
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 1 {
		goto F
	}
	aF = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if l2 < 1 {
		goto H
	}
	aG = n + 29060
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+106803, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aN = m.G1
	Fn1541(m, aN+12582, 139, aN+1088)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		s = o
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		s = o
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		s = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = o
	goto c
a:
	Fn1526(m, g)
	a = m.M
	Fn1526(m, h)
	a = m.M
	bb = m.G1
	Fn1541(m, bb+12582, i, bb+1088)
	a = m.M
	o = 0
	goto i
t:
	ba = 0
	g = ba
	h = ba
	i = 162
	goto a
m:
	aQ = 0
	aR = Fn1589(m, d, e)
	a = m.M
	if aQ <= aR {
		goto J
	}
	g = e
	h = aQ
	i = 162
	goto a
K:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto L
	}
	bM = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aO, bN)
	a = m.M
	if bO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aP = Fn1543(m, W)
	a = m.M
	if aP == 0 {
		goto t
	}
	e = aP
	goto m
d:
	aC = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[96])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[97])))
	bH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, W, bH)
	a = m.M
	if p == 0 {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		e = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
	e = p
	goto m
o:
	j = 0
	switch l2 + -1 {
	case 0:
		Q = j
		R = j
		S = j
		goto u
	case 1:
		as = j
		at = j
		goto v
	case 2:
		aq = j
		goto w
	case 3:
		goto M
	default:
		goto C
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
p:
	bn = m.G1
	bo = Fn1588(m, l3, l1+l2<<2, b+64, b+96, l2, H, bn+12596)
	a = m.M
	if bo < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		N = ae
		goto N
	}
	bp = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < af {
		goto O
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	N = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		O = ah
		goto P
	}
	br = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ai {
		goto Q
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	O = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		P = ak
		goto R
	}
	bt = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < al {
		goto S
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	P = am
R:
	if l2 != 0 {
		k = N
		d = O
		l = P
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv != 0 {
		k = N
		d = O
		l = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 12596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107423
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, t+106803, b+32)
	a = m.M
	goto e
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	if Q != 0 {
		U = Q
		goto Y
	}
	bz = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aw {
		goto Z
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aw + 1
Z:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	U = ax
Y:
	if R != 0 {
		V = R
		goto aa
	}
	bB = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ay {
		goto ab
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ay + 1
ab:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	V = az
aa:
	if S != 0 {
		k = U
		d = V
		l = S
		goto d
	}
	bD = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aA {
		goto ac
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA + 1
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	k = U
	d = V
	l = aB
	goto d
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	Q = x
	R = at
	S = as
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	as = aq
	at = w
	goto v
M:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aq = v
	goto w
D:
	aE = n + 8377
	goto E
F:
	aF = 1
	goto G
H:
	aG = n + 107423
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aR == 0 {
		goto ag
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	bR = m.G34
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	q = Fn1568(m, bS, b+68, -2147483647)
	a = m.M
	if q == X {
		goto n
	}
	Fn1590(m, q)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	g = X
	h = 0
	i = 163
	goto a
ag:
	B = 164
	Y = 0
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c == 0 {
		g = 0
		h = Y
		i = B
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aZ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[96])))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[98])))
	bU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Z, bU)
	a = m.M
	if r == 0 {
		goto ak
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		f = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	f = r
y:
	bY = m.Env.PyObject_SetItem(m, f, bF, c)
	a = m.M
	if 0 <= bY {
		goto al
	}
	g = c
	h = f
	i = B
	goto a
ak:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto am
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, a1, bW)
	a = m.M
	if bX == 0 {
		g = c
		h = Y
		i = B
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a2 = Fn1543(m, Z)
	a = m.M
	if a2 == 0 {
		g = c
		h = Y
		i = B
		goto a
	}
	f = a2
	goto y
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		o = a7
		goto i
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	o = a9
	goto i
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, W, a6, w, X, D, Y, E, Z, a7, a8, F, aa, G, ab int32
	var x, a9, ba, bb, bc, bd, ac, H, I, ad, be, ae, af, J, o, p int32
	var bf, bg, bh, bi, ag, bj, ah, r, f, bk, ai, bl, bm, c, aj, ak int32
	var bn, bo, bp, bq, al, am, an, i, ao, br, K, ap, bs, bt, d, aq int32
	var bu, L, bv, s, ar, as, bw, bx, by, at, g, bz, bA, N, O, au int32
	var av, aw, ax, t, ay, q, az, h, aA, aB, aC, aD, aE, bB, bC, aF int32
	var e, aG, aH, bD, aI, bE, bF, aJ, bG, bH, aK, aL, aM, aN, aO, P int32
	var Q, R, S, T, U, V, aP, j, k, l, n, aQ, aR, aS, aT, aU int32
	var aV, y, aW, aX, z, aY, aZ, u, A, bI, bJ, bK, B, a0, a1, C int32
	var a2, a3, a4, v int32
	var bL int64
	_, _ = bb, bK
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	X = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 73283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29060
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+106803, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a4 = m.G1
	Fn1541(m, a4+73230, 318, a4+1088)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 73283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29060
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106803, b+32)
	a = m.M
	goto c
E:
	u = o + 2
	goto a
F:
	u = o + 3
	goto a
f:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto G
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	c = bl
H:
	aj = 329
	if c != 0 {
		goto I
	}
	ak = 0
	P = ak
	Q = ak
	R = aj
q:
	S = 0
	T = P
	U = Q
	V = R
r:
	aP = m.G1
	Fn1541(m, aP+73230, V, aP+1088)
	a = m.M
	j = S
	k = T
	l = U
	n = 0
h:
	if k == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		v = n
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		v = n
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		v = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = n
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	ad = ac
K:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if be == 0 {
		u = H
		goto a
	}
	ae = H + 1
	af = ad + -1
	if af != 0 {
		H = ae
		I = I + 4
		ad = af
		goto K
	}
	J = ae
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = J
	p = b + 56 + J<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if bf == 0 {
		u = o
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bg != 0 {
		goto M
	}
	u = o + 1
	goto a
B:
	bc = m.G1
	bd = Fn1588(m, l3, X, b+64, b+56, l2, w, bc+73283)
	a = m.M
	if bd < 0 {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a7 = m.G1
	a8 = Fn1588(m, l3, X, b+64, b+56, l2, w, a7+73283)
	a = m.M
	if a8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto p
M:
	bh = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bi == 0 {
		goto F
	}
	ag = o + 4
	if ag != 2 {
		o = ag
		p = p + 16
		goto L
	}
	goto f
G:
	bm = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	c = bm
	goto H
I:
	bn = m.G26
	if c == bn {
		goto t
	}
	bo = m.G14
	if c == bo {
		goto t
	}
	bp = m.G5
	if c != bp {
		goto R
	}
t:
	bq = m.G26
	an = base.B2i32(c == bq)
S:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 0 {
		goto T
	}
	if 1073741823 < i {
		goto u
	}
	ao = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[103])))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		d = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[103])))
	d = bt
b:
	aq = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[96])))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[104])))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, L, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		g = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
	g = s
v:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G32
	if bz == bA {
		goto V
	}
	t = g
	ay = b + 68
	q = 0
	az = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	h = Fn1568(m, t, ay, az)
	a = m.M
	if q == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if h == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aF = 0
	e = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if e != 0 {
		goto Y
	}
	S = aF
	T = d
	U = h
	V = 332
	goto r
n:
	P = d
	Q = 0
	R = 330
	goto q
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	P = 0
	Q = al
	R = aj
	goto q
R:
	al = 0
	am = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if am < al {
		goto Z
	}
	an = am
	goto S
T:
	if 1073741823 < i {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
U:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto aa
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	at = Fn1543(m, L)
	a = m.M
	if at == 0 {
		goto n
	}
	g = at
	goto v
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	t = N
	ay = b + 64
	q = O
	az = 3
	goto W
Y:
	bD = m.G5
	if e != bD {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = m.G5
	if aI <= 1073741823 {
		goto ae
	}
	j = bE
	k = d
	l = h
	n = r
	goto h
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, bH, b+64, int32(-2147483645), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if aK == 0 {
		goto ag
	}
	j = e
	k = d
	l = h
	n = aK
	goto h
ae:
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	bF = m.G5
	j = bF
	k = d
	l = h
	n = r
	goto h
ag:
	S = e
	T = d
	U = h
	V = 335
	goto r
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+106803, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn2266(m, a2+64895, 508, a2+777)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+106803, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn2266(m, ai+64895, 510, ai+777)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn2356(m, l3, V, b+64, J, b+80, l2, r, a9+65124, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn2356(m, l3, V, b+64, F, b+80, l2, r, a4+65124, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[110])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 510
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn2266(m, aN+64895, aK, aN+777)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G33
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[111])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 511
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn2266(m, aJ+64895, Q, aJ+777)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 511
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[112])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2392(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 512
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[113])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn2266(m, aI+64895, 512, aI+777)
	a = m.M
	goto v
}
func Fn2429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+106803, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn2266(m, a2+65087, 528, a2+777)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+106803, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn2266(m, ai+65087, 530, ai+777)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn2356(m, l3, V, b+64, J, b+80, l2, r, a9+65124, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn2356(m, l3, V, b+64, F, b+80, l2, r, a4+65124, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[110])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 530
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn2266(m, aN+65087, aK, aN+777)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G33
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[111])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 531
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn2266(m, aJ+65087, Q, aJ+777)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 531
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[112])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2392(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 532
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[113])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn2266(m, aI+65087, 532, aI+777)
	a = m.M
	goto v
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+106803, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn2266(m, a2+64806, 540, a2+777)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+106803, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn2266(m, ai+64806, 542, ai+777)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn2356(m, l3, V, b+64, J, b+80, l2, r, a9+65124, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn2356(m, l3, V, b+64, F, b+80, l2, r, a4+65124, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[110])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 542
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn2266(m, aN+64806, aK, aN+777)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G33
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[111])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 543
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn2266(m, aJ+64806, Q, aJ+777)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 543
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[112])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2392(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 544
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[113])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn2266(m, aI+64806, 544, aI+777)
	a = m.M
	goto v
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, bm, bn, ac, G, bo, bp, bq, br, H, ad, bs, bt, ae, bu, I int32
	var af, bv, bw, n, o, ag, bx, by, ah, ai, aj, ak, v, bz, al, am int32
	var an, bA, bB, ao, ap, bC, bD, r, s, d, f, h, c, bE, bF, aq int32
	var bG, J, ar, K, as, L, at, N, au, av, bH, bI, bJ, aw, ax, ay int32
	var az, bK, w, O, aA, bL, aB, bM, P, aC, bN, bO, aD, x, aE, aF int32
	var y, aG, z, aH, aI, aJ, Q, aK, aL, aM, bP, bQ, p, R, aN, aO int32
	var aP, bR, bS, bT, bU, bV, bW, bX, bY, aQ, aR, bZ, q, g, aS, aT int32
	var b0, aU, b1, b2, b3, S, A, T, aV, b4, aW, B, aX, aY, b5, e int32
	var aZ, b6, b7, b8, b9, t, U, a0, a1, ca, a2, cb, cc, cd, ce, cf int32
	var a3, cg, a4, ch, u, a5, ci, a6, a7, a8, a9, C, V, ba, cj, bb int32
	var W, bc, ck, bd, D, be, bf, bg, X, Y, Z, aa, ab, bh, i, j int32
	var k, l, E, cl, bi, F, bj int32
	var cm, cn, bk, bl int64
	var co float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bm {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		bj = 0
	}
D:
	return bj
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3072(m, l0)
	a = m.M
	bj = F
	goto D
a:
	Fn3045(m, i)
	a = m.M
	Fn3045(m, l)
	a = m.M
	Fn3045(m, k)
	a = m.M
	E = 0
	Fn3045(m, E)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cl == E {
		F = E
		goto d
	}
	bi = m.G1
	Fn3168(m)
	a = m.M
	Fn3061(m, bi+19900, j, bi+1860)
	a = m.M
	F = E
	goto d
h:
	bh = 0
	i = bh
	j = aa
	k = ab
	l = bh
	goto a
i:
	i = X
	j = Y
	k = 0
	l = Z
	goto a
o:
	X = c
	Y = 110
	Z = d
	goto i
p:
	i = g
	j = bg
	k = 0
	l = d
	goto a
e:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto E
	}
	bg = 117
	goto p
q:
	aa = 119
	ab = 0
	goto h
r:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		F = a7
		goto d
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	F = a9
	goto d
b:
	h = r
	c = s
F:
	if f != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE != bF {
		goto H
	}
	if aq <= h {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bG+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if ar < 1073741824 {
		L = J
		at = ar
		goto s
	}
	N = J
t:
	y = h + 1
	aG = N
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	if z == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G27
	bQ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[115])))
	if aM != bP {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R&1 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		g = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + 1
	g = p
v:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b0 == 0 {
		goto M
	}
	aU = 112
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[116])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = m.Env.PyNumber_Add(m, b2, b3)
	a = m.M
	if S == 0 {
		bg = aU
		goto p
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto N
	}
	i = g
	j = aU
	k = S
	l = d
	goto a
O:
	X = ap
	Y = 117
	Z = ao
	goto i
C:
	if l2 == 0 {
		goto q
	}
	goto r
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 == 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = bD
	s = ap
	d = ao
	f = bC
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto P
	}
	X = an
	Y = 112
	Z = am
	goto i
z:
	bn = m.G5
	if l2 == bn {
		goto Q
	}
	ac = 107
	G = 0
	if l2 == G {
		aa = ac
		ab = G
		goto h
	}
	bo = m.G1
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+38801)
	a = m.M
	aa = ac
	ab = G
	goto h
Q:
	br = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		ae = H
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[117])))
	ae = bt
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[117])))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		n = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[117])))
	n = bw
S:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = m.G11
	if ag == bx {
		goto T
	}
	by = m.G13
	if ag != by {
		goto U
	}
T:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah <= 1073741823 {
		goto V
	}
	r = 0
	s = n
	d = o
	f = 0
	goto b
U:
	aj = 110
	ak = 0
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v != 0 {
		goto W
	}
	i = n
	j = aj
	k = ak
	l = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = 0
	r = ai
	s = n
	d = o
	f = ai
	goto b
W:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if al == 0 {
		i = n
		j = aj
		k = ak
		l = v
		goto a
	}
	r = -1
	s = n
	d = v
	f = al
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = bA
	s = an
	d = am
	f = bB
	goto b
f:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bK == 0 {
		goto r
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bL
X:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	bM = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		aD = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[116])))
	aD = bO
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return w
G:
	au = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if au != 0 {
		y = h
		aG = au
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn3083(m, av, bI)
	a = m.M
	if bJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
	N = L
	goto t
H:
	if aq <= h {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		N = K
		goto t
	}
	L = K
	at = as
	goto s
c:
	if q == 0 {
		goto o
	}
	g = q
	goto v
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aa
	}
	aR = aQ
ab:
	bZ = m.Env.PyLong_FromLong(m, aR+1)
	a = m.M
	q = bZ
	goto c
K:
	bW = m.G25
	if aM != bW {
		goto ac
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bX = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	q = bX
	goto c
L:
	aO = R & 2
	aP = int32(uint32(R) >> 3)
	if aP == 1 {
		goto Z
	}
	if aP != 2 {
		goto ad
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bk = cm<<30 | cn
	if aO != 0 {
		goto ae
	}
	bl = bk
af:
	bR = m.Env.PyLong_FromLongLong(m, bl+1)
	a = m.M
	q = bR
	goto c
ad:
	bS = m.G27
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	q = bV
	goto c
ae:
	bl = 0 - bk
	goto af
ac:
	bY = m.Env.PyNumber_Add(m, c, p)
	a = m.M
	q = bY
	goto c
aa:
	aR = 0 - aQ
	goto ab
M:
	b5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[116])))
	if e == aZ {
		goto l
	}
	b6 = m.G5
	if e == b6 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G33
	if b7 != b8 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = t & 32
	a0 = int32(uint32(t)>>2) & 7
	if a0 == 1 {
		goto ah
	}
	if a0 != 2 {
		goto ai
	}
	if U == 0 {
		goto aj
	}
	if t&64 != 0 {
		goto ak
	}
	a1 = 28
al:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(e+a1))))
	u = ca
g:
	if u == 92 {
		goto l
	}
	goto e
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		aW = T
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = b4
am:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return A
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	h = y
	c = g
	goto F
ag:
	a5 = 0
	ci = m.Env.PyObject_RichCompare(m, e, aZ, int32(2))
	a = m.M
	a6 = Fn3167(m, ci)
	a = m.M
	if a5 <= a6 {
		goto an
	}
	i = g
	j = 114
	k = a5
	l = d
	goto a
ai:
	if U == 0 {
		goto ao
	}
	if t&64 != 0 {
		goto ap
	}
	a3 = 28
aq:
	a4 = e + a3
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(a4)))
	u = ch
	goto g
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	u = cf
	goto g
ah:
	if U == 0 {
		goto as
	}
	if t&64 != 0 {
		goto at
	}
	a2 = 28
au:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+a2))))
	u = cb
	goto g
ak:
	a1 = 20
	goto al
as:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	u = cd
	goto g
at:
	a2 = 20
	goto au
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = cg
	goto ar
ap:
	a3 = 20
	goto aq
an:
	if a6 == 0 {
		goto e
	}
	goto l
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		bb = V
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = cj
av:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bb
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = ck
aw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return C
}
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a9, b, ba, L, N, S, bb, bc, l, C, bd, be, bf, D, T int32
	var i, U, bg, bh, j, bi, bj, e, u, V, W, X, bk, O, bl, v int32
	var Y, E, bm, bn, bo, Z, aa, ab, bp, bq, br, ac, g, bs, ad, bt int32
	var ae, bu, bv, d, af, ag, bw, ah, bx, ai, by, bz, h, bA, aj, bB int32
	var ak, bC, bD, q, al, am, bE, bF, P, Q, an, ao, ap, aq, w, ar int32
	var r, as, at, c, au, av, aw, ax, ay, az, bG, bH, bI, bJ, aA, aB int32
	var aC, aD, aE, aF, n, aG, bK, aH, bL, aI, bM, bN, k, bO, aJ, bP int32
	var aK, bQ, bR, o, aL, aM, aN, aO, aP, aQ, bS, bT, x, aR, y, z int32
	var A, aS, aT, F, G, aU, aV, aW, aX, aY, s, t, H, I, aZ, a0 int32
	var J, a1, a2, a3, f, a4, a5, p, K, a6, a7, a8, B int32
	var bU int64
	_, _ = bf, bo
	R = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	ba = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == R {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 76271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107423
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, E+106803, b)
	a = m.M
b:
	a8 = m.G1
	Fn3552(m, a8+76252, 376, a8+3459)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		B = p
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		B = p
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		B = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = p
	goto d
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		p = f
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = f
	goto e
p:
	a3 = m.G1
	Fn3552(m, a3+76252, a2, a3+3459)
	a = m.M
	f = 0
	goto a
h:
	a2 = 379
	goto p
f:
	a1 = m.G1
	Fn3552(m, a1+76252, J, a1+3459)
	a = m.M
	f = 0
	goto a
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		J = I
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		J = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
	goto f
c:
	if s == 0 {
		J = t
		goto f
	}
	H = s
	I = t
	goto q
r:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	s = aW
	t = aY
	goto c
s:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		s = d
		t = G
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		s = d
		t = G
		goto c
	}
	aW = d
	aX = F
	aY = G
	goto r
i:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		s = y
		t = A
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		s = y
		t = A
		goto c
	}
	aW = y
	aX = z
	aY = A
	goto r
t:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto G
	}
	if 1073741823 < n {
		goto u
	}
	aG = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bK = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[121])))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aI == 0 {
		goto H
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	k = bM
I:
	if k != 0 {
		goto J
	}
	a2 = 381
	goto p
g:
	aE = m.G1
	Fn3552(m, aE+76252, 377, aE+3459)
	a = m.M
	p = 0
	goto e
K:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
j:
	bs = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[122])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ae == 0 {
		goto L
	}
	bu = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bu
M:
	if d != 0 {
		goto N
	}
	F = g
	G = 379
	goto s
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto P
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ab, bq)
	a = m.M
	if br == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ac = Fn3555(m, O)
	a = m.M
	if ac == 0 {
		goto h
	}
	g = ac
	goto j
Q:
	if l == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	U = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
	j = Fn3540(m, bh, b+56, 1)
	a = m.M
	if j == 0 {
		goto g
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[119])))
	e = Fn3541(m, j, bj)
	a = m.M
	if e == 0 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	if u == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto v
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	X = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[124])))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bk, O, bl)
	a = m.M
	if v == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		g = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	g = v
	goto j
n:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	i = D
	goto k
o:
	bb = m.G1
	bc = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, L, bb+76271)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < 0 {
		goto Q
	}
	if l2 != 0 {
		i = l
		goto k
	}
	if l != 0 {
		i = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 76271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107423
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+106803, b+32)
	a = m.M
	goto b
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
L:
	bv = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bv
	goto M
N:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[121])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ai == 0 {
		goto T
	}
	by = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	h = by
U:
	if h != 0 {
		goto V
	}
	H = d
	I = 380
	goto q
T:
	bz = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	h = bz
	goto U
V:
	bA = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[125])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ak == 0 {
		goto W
	}
	bC = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, aj)
	a = m.M
	q = bC
X:
	if q != 0 {
		goto Y
	}
	F = h
	G = 380
	goto s
W:
	bD = m.Env.PyObject_GetAttr(m, h, aj)
	a = m.M
	q = bD
	goto X
Y:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G32
	if bE == bF {
		goto Z
	}
	w = d
	ar = b + 60
	r = 0
	as = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	at = 0
	c = Fn3548(m, w, ar, as, at)
	a = m.M
	if r == at {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c == 0 {
		goto h
	}
	bG = m.G26
	if c == bG {
		goto A
	}
	bH = m.G14
	if c == bH {
		goto A
	}
	bI = m.G5
	if c != bI {
		goto ab
	}
A:
	bJ = m.G26
	aF = base.B2i32(c == bJ)
	goto t
Z:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	w = P
	ar = b + 56
	r = Q
	as = 2
	goto aa
ab:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aF = aB
		goto t
	}
	y = aA
	z = c
	A = 379
	goto i
J:
	bO = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[126])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aK == 0 {
		goto ae
	}
	bQ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	o = bQ
af:
	aL = 381
	if o != 0 {
		goto ag
	}
	y = 0
	z = k
	A = aL
	goto i
G:
	if 1073741823 < n {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
H:
	bN = m.Env.PyObject_GetAttr(m, i, aH)
	a = m.M
	k = bN
	goto I
ae:
	bR = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	o = bR
	goto af
ag:
	aM = m.Env.PyObject_IsInstance(m, k, o)
	a = m.M
	if aM == -1 {
		y = o
		z = k
		A = aL
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bS = m.G26
	bT = m.G14
	if aM != 0 {
		goto ah
	}
	x = bS
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		f = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	f = x
	goto a
ah:
	x = bT
	goto ai
}
func Fn4613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a7, b, a8, z, N, a9, ba, c, O, bb, bc, bd, be, bf, A int32
	var bg, bh, bi, bj, P, Q, bk, R, bl, S, bm, bn, g, bo, bp, bq int32
	var br, T, x, bs, bt, bu, U, V, W, bv, X, bw, Y, bx, by, B int32
	var Z, bz, C, bA, p, aa, ab, bB, bC, bD, ac, e, bE, ad, bF, ae int32
	var bG, bH, k, bI, bJ, D, E, af, ag, ah, ai, q, aj, l, ak, h int32
	var al, am, an, ao, ap, aq, r, bK, bL, bM, bN, ar, as, at, au, av int32
	var aw, ax, ay, bO, F, bP, s, az, aA, bQ, bR, bS, aB, f, bT, aC int32
	var bU, aD, bV, bW, n, bX, bY, G, H, aE, aF, aG, aH, aI, t, o int32
	var aJ, i, aK, aL, aM, aN, aO, aP, bZ, b0, b1, b2, aQ, u, v, aR int32
	var aS, aT, aU, aV, I, J, d, aW, aX, aY, aZ, a0, a1, a2, b3, K int32
	var a3, b4, b5, j, y, a4, a5, a6, w int32
	var b6 int64
	_, _, _ = bf, bj, bu
	L = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	a8 = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	if l3 == L {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	N = 0
	a9 = m.G1
	ba = Fn4584(m, l3, l1+l2<<2, b+72, b+68, N, z, a9+67850)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba < N {
		goto C
	}
	if c != 0 {
		goto D
	}
	O = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 67850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, O+96915, b+48)
	a = m.M
b:
	a6 = m.G1
	Fn4497(m, a6+67822, 240, a6+1938)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		w = j
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		w = j
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = j
	goto d
k:
	b3 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[129])))
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[129])))
	j = b5
	goto c
l:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if aX != 0 {
		goto k
	}
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		j = a0
		goto c
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	j = a2
	goto c
a:
	aW = m.G1
	Fn4497(m, aW+67822, d, aW+1938)
	a = m.M
	j = 0
	goto c
e:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	goto a
E:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = 243
	if aU != 0 {
		d = aV
		goto a
	}
	I = aV
	J = f
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		d = u
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS == 0 {
		I = u
		J = v
		goto e
	}
	d = u
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if U == 0 {
		goto F
	}
	bv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[130])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if Y == 0 {
		goto G
	}
	bx = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	B = bx
H:
	if B != 0 {
		j = B
		goto c
	}
	d = 242
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 67850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 29060
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+106803, b+16)
	a = m.M
	goto b
D:
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[130])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if S == 0 {
		goto I
	}
	bm = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = bm
J:
	if g != 0 {
		goto K
	}
	d = 241
	goto a
C:
	if c == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto j
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 67850
	bg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+96915, b)
	a = m.M
	goto b
I:
	bn = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = bn
	goto J
K:
	bo = m.G26
	if g == bo {
		goto p
	}
	bp = m.G14
	if g == bp {
		goto p
	}
	bq = m.G5
	if g != bq {
		goto L
	}
p:
	br = m.G26
	U = base.B2i32(g == br)
	goto n
L:
	T = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= T {
		U = T
		goto n
	}
	u = 241
	v = g
	goto f
F:
	Z = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[131])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[132])))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bz, C, bA)
	a = m.M
	if p == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		e = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
	e = p
q:
	bE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[133])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ae == 0 {
		goto N
	}
	bG = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	k = bG
O:
	if k == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G32
	if bI == bJ {
		goto Q
	}
	q = e
	aj = b + 76
	l = 0
	ak = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	h = Fn4495(m, q, aj, ak)
	a = m.M
	if l == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	r = 243
	if h == 0 {
		d = r
		goto a
	}
	bK = m.G26
	if h == bK {
		goto t
	}
	bL = m.G14
	if h == bL {
		goto t
	}
	bM = m.G5
	if h != bM {
		goto S
	}
t:
	bN = m.G26
	av = base.B2i32(h == bN)
T:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if av != 0 {
		goto k
	}
	ay = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, F, bP)
	a = m.M
	if s == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		f = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	f = s
v:
	bT = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[133])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aD == 0 {
		goto V
	}
	bV = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	n = bV
W:
	if n == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = m.G32
	if bX == bY {
		goto X
	}
	aI = b + 76
	t = f
	o = 0
	aJ = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	i = Fn4495(m, t, aI, aJ)
	a = m.M
	if o == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if i == 0 {
		d = r
		goto a
	}
	bZ = m.G26
	if i == bZ {
		goto y
	}
	b0 = m.G14
	if i == b0 {
		goto y
	}
	b1 = m.G5
	if i != b1 {
		goto Z
	}
y:
	b2 = m.G26
	aX = base.B2i32(i == b2)
	goto l
G:
	by = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	B = by
	goto H
M:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto z
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ab, bC)
	a = m.M
	if bD != 0 {
		goto aa
	}
	d = 243
	goto a
z:
	ac = Fn4500(m, C)
	a = m.M
	if ac != 0 {
		e = ac
		goto q
	}
	d = 243
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
N:
	bH = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	k = bH
	goto O
P:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto ab
	}
	d = 243
	goto a
Q:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto A
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	q = D
	aj = b + 72
	l = E
	ak = 2
	goto R
S:
	ar = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ar {
		av = ar
		goto T
	}
	u = 243
	v = h
	goto f
ab:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 243
	if at == 0 {
		I = au
		J = e
		goto e
	}
	d = au
	goto a
U:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ae
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aA, bR)
	a = m.M
	if bS == 0 {
		d = r
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aB = Fn4500(m, F)
	a = m.M
	if aB == 0 {
		d = r
		goto a
	}
	f = aB
	goto v
V:
	bW = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	n = bW
	goto W
X:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
af:
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aI = b + 72
	t = G
	o = H
	aJ = 2
	goto Y
Z:
	aQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aQ {
		aX = aQ
		goto l
	}
	u = 243
	v = i
	goto f
}
func Fn6939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, B, a5, C, D, T, E, U, F, V, G, W, H, a6, a7 int32
	var X, a8, Y, a9, Z, i, ba, I, bb, J, bc, q, aa, K, L, ab int32
	var N, ac, r, ad, bd, ae, be, af, j, bf, ag, ah, bg, bh, bi, k int32
	var bj, d, l, n, o, f, bk, bl, bm, ai, aj, ak, s, O, bn, bo int32
	var bp, al, am, bq, br, c, an, ao, h, P, ap, Q, bs, g, aq, bt int32
	var bu, t, ar, as, at, au, av, aw, ax, ay, az, aA, bv, bw, u, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, e, aL, p, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, S, v, bx, by, bz, w, aU, aV, x, aW, aX int32
	var y, aY, aZ, z, a0, a1, a2, A int32
	var a3, bA, bB int64
	_, _, _ = bf, bi, bz
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 61865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29060
	bf = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto E
	}
	ag = j + 7696
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 3 {
		goto G
	}
	ah = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, j+106803, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	a2 = m.G1
	Fn6255(m, a2+61839, 3080, a2+2714)
	a = m.M
	A = 0
h:
	m.G0 = b + 112
	return A
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 61865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, v+106803, b+32)
	a = m.M
	goto d
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto I
	}
	bk = m.G1
	bl = m.G6
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+53166)
	a = m.M
	e = 3086
a:
	aL = m.G1
	Fn6255(m, aL+61839, e, aL+2714)
	a = m.M
	p = 0
s:
	if d == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		A = p
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		A = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = p
	goto h
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = bj
	l = k
	goto r
m:
	switch l2 + -3 {
	case 0:
		K = 0
		goto t
	case 1:
		goto J
	default:
		goto D
	}
n:
	H = 0
	a6 = m.G1
	a7 = Fn6687(m, l3, l1+l2<<2, b+64, H, b+96, l2, C, a6+61865, H)
	a = m.M
	if a7 < H {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		i = X
		goto K
	}
	a8 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Y {
		goto L
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
L:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	i = Z
K:
	if 2 < uint32(l2) {
		k = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto M
	}
	S = l2
	goto i
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto o
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto p
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto q
M:
	I = l2 + 1
	if I == 3 {
		k = i
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if bb == 0 {
		S = I
		goto i
	}
	J = l2 + 2
	if J == 3 {
		k = i
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bc == 0 {
		S = J
		goto i
	}
	k = i
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	if K != 0 {
		d = r
		l = K
		goto r
	}
	bd = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ae {
		goto U
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ae + 1
U:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	k = af
	goto b
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	K = q
	goto t
E:
	ag = j + 8377
	goto F
G:
	ah = 3
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = b + 68
	ak = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[139])))
	if O != bn {
		goto X
	}
	al = 24
Y:
	am = *(*int32)(unsafe.Add(a, uint32(s+al)))
	if am == 0 {
		goto u
	}
	bq = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, aj, -2147483646, 0)
	a = m.M
	c = bq
Z:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	h = 3086
	if c == 0 {
		e = h
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto aa
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	Q = ap
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bs = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[140])))
	if g == 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
ac:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[141])))
	t = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), g)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if t == 0 {
		e = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ad:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if u != 0 {
		goto ae
	}
	e = 3087
	goto a
u:
	br = m.Env.PyObject_VectorcallDict(m, s, aj, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto Z
X:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bo&8 == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)+28))
	al = bp
	goto Y
ab:
	if 1073741823 < Q {
		e = h
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		aJ = R
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		e = h
		goto a
	}
	aJ = aI
af:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = h
	goto a
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		p = aF
		goto s
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	p = aH
	goto s
}
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a1, b, n, B, C, G, a2, a3, H, a4, I, a5, J, g, K int32
	var a6, o, L, d, N, a7, O, a8, P, h, Q, a9, R, ba, S, i int32
	var bb, j, k, D, bc, bd, be, bf, p, bg, bh, bi, q, bj, bk, bl int32
	var bm, T, c, bn, U, bo, bp, V, W, bq, X, br, Y, bs, bt, Z int32
	var bu, aa, bv, ab, bw, bx, ac, ad, ae, by, bz, f, af, ag, r, bA int32
	var ah, bB, ai, bC, bD, aj, s, ak, bE, al, bF, am, bG, bH, an, bI int32
	var ao, bJ, ap, bK, bL, aq, ar, as, at, au, e, av, l, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, bN, bO int32
	var bP, bQ, t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU int32
	var aV, y, aW, aX, z, aY, aZ, a0, A int32
	var E, bR, bS, bT, bU int64
	_, _, _, _ = bf, bi, bl, bQ
	F = 0
	a1 = m.G0
	b = a1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	n = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == F {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 107423
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+106803, b+16)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	a0 = m.G1
	Fn7312(m, a0+85622, 59, a0+3488)
	a = m.M
	A = 0
j:
	m.G0 = b + 160
	return A
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aK)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aL+96915, b+80)
	a = m.M
	goto b
y:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[148])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if U == 0 {
		goto z
	}
	bo = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = bo
A:
	W = 0
	if W <= V {
		goto B
	}
	e = 154
a:
	av = m.G1
	Fn7312(m, av+85622, e, av+3488)
	a = m.M
	l = W
n:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		A = l
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		A = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = l
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 107423
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, q+106803, b+48)
	a = m.M
	goto b
k:
	if l2 != 1 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 87280
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+96915, b)
	a = m.M
	goto b
l:
	a2 = m.G1
	a3 = Fn7418(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+87280)
	a = m.M
	if a3 < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H != 0 {
		g = H
		goto D
	}
	a4 = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < I {
		goto E
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = I + 1
E:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	g = J
D:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K != 0 {
		d = K
		goto F
	}
	a6 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[149])))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	d = o
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != 0 {
		h = N
		goto H
	}
	a7 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < O {
		goto I
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = O + 1
I:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	h = P
H:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Q != 0 {
		i = Q
		goto J
	}
	a9 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < R {
		goto K
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = R + 1
K:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	i = S
J:
	if l2 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto C
	}
L:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j != 0 {
		goto M
	}
	aK = b + 96 | 4
	goto m
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	goto l
M:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k != 0 {
		goto y
	}
	aK = b + 96 | 8
	goto m
z:
	bp = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = bp
	goto A
B:
	bq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[147])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if Y == 0 {
		goto O
	}
	bs = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, j)
	a = m.M
	Z = bs
P:
	if 0 <= Z {
		goto Q
	}
	e = 155
	goto a
O:
	bt = m.Env.PyObject_SetAttr(m, c, X, j)
	a = m.M
	Z = bt
	goto P
Q:
	bu = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[150])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ab == 0 {
		goto R
	}
	bw = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, k)
	a = m.M
	ac = bw
S:
	if 0 <= ac {
		goto T
	}
	e = 156
	goto a
R:
	bx = m.Env.PyObject_SetAttr(m, c, aa, k)
	a = m.M
	ac = bx
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
U:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bz, b+96, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	r = 157
	if f == 0 {
		e = r
		goto a
	}
	bA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[152])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ai == 0 {
		goto V
	}
	bC = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, f)
	a = m.M
	aj = bC
W:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj < 0 {
		goto X
	}
	if 1073741823 < s {
		goto v
	}
	ak = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[153])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if am == 0 {
		goto Y
	}
	bG = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, h)
	a = m.M
	an = bG
Z:
	if 0 <= an {
		goto aa
	}
	e = 158
	goto a
V:
	bD = m.Env.PyObject_SetAttr(m, c, ah, f)
	a = m.M
	aj = bD
	goto W
X:
	if 1073741823 < s {
		e = r
		goto a
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = r
	goto a
Y:
	bH = m.Env.PyObject_SetAttr(m, c, al, h)
	a = m.M
	an = bH
	goto Z
aa:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[154])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if ap == 0 {
		goto ab
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = bK
ac:
	if 0 <= aq {
		goto ad
	}
	e = 159
	goto a
ab:
	bL = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = bL
	goto ac
ad:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		l = ar
		goto n
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	l = at
	goto n
}
func Fn8088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, c, a4, G, H, U, a5, a6, n, A, a7, a8, a9, B, V int32
	var b, ba, W, X, Y, C, bb, bc, bd, Z, aa, ab, be, p, bf, I int32
	var bg, bh, bi, bj, ac, f, bk, bl, bm, bn, bo, J, ad, ae, af, ag int32
	var bp, q, bq, K, br, bs, bt, bu, ah, g, bv, bw, bx, by, bz, L int32
	var ai, aj, ak, al, bA, r, bB, N, bC, bD, bE, bF, am, h, bG, bH int32
	var bI, bJ, bK, O, an, ao, ap, aq, bL, s, bM, P, bN, bO, bP, bQ int32
	var ar, i, bR, bS, bT, bU, bV, Q, as, at, au, av, aw, ax, bW, bX int32
	var ay, az, bY, bZ, aA, aB, aC, b0, b1, aD, b2, d, aE, aF, D, b3 int32
	var b4, aG, aH, aI, b5, b6, aJ, aK, aL, b7, b8, aM, aN, b9, ca, aO int32
	var R, aP, aQ, cb, cc, t, aR, aS, aT, aU, aV, aW, E, j, k, l int32
	var o, u, v, w, aX, S, x, y, aY, aZ, e, F, a0, a1, a2, z int32
	var cd int64
	_, _ = a9, bd
	T = 0
	a3 = m.G0
	c = a3 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	a4 = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cd
	if l3 == T {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 73770
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 107423
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, C+106803, c)
	a = m.M
d:
	a2 = m.G1
	Fn8042(m, a2+73756, 26, a2+1882)
	a = m.M
	z = 0
f:
	m.G0 = c + 80
	return z
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if F == 0 {
		z = e
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		z = e
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		z = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = e
	goto f
H:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
I:
	be = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[156])))
	bf = m.G5
	if p == bf {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G25
	if I == bg {
		goto i
	}
	bh = m.G27
	if I != bh {
		goto J
	}
	if b == p {
		goto a
	}
i:
	ac = 30
	f = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	if f == 0 {
		E = ac
		goto g
	}
	bk = m.G26
	if f == bk {
		goto r
	}
	bl = m.G14
	if f == bl {
		goto r
	}
	bm = m.G5
	if f != bm {
		goto K
	}
r:
	bn = m.G26
	J = base.B2i32(f == bn)
L:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	af = 0
	if J < af {
		j = af
		k = b
		l = ac
		goto c
	}
	ag = J
M:
	if ag != 0 {
		goto a
	}
	bp = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[157])))
	bq = m.G5
	if q == bq {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = m.G25
	if K == br {
		goto h
	}
	bs = m.G27
	if K != bs {
		goto N
	}
	if b != q {
		goto h
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		e = aU
		goto b
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	e = aW
	goto b
O:
	if n == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
k:
	ba = m.G5
	if b != ba {
		goto H
	}
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		e = W
		goto b
	}
	Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	e = Y
	goto b
p:
	if l2 != 1 {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	b = B
	goto k
q:
	a5 = m.G1
	a6 = Fn8089(m, l3, l1+l2<<2, c+64, c+76, l2, G, a5+73770)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a6 < 0 {
		goto O
	}
	if l2 != 0 {
		b = n
		goto k
	}
	if n != 0 {
		b = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 73770
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 107423
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+106803, c+32)
	a = m.M
	goto d
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	goto q
l:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		e = y
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto b
e:
	Fn8030(m, v)
	a = m.M
	Fn8030(m, u)
	a = m.M
	aX = m.G1
	Fn8042(m, aX+73756, w, aX+1882)
	a = m.M
	S = 0
	if o == S {
		e = S
		goto b
	}
	x = o
	y = S
	goto l
c:
	o = 0
	u = j
	v = k
	w = l
	goto e
g:
	j = 0
	k = b
	l = E
	goto c
J:
	bi = m.G33
	if I != bi {
		goto i
	}
	if b == p {
		goto a
	}
	bj = m.Env.PyUnicode_Equal(m, b, p)
	a = m.M
	ag = base.B2i32(bj != 0)
	goto M
K:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bo
	goto L
t:
	if al != 0 {
		goto a
	}
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[158])))
	bB = m.G5
	if r == bB {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = m.G25
	if N == bC {
		goto m
	}
	bD = m.G27
	if N != bD {
		goto R
	}
	if b == r {
		goto a
	}
m:
	am = 30
	h = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	if h == 0 {
		E = am
		goto g
	}
	bG = m.G26
	if h == bG {
		goto u
	}
	bH = m.G14
	if h == bH {
		goto u
	}
	bI = m.G5
	if h != bI {
		goto S
	}
u:
	bJ = m.G26
	O = base.B2i32(h == bJ)
T:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ap = 0
	if O < ap {
		j = ap
		k = b
		l = am
		goto c
	}
	aq = O
U:
	if aq != 0 {
		goto a
	}
	bL = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[159])))
	bM = m.G5
	if s == bM {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G25
	if P == bN {
		goto n
	}
	bO = m.G27
	if P != bO {
		goto V
	}
	if b == s {
		goto a
	}
n:
	ar = 30
	i = m.Env.PyObject_RichCompare(m, b, s, int32(2))
	a = m.M
	if i == 0 {
		E = ar
		goto g
	}
	bR = m.G26
	if i == bR {
		goto w
	}
	bS = m.G14
	if i == bS {
		goto w
	}
	bT = m.G5
	if i != bT {
		goto W
	}
w:
	bU = m.G26
	Q = base.B2i32(i == bU)
X:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	au = 0
	if Q < au {
		j = au
		k = b
		l = ar
		goto c
	}
	av = Q
Y:
	if av != 0 {
		goto a
	}
	aw = 0
	ax = 30
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[160])))
	ay = Fn8090(m, b, bX)
	a = m.M
	if ay < aw {
		j = aw
		k = b
		l = ax
		goto c
	}
	if ay != 0 {
		goto a
	}
	az = 0
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[161])))
	aA = Fn8090(m, b, bZ)
	a = m.M
	if aA < az {
		j = az
		k = b
		l = ax
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if aA != 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = m.G27
	if b0 != b1 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	d = b
z:
	if d != 0 {
		goto ab
	}
	aE = 0
	j = aE
	k = aE
	l = 39
	goto c
h:
	ah = 30
	g = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if g == 0 {
		E = ah
		goto g
	}
	bv = m.G26
	if g == bv {
		goto A
	}
	bw = m.G14
	if g == bw {
		goto A
	}
	bx = m.G5
	if g != bx {
		goto ac
	}
A:
	by = m.G26
	L = base.B2i32(g == by)
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ak = 0
	if L < ak {
		j = ak
		k = b
		l = ah
		goto c
	}
	al = L
	goto t
N:
	bt = m.G33
	if K != bt {
		goto h
	}
	if b == q {
		goto a
	}
	bu = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	al = base.B2i32(bu != 0)
	goto t
ac:
	bz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	L = bz
	goto ad
R:
	bE = m.G33
	if N != bE {
		goto m
	}
	if b == r {
		goto a
	}
	bF = m.Env.PyUnicode_Equal(m, b, r)
	a = m.M
	aq = base.B2i32(bF != 0)
	goto U
S:
	bK = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	O = bK
	goto T
V:
	bP = m.G33
	if P != bP {
		goto n
	}
	if b == s {
		goto a
	}
	bQ = m.Env.PyUnicode_Equal(m, b, s)
	a = m.M
	av = base.B2i32(bQ != 0)
	goto Y
W:
	bV = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Q = bV
	goto X
Z:
	b2 = m.Env.PyNumber_Long(m, b)
	a = m.M
	d = b2
	goto z
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 1
	d = b
	goto z
ab:
	aF = 0
	D = 40
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[162])))
	aG = Fn8091(m, d, b4)
	a = m.M
	if !(aF <= aG) {
		o = d
		u = aF
		v = 0
		w = D
		goto e
	}
	if aG != 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
ae:
	aI = 0
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[163])))
	aJ = Fn8092(m, d, b6, 204)
	a = m.M
	if aI <= aJ {
		goto af
	}
	o = d
	u = d
	v = aI
	w = D
	goto e
D:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		x = d
		y = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
	x = d
	y = t
	goto l
C:
	cc = m.G14
	t = cc
	goto D
af:
	aK = 1
	if aJ != 0 {
		R = aK
		goto o
	}
	aL = 0
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[164])))
	aM = Fn8092(m, d, b8, 205)
	a = m.M
	if aL <= aM {
		goto ag
	}
	o = d
	u = d
	v = aL
	w = D
	goto e
o:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cb = m.G26
	if R == 0 {
		t = cb
		goto D
	}
	goto C
ag:
	if aM != 0 {
		R = aK
		goto o
	}
	aN = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[165])))
	aO = Fn8092(m, d, ca, 304)
	a = m.M
	if !(aN <= aO) {
		o = d
		u = d
		v = aN
		w = D
		goto e
	}
	R = base.B2i32(aO != 0)
	goto o
}
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8174(m, l0)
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
	Fn8377(m)
	a = m.M
	Fn8163(m, bP+37159, 271, bP+1010)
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
	cr = Fn8385(m)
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
	cu = m.Env.PyErr_Format(m, ct, by+55889, b+48)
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[166])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[168])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[168])))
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
	b7 = Fn8197(m, aF, b6)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = at + 98613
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
	ce = m.Env.PyErr_Format(m, cd, cb+106887, b+16)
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
	ch = m.Env.PyErr_Format(m, cg, aU+55889, b+32)
	a = m.M
	A = c
	B = aj
	goto b
ad:
	aV = 107423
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
	ck = Fn8382(m, cj, 2)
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
	bz = 107423
	goto L
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var i, j, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, k int32
	var bz, bA, P, Q, aq, ar, as, at, l, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, q, S, aG, T, aH, bL, aI, aJ, aK, r, aL, U, V int32
	var W, bM, bN, X, aM, aN, aO, aP, aQ, bO, bP, s, aR, aS, bQ, bR int32
	var n, aT, aU, aV, aW, aX, bS, e, aY, aZ, h, y, a0, a1, z, a2 int32
	var a3, t, A, bT, bU, bV, B, a4, a5, C, a6, a7, a8, u int32
	var bW int64
	var o float64
	_, _, _ = bf, bp, bV
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bW = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	if l3 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto r
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 87391
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29060
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+106803, b+16)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn8882(m, a8+87368, 214, a8+1770)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 87391
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29060
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+106803, b+48)
	a = m.M
	goto d
D:
	t = i + 2
	goto c
E:
	t = i + 3
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 46307
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67870, b)
	a = m.M
b:
	aX = m.G1
	Fn8882(m, aX+87368, 215, aX+1770)
	a = m.M
	h = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = h
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = h
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = h
	goto f
t:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		t = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto J
	}
	t = i + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn9043(m, l3, Z, b+80, I, b+72, l2, v, bg+87391, I)
	a = m.M
	if bh < I {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto g
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn9043(m, l3, Z, b+80, F, b+72, l2, v, bb+87391, F)
	a = m.M
	if bc < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto s
J:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	ai = i + 4
	if ai != 2 {
		i = ai
		j = j + 16
		goto I
	}
	goto g
a:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		h = e
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		h = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto l
h:
	bS = m.G14
	e = bS
	goto a
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[171])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto u
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[171])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	k = bx
S:
	if k == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	l = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = Fn8870(m, p, au, av)
	a = m.M
	if l == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if c == 0 {
		goto b
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[172])))
	bC = m.G5
	if g == bC {
		goto i
	}
	bD = m.G14
	if c == g {
		e = bD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G25
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G26
	if base.F64_gt(o, base.F64_convert_i32_s(bF*(1-R&3))) != 0 {
		e = bG
		goto a
	}
	goto h
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
i:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(4))
	a = m.M
	if aU != 0 {
		e = aU
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
o:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	e = n
	goto a
j:
	bR = m.G14
	n = bR
	goto o
y:
	bQ = m.G26
	if 0 < aS {
		n = bQ
		goto o
	}
	goto j
p:
	if s == 0 {
		goto j
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bO - bP
	goto p
u:
	if d == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	k = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	l = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bK = m.G27
	if aE != bK {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	if r == 0 {
		goto j
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bM - bN
	if uint32(V) < 2 {
		s = X
		goto p
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto p
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_gt(o, float64(0)) == 0 {
		goto h
	}
	e = bH
	goto a
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	bI = m.G26
	if 1 < uint32(aF) {
		e = bI
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto h
	}
	goto i
ag:
	if aF == 0 {
		goto h
	}
	bJ = m.G26
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto i
	}
	e = bJ
	goto a
ac:
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		goto j
	}
	bL = m.G26
	if uint32(T) < uint32(aH) {
		n = bL
		goto o
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn9180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, aX, b, aY, I, J, Z, K, aZ, a0, k, x, a1, a2, a3, y int32
	var aa, f, q, r, a4, L, l, a5, ab, N, z, a6, a7, a8, ac, ad int32
	var ae, O, af, a9, g, h, i, ba, ag, bb, ah, bc, bd, d, be, ai int32
	var bf, aj, bg, bh, s, ak, al, P, am, an, ao, ap, aq, ar, Q, bi int32
	var bj, bk, R, t, as, bl, at, bm, bn, e, bo, au, bp, av, bq, br int32
	var S, aw, ax, bs, T, bt, bu, bv, bw, bx, A, ay, az, aA, by, U int32
	var aB, bz, bA, aC, bB, bC, bD, aD, bE, V, bF, bG, c, W, bH, aE int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, u, bT, bU, bV, B int32
	var v, C, aF, aG, n, aH, bW, bX, bY, aI, aJ, aK, aL, aM, bZ, o int32
	var j, D, aN, aO, E, aP, aQ, aR, X, F, G, aS, aT, p, H, aU int32
	var aV, aW, w int32
	var b0 int64
	_, _ = a3, a8
	Y = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	aY = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	if l3 == Y {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 90758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107423
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, z+106803, b)
	a = m.M
a:
	aW = m.G1
	Fn8882(m, aW+90666, 1044, aW+1770)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
n:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[174])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto w
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	d = bc
x:
	if d == 0 {
		goto o
	}
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[175])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto y
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	s = bg
z:
	if s == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if h == P {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if i == 0 {
		c = s
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		c = s
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		c = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = s
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G33
	if W != bH {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	n = c
C:
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = Fn9097(m, b+56, 3, bY+36, aI<<25>>31+int32(uint32(aI)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ != 0 {
		goto D
	}
	o = 1052
	j = c
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aR = m.G1
	Fn8882(m, aR+90666, o, aR+1770)
	a = m.M
	X = 0
	if j == X {
		p = X
		goto i
	}
	F = X
	G = j
E:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		p = F
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		p = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = F
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		w = p
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		w = p
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		w = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = p
	goto c
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
G:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
H:
	a9 = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	g = l
	h = O
	i = a9
	goto n
I:
	if k == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	L = a4
J:
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto K
	}
	a5 = m.G5
	if l != a5 {
		goto F
	}
K:
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ab != 0 {
		L = ab
		goto J
	}
	N = 0
	g = N
	h = N
	i = N
	goto n
l:
	if l2 != 1 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	f = y
	goto j
m:
	K = 0
	aZ = m.G1
	a0 = Fn9043(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, aZ+90758, K)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < K {
		goto I
	}
	if l2 != 0 {
		f = k
		goto j
	}
	if k != 0 {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 90758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107423
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+106803, b+32)
	a = m.M
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto m
w:
	bd = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	d = bd
	goto x
N:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8873(m, t, bT, bU, bV)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8873(m, r, h, g, i)
	a = m.M
	v = 0
	C = 1049
	if B == v {
		o = C
		j = v
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		o = C
		j = v
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		o = C
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = C
	j = v
	goto b
o:
	Fn8841(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bi = m.G4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn8872(m, r, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	Fn8873(m, r, h, g, i)
	a = m.M
	o = 1046
	j = Q
	goto b
y:
	bh = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	s = bh
	goto z
O:
	R = m.G1
	Fn8882(m, R+90666, 1046, R+1770)
	a = m.M
	Fn9094(m, r, b+88, b+92, b+84)
	a = m.M
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8871(m, t, b+80, b+76, b+72)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if at == 0 {
		goto P
	}
	bm = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	e = bm
Q:
	if e == 0 {
		goto q
	}
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[178])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto R
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	S = bq
S:
	if S == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8841(m, bs)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8841(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8841(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	aD = S
T:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8841(m, bE)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8841(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8841(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	Fn8873(m, r, h, g, i)
	a = m.M
	c = aD
	goto d
P:
	bn = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	e = bn
	goto Q
q:
	Fn8841(m, e)
	a = m.M
	bv = m.G4
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = Fn8872(m, t, bw)
	a = m.M
	if bx == 0 {
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ay
	if A == ay {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	by = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[179])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[179])))
	aC = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8873(m, t, bB, bC, bD)
	a = m.M
	aD = aC
	goto T
R:
	br = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	S = br
	goto S
A:
	bI = m.G27
	if W != bI {
		goto V
	}
	bJ = m.G27
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = bL
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u != 0 {
		n = u
		goto C
	}
	o = 1052
	j = c
	goto b
V:
	bM = m.G25
	if W == bM {
		bN = m.G25
		bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
		bP = m.T0[bO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = bP
		goto s
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[180])))
	bS = m.Env.PyObject_Format(m, c, bR)
	a = m.M
	u = bS
	goto s
D:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	F = bZ
	G = c
	goto E
}
func Fn9436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ba, b, X, I, J, Y, K, Z, L, aa, bb, bc, ab, bd, ac int32
	var be, ad, t, bf, N, bg, u, ae, O, P, af, Q, ag, bh, ah, bi int32
	var ai, l, bj, aj, ak, bk, bl, bm, c, bn, bo, d, bp, bq, br, al int32
	var am, bs, v, bt, w, bu, bv, x, y, an, ao, bw, bx, R, h, ap int32
	var by, S, bz, n, aq, ar, bA, bB, bC, as, e, bD, at, bE, au, bF int32
	var bG, g, av, bH, aw, bI, ax, bJ, bK, i, bL, bM, T, U, ay, az int32
	var aA, aB, o, aC, j, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, p, z, k, V, aP, aQ, aR, aS, aT, W, q, r, aU, aV, f int32
	var A, aW, aX, B, aY, aZ, C, a0, a1, a2, D, bN, bO, bP, E, a3 int32
	var a4, F, a5, a6, G, a7, a8, a9, s int32
	var bQ, bR int64
	_, _, _ = bj, bm, bP
	H = 0
	ba = m.G0
	b = ba - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l3 == H {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70630
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	bj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aj = l + 7696
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto H
	}
	ak = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, l+106803, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	a9 = m.G1
	Fn9226(m, a9+70612, 381, a9+3054)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, D+106803, b+32)
	a = m.M
	goto e
a:
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == bn {
		goto s
	}
	bp = m.G14
	if c == bp {
		goto s
	}
	bq = m.G5
	if c != bq {
		goto J
	}
s:
	br = m.G26
	am = base.B2i32(c == br)
K:
	bs = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[183])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == 0 {
		goto L
	}
	if w == 0 {
		goto M
	}
	bu = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	x = bu
N:
	if x == 0 {
		goto h
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto O
	}
	an = 0
	p = x
	z = an
	k = an
	V = 382
t:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aT = m.G1
	Fn9226(m, aT+70612, V, aT+3054)
	a = m.M
	W = 0
	if z == W {
		f = W
		goto d
	}
	q = z
	r = W
v:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		f = r
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		f = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		s = f
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		s = f
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		s = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = f
	goto c
n:
	switch l2 + -2 {
	case 0:
		O = H
		goto w
	case 1:
		goto P
	default:
		goto E
	}
o:
	bb = m.G1
	bc = Fn9377(m, l3, l1+l2<<2, b+80, b+64, l2, I, bb+70630)
	a = m.M
	if bc < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		t = ab
		goto Q
	}
	bd = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ac {
		goto R
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	t = ad
Q:
	if 1 < uint32(l2) {
		c = t
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bf == 0 {
		a2 = l2
		goto r
	}
	N = l2 + 1
	if N == 2 {
		c = t
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+N<<2)))
	if bg == 0 {
		a2 = N
		goto r
	}
	c = t
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto q
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if O != 0 {
		c = O
		goto a
	}
	bh = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto X
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
X:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	c = ai
	goto a
P:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	O = u
	goto w
F:
	aj = l + 8377
	goto G
H:
	ak = 2
	goto I
h:
	aO = m.G1
	Fn9226(m, aO+70612, 382, aO+3054)
	a = m.M
	f = 0
	goto d
J:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto h
	}
	am = al
	goto K
x:
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[184])))
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[185])))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, S, bz)
	a = m.M
	if n == 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	e = n
y:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[186])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto aa
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	g = bF
ab:
	av = 383
	if g != 0 {
		goto ac
	}
	p = e
	z = h
	k = 0
	V = av
	goto t
L:
	if w == 0 {
		goto ad
	}
	bw = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	R = bw
ae:
	if R == 0 {
		goto h
	}
	h = R
	goto x
M:
	bv = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	x = bv
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	h = y
	goto x
ad:
	bx = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	R = bx
	goto ae
l:
	aN = m.G1
	Fn9226(m, aN+70612, 383, aN+3054)
	a = m.M
	q = h
	r = 0
	goto v
Z:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ag
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	as = Fn9233(m, S)
	a = m.M
	if as == 0 {
		goto l
	}
	e = as
	goto y
aa:
	bG = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	g = bG
	goto ab
ac:
	bH = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[187])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ax == 0 {
		goto ah
	}
	bJ = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	i = bJ
ai:
	if i == 0 {
		p = e
		z = h
		k = g
		V = av
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G32
	if bL == bM {
		goto aj
	}
	o = e
	aC = b + 80 | 4
	j = 0
	aD = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aE = Fn9219(m, o, aC, aD)
	a = m.M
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
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if aE != 0 {
		q = h
		r = aE
		goto v
	}
	goto l
ah:
	bK = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	i = bK
	goto ai
aj:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
al:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
am:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = T
	aC = b + 80
	j = U
	aD = 5
	goto ak
}
func Fn10239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, af, be, E, ag, N, ah, O, ai, P, bf, bg, Q, aj, R int32
	var ak, F, bh, bi, bj, S, bk, bl, al, T, U, am, bm, an, ao, V int32
	var o, p, bn, bo, bp, bq, ap, W, X, Y, w, aq, G, br, bs, x int32
	var bt, y, d, ar, bu, as, bv, at, bw, bx, e, au, av, by, bz, c int32
	var aw, Z, ax, ay, az, aA, aB, k, bA, bB, f, j, z, aa, bC, q int32
	var aC, aD, A, r, aE, aF, aG, aH, bD, bE, ab, ac, aI, aJ, aK, aL int32
	var B, aM, ad, aN, s, aO, aP, aQ, aR, aS, aT, ae, aU, aV, aW, aX int32
	var aY, l, n, g, h, i, aZ, t, u, v, a0, a1, a2, a3, H, a4 int32
	var a5, I, a6, a7, C, J, bF, bG, bH, K, a8, a9, L, ba, bb, bc int32
	var D int32
	var bI int64
	_, _ = bj, bH
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 46715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29060
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, F+106803, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bc = m.G1
	Fn10050(m, bc+46690, 697, bc+1036)
	a = m.M
	D = 0
f:
	m.G0 = b + 96
	return D
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 46715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29060
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, J+106803, b+32)
	a = m.M
	goto d
C:
	C = o + 2
	goto c
D:
	C = o + 3
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	w = 699
	aq = m.Env.PyObject_Size(m, X)
	a = m.M
	if aq == -1 {
		goto o
	}
	G = m.Env.PyLong_FromSsize_t(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bs = m.G27
	if br == bs {
		d = G
		goto E
	}
	x = 0
	bt = Fn10240(m, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt < x {
		goto F
	}
	d = y
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[190])))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if at == ar {
		goto G
	}
	bw = m.T0[at].(func(*base.Module, int32, int32) int32)(m, W, as)
	a = m.M
	e = bw
H:
	au = 700
	if e == 0 {
		l = d
		n = au
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto i
	}
	Z = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		ay = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax
J:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if c == 0 {
		l = d
		n = au
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = Fn10182(m, c, d)
	a = m.M
	if aA <= aB {
		goto K
	}
	g = c
	h = d
	i = 701
a:
	aZ = m.G1
	Fn10050(m, aZ+46690, i, aZ+1036)
	a = m.M
	t = Y
	u = g
	v = h
p:
	if v == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		D = t
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		D = t
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		D = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = t
	goto f
q:
	al = (2 - l2) & 3
	if al == 0 {
		V = l2
		goto L
	}
	T = l2
	U = b + 64 + l2<<2
	am = al
M:
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm == 0 {
		C = T
		goto c
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		T = an
		U = U + 4
		am = ao
		goto M
	}
	V = an
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = V
	p = b + 64 + V<<2
N:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == 0 {
		C = o
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bo != 0 {
		goto O
	}
	C = o + 1
	goto c
z:
	S = 0
	bk = m.G1
	bl = Fn10151(m, l3, ag, b+72, S, b+64, l2, E, bk+46715, S)
	a = m.M
	if bl < S {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = 0
	bf = m.G1
	bg = Fn10151(m, l3, ag, b+72, P, b+64, l2, E, bf+46715, P)
	a = m.M
	if bg < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto n
O:
	bp = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bp == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bq == 0 {
		goto D
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto N
	}
	goto g
b:
	g = 0
	h = l
	i = n
	goto a
o:
	l = 0
	n = w
	goto b
F:
	if y == 0 {
		l = x
		n = w
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		l = x
		n = w
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		l = x
		n = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = x
	n = w
	goto b
G:
	bx = m.Env.PyObject_GetAttr(m, W, as)
	a = m.M
	e = bx
	goto H
K:
	if aB == 0 {
		goto T
	}
	k = 702
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[192])))
	f = Fn10031(m, bB)
	a = m.M
	if f == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	j = 0
	z = Fn10160(m, X, j, j, j, b+92, j, j, j)
	a = m.M
	if z == j {
		r = j
		goto r
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	bC = m.G42
	q = Fn10034(m, bC, b+76, -2147483647, aa)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if q == 0 {
		r = aa
		goto r
	}
	A = Fn10241(m, d, c)
	a = m.M
	if A != 0 {
		goto U
	}
	r = q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if r == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		g = c
		h = d
		i = k
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		g = c
		h = d
		i = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = c
	h = d
	i = k
	goto a
T:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto V
	}
	t = c
	u = c
	v = d
	goto p
U:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = m.G32
	if bD == bE {
		goto W
	}
	B = f
	aM = b + 76
	ad = 0
	aN = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	s = Fn10034(m, B, aM, aN, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	Fn10017(m, ad)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if s == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	ae = 0
	Fn10087(m, s, ae, ae, ae)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = c
	h = d
	i = k
	goto a
W:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	B = ab
	aM = b + 72
	ad = ac
	aN = 3
	goto X
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
	t = c
	u = c
	v = d
	goto p
}
func Fn10256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, ab, bi, C, ac, N, ad, O, ae, P, bj, bk, Q, af, R int32
	var ag, D, bl, bm, bn, S, bo, bp, ah, T, U, ai, bq, aj, ak, V int32
	var q, r, br, bs, bt, bu, al, bv, u, s, am, h, bw, bx, g, an int32
	var ao, v, ap, by, W, bz, w, aq, ar, bA, bB, bC, as, bD, bE, bF int32
	var at, au, av, i, bG, X, j, bH, aw, Y, ax, Z, ay, bI, E, k int32
	var l, c, bJ, az, bK, aA, bL, bM, t, aB, F, aC, aD, aE, aF, aG int32
	var aH, aI, bN, bO, bP, G, aJ, aK, aL, bQ, bR, aM, aN, aO, aP, aQ int32
	var aR, n, aS, aT, aU, aV, aW, bS, aa, aX, bT, bU, x, aY, aZ, a0 int32
	var a1, a2, a3, a4, e, f, a5, y, z, o, p, a6, a7, d, H, a8 int32
	var a9, I, ba, bb, A, J, bV, bW, bX, K, bc, bd, L, be, bf, bg int32
	var B int32
	var bY int64
	_, _ = bn, bX
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bY = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	ac = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 56509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+106803, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bg = m.G1
	Fn10050(m, bg+56482, 885, bg+1036)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29060
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+106803, b+32)
	a = m.M
	goto e
B:
	A = q + 2
	goto c
C:
	A = q + 3
	goto c
h:
	bv = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv != u {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
E:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	g = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483647), h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	v = 896
	if g == 0 {
		e = h
		f = v
		goto a
	}
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[196])))
	W = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[197])))
	bz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, by, W, bz)
	a = m.M
	if w == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		n = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	n = w
r:
	aS = m.Env.PySequence_Contains(m, n, g)
	a = m.M
	if aS < 0 {
		x = n
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if aS != 1 {
		goto G
	}
	bS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[198])))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		d = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[198])))
	d = bU
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		B = d
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		B = d
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		B = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = d
	goto g
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		V = l2
		goto H
	}
	T = l2
	U = b + 72 + l2<<2
	ai = ah
I:
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if bq == 0 {
		A = T
		goto c
	}
	aj = T + 1
	ak = ai + -1
	if ak != 0 {
		T = aj
		U = U + 4
		ai = ak
		goto I
	}
	V = aj
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 72 + V<<2
J:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if br == 0 {
		A = q
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bs != 0 {
		goto K
	}
	A = q + 1
	goto c
y:
	S = 0
	bo = m.G1
	bp = Fn10151(m, l3, ac, b+56, S, b+72, l2, C, bo+56509, S)
	a = m.M
	if bp < S {
		goto e
	}
	goto v
o:
	if l2 != 2 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto h
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bj = m.G1
	bk = Fn10151(m, l3, ac, b+56, P, b+72, l2, C, bj+56509, P)
	a = m.M
	if bk < P {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto p
K:
	bt = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bt == 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bu == 0 {
		goto C
	}
	al = q + 4
	if al != 2 {
		q = al
		r = r + 16
		goto J
	}
	goto h
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		d = p
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		d = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = p
	goto b
i:
	if y == 0 {
		d = z
		goto b
	}
	o = y
	p = z
	goto d
a:
	a5 = m.G1
	Fn10050(m, a5+56482, f, a5+1036)
	a = m.M
	y = e
	z = 0
	goto i
G:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		d = a2
		goto b
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	d = a4
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if x == 0 {
		e = h
		f = v
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		e = h
		f = v
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		e = h
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = h
	f = v
	goto a
x:
	x = 0
	goto s
D:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[199])))
	bF = m.Env.PyObject_HasAttrWithError(m, u, bE)
	a = m.M
	switch bF + 1 {
	case 0:
		e = 0
		f = 901
		goto a
	case 1:
		goto P
	default:
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		d = at
		goto b
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	d = av
	goto b
F:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Q
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	as = Fn10053(m, W)
	a = m.M
	if as != 0 {
		n = as
		goto r
	}
	goto x
P:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)+92))
	X = bG
R:
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	if j == 0 {
		goto S
	}
	bH = m.G5
	if j != bH {
		goto T
	}
S:
	aw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aw != 0 {
		X = aw
		goto R
	}
	Y = 0
	E = Y
	k = Y
	l = Y
U:
	c = m.Env.PyMemoryView_FromObject(m, u)
	a = m.M
	if c != 0 {
		goto V
	}
	aI = 907
W:
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn10048(m, i, bO)
	a = m.M
	if bP == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aJ
	if G == aJ {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	Fn10049(m, i, k, E, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&16 == 0 {
		goto Y
	}
	aM = 913
	aN = m.Env.PyObject_Size(m, u)
	a = m.M
	if aN == -1 {
		e = c
		f = aM
		goto a
	}
	aO = m.Env.PyLong_FromSsize_t(m, aN)
	a = m.M
	if aO != 0 {
		y = c
		z = aO
		goto i
	}
	e = c
	f = aM
	goto a
T:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
aa:
	bI = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	E = j
	k = Z
	l = bI
	goto U
V:
	bJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[200])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aA == 0 {
		goto ab
	}
	bL = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	t = bL
ac:
	if t != 0 {
		goto ad
	}
	aI = 908
	goto W
ab:
	bM = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	t = bM
	goto ac
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	if F == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		o = c
		p = t
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		o = c
		p = t
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		o = c
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = c
	p = t
	goto d
X:
	Fn10049(m, i, k, E, l)
	a = m.M
	e = c
	f = aI
	goto a
Y:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		y = c
		z = aP
		goto i
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	y = c
	z = aR
	goto i
}
func Fn10435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, be, b, bf, G, H, ac, bg, bh, h, z, bi, bj, bk, A, ad int32
	var c, I, ae, af, bl, ag, B, bm, bn, bo, ah, ai, bp, J, C, K int32
	var d, aj, bq, ak, br, bs, bt, bu, p, L, al, am, bv, an, bw, bx int32
	var by, bz, bA, ao, bB, ap, bC, q, aq, bD, ar, r, as, at, e, au int32
	var bE, av, bF, bG, bH, bI, s, N, aw, ax, bJ, ay, bK, bL, bM, bN int32
	var bO, az, bP, aA, bQ, t, aB, bR, aC, u, aD, aE, aF, aG, aH, aI int32
	var bS, bT, bU, bV, bW, O, bX, bY, D, aJ, aK, aL, bZ, P, b0, v int32
	var aM, aN, b1, b2, b3, aO, f, aP, b4, Q, b5, w, aQ, aR, b6, b7 int32
	var b8, aS, i, b9, ca, R, S, aT, aU, aV, aW, j, x, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, T, U, V, W, a7, k, l, n, o int32
	var a8, a9, X, cb, Y, Z, E, aa, ba, g, F, bb, bc, bd, y int32
	var cc int64
	_, _, _ = bk, bo, bW
	ab = 0
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bf = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	if l3 == ab {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 63027
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 107423
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, B+106803, b+16)
	a = m.M
a:
	bd = m.G1
	Fn10331(m, bd+63014, 205, bd+2132)
	a = m.M
	y = 0
d:
	m.G0 = b + 96
	return y
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		y = g
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		y = g
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		y = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = g
	goto d
o:
	if 1073741823 < Z {
		g = E
		goto c
	}
	ba = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba
	if ba != 0 {
		g = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	g = E
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = Y
	E = c
	aa = c
	goto o
q:
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = cb
	E = a9
	aa = X
	goto o
b:
	Fn10305(m, k)
	a = m.M
	Fn10305(m, n)
	a = m.M
	a8 = m.G1
	Fn10331(m, a8+63014, o, a8+2132)
	a = m.M
	a9 = 0
	X = l
	goto q
i:
	a7 = 0
	k = a7
	l = c
	n = a7
	o = W
	goto b
E:
	C = 210
	K = 0
	d = Fn10429(m, c, K, K)
	a = m.M
	if d != 0 {
		goto F
	}
	k = 0
	l = c
	n = K
	o = C
	goto b
r:
	if J <= 1073741823 {
		goto G
	}
	g = c
	goto c
H:
	if 1 < ag {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bp
	goto r
I:
	if h == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		af = I
		goto J
	}
	ae = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
J:
	bl = m.G5
	if c == bl {
		J = af
		goto r
	}
	ag = m.Env.PyObject_Size(m, c)
	a = m.M
	if ag != -1 {
		goto H
	}
	W = 208
	goto i
m:
	if l2 != 1 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	c = A
	goto j
n:
	bg = m.G1
	bh = Fn10423(m, l3, l1+l2<<2, b+80, b+76, l2, G, bg+63027)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto j
	}
	if h != 0 {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 63027
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 107423
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+106803, b+48)
	a = m.M
	goto a
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto n
G:
	Y = J + 1
	goto p
F:
	aj = 0
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[202])))
	if d == ak {
		r = aj
		goto e
	}
	br = m.G5
	if d != br {
		goto M
	}
	r = 1
e:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if r != 0 {
		goto N
	}
	e = Fn10429(m, c, -1, 1)
	a = m.M
	if e == 0 {
		W = C
		goto i
	}
	au = 0
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[202])))
	if e == av {
		u = au
		goto f
	}
	bF = m.G5
	if e != bF {
		goto O
	}
	u = 1
f:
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
	if u == 0 {
		goto P
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Q
	}
	g = c
	goto c
M:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G33
	if bs != bt {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu != 1 {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = p & 32
	al = int32(uint32(p)>>2) & 7
	if al == 1 {
		goto T
	}
	if al != 2 {
		goto U
	}
	if L == 0 {
		goto V
	}
	if p&64 != 0 {
		goto W
	}
	am = 28
X:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d+am))))
	q = bv
g:
	if q == 34 {
		r = aj
		goto e
	}
S:
	r = 1
	goto e
R:
	aq = 0
	bD = m.Env.PyObject_RichCompare(m, d, ak, int32(3))
	a = m.M
	ar = Fn10436(m, bD)
	a = m.M
	if ar < aq {
		k = d
		l = c
		n = aq
		o = C
		goto b
	}
	r = ar
	goto e
U:
	if L == 0 {
		goto Y
	}
	if p&64 != 0 {
		goto Z
	}
	ao = 28
aa:
	ap = d + ao
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = bC
	goto g
V:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	q = bA
	goto g
T:
	if L == 0 {
		goto ac
	}
	if p&64 != 0 {
		goto ad
	}
	an = 28
ae:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+an))))
	q = bw
	goto g
W:
	am = 20
	goto X
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	q = by
	goto g
ad:
	an = 20
	goto ae
Y:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = bB
	goto ab
Z:
	ao = 20
	goto aa
P:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aH == 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI != 0 {
		goto ag
	}
af:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = m.G1
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+71830, b)
	a = m.M
	W = 217
	goto i
O:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G33
	if bG != bH {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI != 1 {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = s & 32
	aw = int32(uint32(s)>>2) & 7
	if aw == 1 {
		goto aj
	}
	if aw != 2 {
		goto ak
	}
	if N == 0 {
		goto al
	}
	if s&64 != 0 {
		goto am
	}
	ax = 28
an:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+ax))))
	t = bJ
h:
	if t == 34 {
		u = au
		goto f
	}
ai:
	u = 1
	goto f
ah:
	aB = 0
	bR = m.Env.PyObject_RichCompare(m, e, av, int32(3))
	a = m.M
	aC = Fn10436(m, bR)
	a = m.M
	if aC < aB {
		k = e
		l = c
		n = aB
		o = C
		goto b
	}
	u = aC
	goto f
ak:
	if N == 0 {
		goto ao
	}
	if s&64 != 0 {
		goto ap
	}
	az = 28
aq:
	aA = e + az
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = bQ
	goto h
al:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	t = bO
	goto h
aj:
	if N == 0 {
		goto as
	}
	if s&64 != 0 {
		goto at
	}
	ay = 28
au:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	t = bK
	goto h
am:
	ax = 20
	goto an
as:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	t = bM
	goto h
at:
	ay = 20
	goto au
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aA = bP
	goto ar
ap:
	az = 20
	goto aq
Q:
	Y = aF + 1
	goto p
ag:
	O = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[203])))
	D = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	if D == 0 {
		k = O
		l = c
		n = 0
		o = 217
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aL = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[204])))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[205])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, P, b0)
	a = m.M
	if v == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	f = v
v:
	aP = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[204])))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[206])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Q, b5)
	a = m.M
	if w == 0 {
		goto aw
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		i = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	i = w
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = m.G32
	if b9 == ca {
		goto ax
	}
	j = 0
	x = f
	aX = b + 84
	aY = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aZ = Fn10323(m, x, aX, aY)
	a = m.M
	if j == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aZ == 0 {
		goto az
	}
	a9 = aZ
	X = D
	goto q
l:
	k = T
	l = D
	n = U
	o = V
	goto b
z:
	T = O
	U = 0
	V = 223
	goto l
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto aA
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aN, b2)
	a = m.M
	if b3 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aO = Fn10324(m, P)
	a = m.M
	if aO == 0 {
		goto z
	}
	f = aO
	goto v
A:
	T = O
	U = f
	V = 223
	goto l
aw:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aB
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aR, b7)
	a = m.M
	if b8 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aS = Fn10324(m, Q)
	a = m.M
	if aS == 0 {
		goto A
	}
	i = aS
	goto w
ax:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
aD:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	j = S
	x = R
	aX = b + 80
	aY = 3
	goto ay
az:
	a6 = 0
	T = a6
	U = a6
	V = 223
	goto l
}
func Fn10471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, H, I, U, J, V, bd, be, W, bf, X, bg, Y int32
	var K, bh, z, bi, bj, bk, A, Z, aa, B, ab, L, N, ac, bl, ad int32
	var bm, ae, C, af, p, bn, O, bo, t, ag, q, bp, ah, ai, aj, bq int32
	var br, bs, D, ak, al, am, an, bt, bu, bv, ao, e, bw, ap, bx, aq int32
	var by, bz, c, u, ar, as, at, bA, P, bB, v, au, av, bC, bD, bE int32
	var aw, f, bF, ax, bG, ay, bH, bI, k, az, aA, bJ, bK, g, aB, aC int32
	var bL, bM, Q, R, aD, aE, aF, aG, h, d, aH, aI, S, bN, bO, l int32
	var aJ, E, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bP, bQ, aV int32
	var aW, aX, aY, aZ, j, n, o, a0, a1, w, r, s, a2, a3, a4, a5 int32
	var i, a6, x, F, a7, a8, G, a9, ba, y int32
	var bR int64
	_, _, _ = bk, bp, bs
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	if l3 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 7349
	bp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ah = q + 7696
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto I
	}
	ai = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto K
	}
	aj = q + 29060
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, q+106803, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	am = m.G1
	Fn10331(m, am+7295, 412, am+2132)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		y = x
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		y = x
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		y = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = x
	goto d
a:
	a6 = m.G1
	Fn10331(m, a6+7295, i, a6+2132)
	a = m.M
	x = 0
	goto n
i:
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[210])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aq == 0 {
		goto M
	}
	by = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	c = by
N:
	u = 413
	if c != 0 {
		goto O
	}
	j = e
	n = 0
	o = u
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if n == 0 {
		i = o
		goto a
	}
	w = n
	r = 0
	s = o
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if r == 0 {
		i = s
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		i = s
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = s
	goto a
P:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto r
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, an, bu)
	a = m.M
	if bv != 0 {
		goto Q
	}
	i = 413
	goto a
e:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[209])))
	bo = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bn, O, bo)
	a = m.M
	if t == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		e = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
	e = t
	goto i
k:
	switch l2 + -1 {
	case 0:
		L = 0
		goto s
	case 1:
		goto R
	default:
		goto F
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
l:
	bd = m.G1
	be = Fn10423(m, l3, l1+l2<<2, b+64, b+56, l2, H, bd+7349)
	a = m.M
	if be < 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W != 0 {
		K = W
		goto S
	}
	bf = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < X {
		goto T
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	K = Y
S:
	if l2 != 0 {
		C = K
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh != 0 {
		C = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 7349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107423
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+106803, b+32)
	a = m.M
	goto f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	goto l
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto m
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		C = L
		goto e
	}
	bl = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ad {
		goto X
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	C = ae
	goto e
R:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	L = B
	goto s
G:
	ah = q + 8377
	goto H
I:
	ai = 1
	goto J
K:
	aj = q + 107423
	goto L
r:
	ao = Fn10324(m, O)
	a = m.M
	if ao != 0 {
		e = ao
		goto i
	}
	i = 413
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bz = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	c = bz
	goto N
t:
	w = c
	r = 0
	s = 415
	goto p
O:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	at = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[204])))
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[209])))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bA, P, bB)
	a = m.M
	if v == 0 {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	f = v
v:
	bF = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[211])))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ay == 0 {
		goto aa
	}
	bH = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	k = bH
ab:
	if k != 0 {
		goto ac
	}
	j = f
	n = c
	o = 415
	goto b
Z:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ad
	}
	bC = m.G20
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, av, bD)
	a = m.M
	if bE == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aw = Fn10324(m, P)
	a = m.M
	if aw == 0 {
		goto t
	}
	f = aw
	goto v
aa:
	bI = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	k = bI
	goto ab
ac:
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
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[212])))
	g = m.Env.PyNumber_Add(m, k, bK)
	a = m.M
	if g == 0 {
		w = c
		r = k
		s = 415
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G32
	if bL == bM {
		goto ae
	}
	h = c
	d = 0
	aH = b + 64 | 4
	aI = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	S = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
	if l == 0 {
		goto ag
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
ah:
	E = m.Env.PyObject_Vectorcall(m, h, aH, aI, l)
	a = m.M
	if d == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if E != 0 {
		goto ai
	}
	i = 413
	goto a
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE + 1
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	h = Q
	d = R
	aH = b + 64
	aI = 2
	goto af
ag:
	if d == 0 {
		j = g
		n = h
		o = u
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		j = g
		n = h
		o = u
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		j = g
		n = h
		o = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	n = h
	o = u
	goto b
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aV = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if aV != 0 {
		x = aV
		goto n
	}
	i = 418
	goto a
}
func Fn10973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bl, b, bm, G, H, Y, I, bn, bo, o, z, bp, bq, br, A int32
	var Z, h, bs, aa, bt, ab, bu, B, bv, bw, bx, ac, ad, by, d, ae int32
	var bz, af, bA, ag, bB, bC, s, bD, bE, c, ah, ai, aj, ak, al, am int32
	var bF, bG, bH, bI, an, ao, J, ap, aq, ar, as, bJ, at, bK, au, bL int32
	var bM, t, av, bN, bO, bP, bQ, w, aw, ax, ay, K, az, aA, aB, aC int32
	var bR, L, bS, x, aD, aE, bT, bU, bV, aF, i, aG, N, bW, bX, e int32
	var aH, aI, aJ, bY, aK, bZ, b0, b1, b2, C, aL, aM, aN, b3, D, aO int32
	var aP, aQ, f, b4, aR, b5, aS, b6, b7, aT, b8, aU, b9, ca, aV, E int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, cb, k, l, a4, a5, a6, O, P int32
	var Q, R, a7, S, T, U, a8, V, a9, p, q, r, ba, bb, bc, bd int32
	var be, j, g, bf, W, u, v, bg, bh, n, F, bi, bj, bk, y int32
	var cc int64
	_, _ = br, bx
	X = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	bm = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	if l3 == X {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto b
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 58125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107423
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+106803, b)
	a = m.M
b:
	bk = m.G1
	Fn10762(m, bk+58013, 239, bk+3421)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
m:
	if d == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
E:
	bz = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[219])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ag == 0 {
		goto F
	}
	bB = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, h, af)
	a = m.M
	s = bB
G:
	if s == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if c == 0 {
		goto h
	}
	bF = m.G26
	if c == bF {
		goto q
	}
	bG = m.G14
	if c == bG {
		goto q
	}
	bH = m.G5
	if c != bH {
		goto I
	}
q:
	bI = m.G26
	as = base.B2i32(c == bI)
J:
	if as != 0 {
		goto K
	}
	bJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[219])))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if au == 0 {
		goto L
	}
	bL = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	t = bL
M:
	if t != 0 {
		goto N
	}
	j = 247
	g = c
a:
	bf = m.G1
	Fn10762(m, bf+58013, j, bf+3421)
	a = m.M
	W = 0
	if g == W {
		n = W
		goto f
	}
	u = g
	v = W
i:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		n = v
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		n = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = v
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		y = n
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		y = n
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		y = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = n
	goto e
O:
	by = m.Env.PyObject_GetAttr(m, h, aa)
	a = m.M
	d = by
	goto m
P:
	if o == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	bs = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[218])))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ab == 0 {
		goto O
	}
	bu = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, h, aa)
	a = m.M
	d = bu
	goto m
k:
	if l2 != 1 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	h = A
	goto j
l:
	I = 0
	bn = m.G1
	bo = Fn10951(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, bn+58125, I)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo < I {
		goto P
	}
	if l2 != 0 {
		h = o
		goto j
	}
	if o != 0 {
		h = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 58125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107423
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+106803, b+32)
	a = m.M
	goto b
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto l
r:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	j = bc
	g = bd
	goto a
g:
	if r == 0 {
		j = p
		g = q
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		j = p
		g = q
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		j = p
		g = q
		goto a
	}
	bc = p
	bd = q
	be = r
	goto r
s:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a9
	if a9 != 0 {
		p = S
		q = T
		r = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = S
	q = T
	r = V
	goto g
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a7 {
		p = O
		q = P
		r = R
		goto g
	}
	S = O
	T = P
	U = Q
	a8 = a7
	V = R
	goto s
h:
	ar = m.G1
	Fn10762(m, ar+58013, 241, ar+3421)
	a = m.M
	n = 0
	goto f
F:
	bC = m.Env.PyObject_GetAttr(m, h, af)
	a = m.M
	s = bC
	goto G
H:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto h
	}
	J = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J == 0 {
		goto S
	}
	ap = 0
	S = 241
	T = ap
	U = d
	a8 = J
	V = ap
	goto s
I:
	an = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= an {
		as = an
		goto J
	}
	j = 242
	g = c
	goto a
S:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aq = 0
	O = 241
	P = aq
	Q = d
	R = aq
	goto t
K:
	aC = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[221])))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[222])))
	bS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bR, L, bS)
	a = m.M
	if x == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		i = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	i = x
u:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
U:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483647), N)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aJ = 0
	if e == aJ {
		k = N
		l = aJ
		goto c
	}
	bY = m.G1
	aK = m.G5
	bZ = m.G16
	if e != aK {
		goto V
	}
	a0 = aK
	a1 = bY + 67586
	a2 = 0
	a3 = bZ
W:
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, cb, a1)
	a = m.M
	k = a0
	l = a2
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a6 = 249
	if k == 0 {
		p = a6
		q = c
		r = l
		goto g
	}
	O = a6
	P = c
	Q = k
	R = l
	goto t
L:
	bM = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	t = bM
	goto M
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	bP = m.G34
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	w = Fn10754(m, bQ, b+68, -2147483646, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ay = 243
	if w == 0 {
		j = ay
		g = c
		goto a
	}
	K = 0
	Fn10796(m, w, K, K, K)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		j = ay
		g = c
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	aB = 243
	if aA == 0 {
		bc = aB
		bd = c
		be = w
		goto r
	}
	j = aB
	g = c
	goto a
T:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto y
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aE, bU)
	a = m.M
	if bV != 0 {
		goto X
	}
	j = 249
	g = c
	goto a
y:
	aF = Fn10769(m, L)
	a = m.M
	if aF != 0 {
		i = aF
		goto u
	}
	j = 249
	g = c
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b1 = m.G9
	if b0 != b1 {
		goto Y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b2 != 1 {
		goto Z
	}
	f = e
d:
	b4 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[225])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if aS == 0 {
		goto aa
	}
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+14034)
	a = m.M
	if b7 == 0 {
		goto ab
	}
	k = 0
	l = f
	goto c
z:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aQ
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	b3 = m.G9
	D = Fn10754(m, b3, b+68, -2147483647, aN)
	a = m.M
	if D != 0 {
		goto ac
	}
	k = e
	l = 0
	goto c
Z:
	C = m.Env.PyDict_Copy(m, e)
	a = m.M
	if C == 0 {
		k = e
		l = 0
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		f = C
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM == 0 {
		aQ = C
		goto z
	}
	f = C
	goto d
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		f = D
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		f = D
		goto d
	}
	aQ = D
	goto z
A:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		u = c
		v = E
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		u = c
		v = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = c
	v = E
	goto i
aa:
	aV = m.Env.PyObject_Call(m, i, aR, f)
	a = m.M
	if aV != 0 {
		E = aV
		goto A
	}
	k = 0
	l = f
	goto c
ab:
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, i, aR, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT != 0 {
		E = aT
		goto A
	}
	b8 = m.G1
	aU = 0
	b9 = m.G24
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca != 0 {
		k = aU
		l = f
		goto c
	}
	a0 = aU
	a1 = b8 + 53319
	a2 = f
	a3 = b9
	goto W
}
func Fn10976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, b, c, av, aw, I, ax, ay, az, J, i, K, aA, aB, aC, L int32
	var N, O, d, z, g, A, P, h, f, j, aD, aE, aF, aG, aH, Q int32
	var B, R, S, aI, T, aJ, aK, C, U, aL, aM, aN, D, V, W, aO int32
	var X, Y, Z, aa, q, r, o, k, s, p, ab, ac, ad, ae, af, ag int32
	var E, t, ah, ai, u, aj, v, ak, al, aP, e, am, aQ, aR, aS, an int32
	var F, aT, aU, aV, ao, aW, aX, G, ap, aq, aY, w, ar, as, l, n int32
	var x, aZ, at, y, H int32
	_, _ = aC, aS
	au = m.G0
	b = au - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto p
	case 1:
		goto q
	default:
		H = 0
	}
i:
	m.G0 = b + 32
	return H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10773(m, l0)
	a = m.M
	H = y
	goto i
a:
	Fn10719(m, n)
	a = m.M
	Fn10719(m, l)
	a = m.M
	x = 0
	Fn10719(m, x)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == x {
		y = x
		goto b
	}
	at = m.G1
	Fn10963(m)
	a = m.M
	Fn10762(m, at+37159, 276, at+3421)
	a = m.M
	y = x
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if v == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if e != 0 {
		goto r
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 59568
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, am+67870, b+16)
	a = m.M
	l = 0
	n = u
	goto a
c:
	ah = A
	ai = t
	u = d
	aj = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
	t = E
	goto c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		y = ad
		goto b
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	y = af
	goto b
d:
	switch r + 1 {
	case 0:
		l = o
		n = k
		goto a
	case 1:
		p = k
		goto f
	default:
		ah = q
		ai = o
		u = k
		aj = s
		goto j
	}
m:
	q = X
	r = Y
	o = 0
	k = Z
	s = aa
	goto d
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G13
	if T != aJ {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= g {
		p = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	C = *(*int32)(unsafe.Add(a, uint32(d+g<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= U {
		t = C
		goto c
	}
	ag = U
	E = C
	goto k
g:
	aD = m.Env.PyDict_Size(m, f)
	a = m.M
	if h == aD {
		goto u
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+49297)
	a = m.M
	X = h
	Y = -1
	Z = f
	aa = j
	goto m
q:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l2 == z {
		l = z
		n = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P == 0 {
		goto s
	}
	h = A
	f = d
	j = P
	goto g
p:
	aw = m.G5
	if l2 == aw {
		goto v
	}
	I = 0
	if l2 == I {
		goto w
	}
	ax = m.G1
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+38801)
	a = m.M
w:
	l = I
	n = 0
	goto a
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = K + 98613
		aA = m.G43
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, K+10539, b)
		a = m.M
		l = J
		n = 0
		goto a
	}
	L = m.Env.PyDict_Size(m, i)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		h = L
		f = i
		j = 1
		goto g
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = N + O
	h = L
	f = i
	j = O
	goto g
u:
	aH = m.Env.PyDict_Next(m, f, b+20, b+28, b+24)
	a = m.M
	if aH == 0 {
		Q = 0
		q = h
		r = Q
		o = Q
		k = f
		s = j
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		q = h
		r = 1
		o = B
		k = f
		s = j
		goto d
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = R + S
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = h
	r = S
	o = aI
	k = f
	s = j
	goto d
t:
	aL = m.G11
	if T != aL {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM <= g {
		p = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aN+g<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V < 1073741824 {
		ag = V
		E = D
		goto k
	}
	t = D
	goto c
x:
	W = m.Env.PyIter_Next(m, d)
	a = m.M
	if W != 0 {
		t = W
		goto c
	}
	aO = Fn10959(m)
	a = m.M
	X = A
	Y = aO
	Z = d
	aa = 0
	goto m
r:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&16 == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ao == 0 {
		goto n
	}
	aW = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	G = aW
z:
	if G == 0 {
		l = e
		n = u
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	H = G
	goto i
n:
	aX = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	G = aX
	goto z
}
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, Q, aR, s, R, y, S, z, T, A, aS, aT, B, U, C int32
	var V, t, aU, aV, aW, D, aX, aY, W, E, F, X, aZ, Y, Z, G int32
	var i, j, a0, a1, a2, a3, aa, g, ab, f, ac, a4, a5, d, ad, ae int32
	var af, ag, a6, a7, c, ah, ai, l, a8, aj, a9, ba, bb, H, bc, bd int32
	var ak, be, bf, al, bg, u, I, am, an, ao, ap, n, bh, aq, J, K int32
	var L, bi, bj, N, ar, bk, O, bl, bm, as, bn, bo, bp, bq, br, bs int32
	var bt, bu, at, bv, bw, au, bx, by, bz, bA, bB, bC, av, bD, bE, bF int32
	var bG, bH, bI, aw, P, bJ, bK, k, ax, e, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, h, aH, aI, aJ, aK, o, v, bL, bM, bN, w, aL, aM int32
	var x, aN, aO, aP, p int32
	var bO int64
	var bP, bQ, q, r float64
	_, _ = aW, bN
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bO = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto p
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+106803, b)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	aP = m.G1
	Fn10762(m, aP+91585, 301, aP+3421)
	a = m.M
	p = 0
h:
	m.G0 = b + 80
	return p
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+106803, b+32)
	a = m.M
	goto f
A:
	o = i + 2
	goto d
B:
	o = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if d == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
D:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G25
	if l != a8 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G25
	if aj != a9 {
		goto F
	}
	bP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ba = m.G26
	if base.F64_ne(bQ, bP) != 0 {
		goto b
	}
	e = ba
a:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		h = e
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		h = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
k:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		p = h
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		p = h
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		p = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = h
	goto h
v:
	W = (2 - l2) & 3
	if W == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 72 + l2<<2
	X = W
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aZ == 0 {
		o = E
		goto d
	}
	Y = E + 1
	Z = X + -1
	if Z != 0 {
		E = Y
		F = F + 4
		X = Z
		goto H
	}
	G = Y
G:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = G
	j = b + 72 + G<<2
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0 == 0 {
		o = i
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a1 != 0 {
		goto J
	}
	o = i + 1
	goto d
x:
	D = 0
	aX = m.G1
	aY = Fn10951(m, l3, R, b+56, D, b+72, l2, s, aX+92067, D)
	a = m.M
	if aY < D {
		goto f
	}
	goto v
o:
	if l2 != 2 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aS = m.G1
	aT = Fn10951(m, l3, R, b+56, A, b+72, l2, s, aS+92067, A)
	a = m.M
	if aT < A {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto p
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a2 == 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a3 == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto I
	}
	goto i
e:
	aG = m.G1
	Fn10762(m, aG+91585, 302, aG+3421)
	a = m.M
	h = 0
	goto k
s:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
l:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
	e = k
	goto a
m:
	bK = m.G14
	k = bK
	goto l
n:
	bJ = m.G26
	if P == 0 {
		k = bJ
		goto l
	}
	goto m
c:
	aw = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aw == 0 {
		goto s
	}
	e = aw
	goto a
O:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = bH - bI
	goto n
P:
	bo = m.G33
	if l != bo {
		goto Q
	}
	bp = m.G26
	if d == c {
		e = bp
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G33
	if bq != br {
		goto c
	}
	bs = m.G14
	bt = m.G26
	bu = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bu != 0 {
		goto R
	}
	at = bs
S:
	e = at
	goto a
b:
	bn = m.G14
	e = bn
	goto a
E:
	be = m.G27
	if l != be {
		goto P
	}
	bf = m.G26
	if d == c {
		e = bf
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G27
	if al != bg {
		goto T
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != I {
		goto U
	}
	n = int32(uint32(u) >> 3)
V:
	bh = m.G26
	if n == 0 {
		k = bh
		goto l
	}
	if n == 1 {
		goto O
	}
	aq = n<<2 + 8
	J = d + aq
	K = n
	L = c + aq
W:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bi - bj
	if uint32(K) < 2 {
		P = N
		goto n
	}
	ar = -4
	if N == 0 {
		J = J + ar
		K = K + -1
		L = L + ar
		goto W
	}
	P = N
	goto n
F:
	bb = m.G27
	if aj != bb {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(H) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = m.G26
	if base.F64_ne(q, base.F64_convert_i32_s(bc*(1-H&3))) != 0 {
		goto b
	}
	e = bd
	goto a
X:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto b
	}
	ak = H & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto Y
	}
	if 1 < uint32(ak) {
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Y:
	if ak == 0 {
		goto b
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bk = m.G25
	if al != bk {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto Z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = m.G26
	if base.F64_ne(r, base.F64_convert_i32_s(bl*(1-O&3))) != 0 {
		goto b
	}
	e = bm
	goto a
U:
	am = 3
	an = u & am
	if an != I&am {
		goto m
	}
	ao = 3
	ap = int32(uint32(u) >> (uint(ao) % 32))
	if base.B2i32(ap-int32(uint32(I)>>(uint(ao)%32)) != 0)&base.B2i32(an != 1) != 0 {
		goto m
	}
	n = ap
	goto V
Z:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	as = O & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	if 1 < uint32(as) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aa:
	if as == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Q:
	bv = m.G42
	if l != bv {
		goto ab
	}
	bw = m.G26
	if d == c {
		e = bw
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G42
	if au != bx {
		goto ac
	}
	by = Fn10988(m, d, c)
	a = m.M
	e = by
	goto a
R:
	at = bt
	goto S
ab:
	bB = m.G38
	if l != bB {
		goto c
	}
	bC = m.G26
	if d == c {
		e = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G38
	if av != bD {
		goto ad
	}
	bE = Fn10990(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bz = m.G38
	if au != bz {
		goto c
	}
	bA = Fn10989(m, d, c)
	a = m.M
	e = bA
	goto a
ad:
	bF = m.G42
	if av != bF {
		goto c
	}
	bG = Fn10991(m, d, c)
	a = m.M
	e = bG
	goto a
}
func Fn11751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, O, aP, s, P, y, Q, z, R, aQ, aR, A, S, B, T int32
	var t, aS, aT, aU, aV, aW, U, C, D, V, aX, W, X, E, i, j int32
	var aY, aZ, a0, a1, Y, g, Z, f, aa, a2, a3, d, ab, ac, ad, ae int32
	var a4, a5, c, af, ag, l, a6, ah, a7, a8, a9, F, ba, bb, ai, bc int32
	var bd, aj, be, u, G, ak, al, am, an, n, bf, ao, H, I, J, bg int32
	var bh, K, ap, bi, L, bj, bk, aq, bl, bm, bn, bo, bp, bq, br, bs int32
	var ar, bt, bu, as, bv, bw, bx, by, bz, bA, at, bB, bC, bD, bE, bF int32
	var bG, au, N, bH, bI, k, av, e, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, h, aF, aG, aH, aI, o, v, bJ, bK, bL, w, aJ, aK, x, aL int32
	var aM, aN, p int32
	var bM int64
	var bN, bO, q, r float64
	_, _ = aU, bL
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bM = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	if l3 == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto o
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto p
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+106803, b)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	aN = m.G1
	Fn11697(m, aN+91939, 73, aN+934)
	a = m.M
	p = 0
h:
	m.G0 = b + 80
	return p
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, v+106803, b+32)
	a = m.M
	goto f
A:
	o = i + 2
	goto d
B:
	o = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if d == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
D:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G25
	if l != a6 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G25
	if ah != a7 {
		goto F
	}
	bN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a8 = m.G26
	if base.F64_ne(bO, bN) != 0 {
		goto b
	}
	e = a8
a:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		h = e
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		h = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
k:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		p = h
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		p = h
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		p = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = h
	goto h
v:
	U = (2 - l2) & 3
	if U == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	V = U
H:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == 0 {
		o = C
		goto d
	}
	W = C + 1
	X = V + -1
	if X != 0 {
		C = W
		D = D + 4
		V = X
		goto H
	}
	E = W
G:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = E
	j = b + 72 + E<<2
I:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if aY == 0 {
		o = i
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aZ != 0 {
		goto J
	}
	o = i + 1
	goto d
x:
	aV = m.G1
	aW = Fn11737(m, l3, P, b+56, b+72, l2, s, aV+92067)
	a = m.M
	if aW < 0 {
		goto f
	}
	goto v
o:
	if l2 != 2 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aQ = m.G1
	aR = Fn11737(m, l3, P, b+56, b+72, l2, s, aQ+92067)
	a = m.M
	if aR < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto p
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a0 == 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a1 == 0 {
		goto B
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto i
e:
	aE = m.G1
	Fn11697(m, aE+91939, 74, aE+934)
	a = m.M
	h = 0
	goto k
s:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
l:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	e = k
	goto a
m:
	bI = m.G14
	k = bI
	goto l
n:
	bH = m.G26
	if N == 0 {
		k = bH
		goto l
	}
	goto m
c:
	au = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if au == 0 {
		goto s
	}
	e = au
	goto a
O:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bF - bG
	goto n
P:
	bm = m.G33
	if l != bm {
		goto Q
	}
	bn = m.G26
	if d == c {
		e = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G33
	if bo != bp {
		goto c
	}
	bq = m.G14
	br = m.G26
	bs = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bs != 0 {
		goto R
	}
	ar = bq
S:
	e = ar
	goto a
b:
	bl = m.G14
	e = bl
	goto a
E:
	bc = m.G27
	if l != bc {
		goto P
	}
	bd = m.G26
	if d == c {
		e = bd
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G27
	if aj != be {
		goto T
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != G {
		goto U
	}
	n = int32(uint32(u) >> 3)
V:
	bf = m.G26
	if n == 0 {
		k = bf
		goto l
	}
	if n == 1 {
		goto O
	}
	ao = n<<2 + 8
	H = d + ao
	I = n
	J = c + ao
W:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bg - bh
	if uint32(I) < 2 {
		N = K
		goto n
	}
	ap = -4
	if K == 0 {
		H = H + ap
		I = I + -1
		J = J + ap
		goto W
	}
	N = K
	goto n
F:
	a9 = m.G27
	if ah != a9 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(F) {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = m.G26
	if base.F64_ne(q, base.F64_convert_i32_s(ba*(1-F&3))) != 0 {
		goto b
	}
	e = bb
	goto a
X:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto b
	}
	ai = F & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto Y
	}
	if 1 < uint32(ai) {
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Y:
	if ai == 0 {
		goto b
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bi = m.G25
	if aj != bi {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(L) {
		goto Z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = m.G26
	if base.F64_ne(r, base.F64_convert_i32_s(bj*(1-L&3))) != 0 {
		goto b
	}
	e = bk
	goto a
U:
	ak = 3
	al = u & ak
	if al != G&ak {
		goto m
	}
	am = 3
	an = int32(uint32(u) >> (uint(am) % 32))
	if base.B2i32(an-int32(uint32(G)>>(uint(am)%32)) != 0)&base.B2i32(al != 1) != 0 {
		goto m
	}
	n = an
	goto V
Z:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	aq = L & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	if 1 < uint32(aq) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aa:
	if aq == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Q:
	bt = m.G42
	if l != bt {
		goto ab
	}
	bu = m.G26
	if d == c {
		e = bu
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G42
	if as != bv {
		goto ac
	}
	bw = Fn11752(m, d, c)
	a = m.M
	e = bw
	goto a
R:
	ar = br
	goto S
ab:
	bz = m.G38
	if l != bz {
		goto c
	}
	bA = m.G26
	if d == c {
		e = bA
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G38
	if at != bB {
		goto ad
	}
	bC = Fn11754(m, d, c)
	a = m.M
	e = bC
	goto a
ac:
	bx = m.G38
	if as != bx {
		goto c
	}
	by = Fn11753(m, d, c)
	a = m.M
	e = by
	goto a
ad:
	bD = m.G42
	if at != bD {
		goto c
	}
	bE = Fn11755(m, d, c)
	a = m.M
	e = bE
	goto a
}
func Fn11756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, s, P, y, Q, z, R, aU, aV, A, S, B, T int32
	var t, aW, aX, aY, aZ, a0, U, C, D, V, a1, W, X, E, j, k int32
	var a2, a3, a4, a5, Y, g, Z, f, aa, a6, a7, d, ab, ac, ad, ae int32
	var a8, a9, c, af, ag, l, ba, ah, bb, bc, bd, F, be, bf, bg, ai int32
	var aj, ak, bh, al, bi, u, G, bj, am, an, bk, ao, ap, n, aq, H int32
	var I, J, bl, bm, K, ar, bn, L, bo, bp, bq, as, at, au, br, bs int32
	var bt, bu, bv, bw, av, bx, aw, by, bz, bA, bB, bC, ax, bD, bE, bF int32
	var bG, bH, bI, ay, bJ, N, bK, bL, h, az, e, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, i, aJ, aK, aL, aM, o, v, bM, bN, bO, w, aN int32
	var aO, x, aP, aQ, aR, p int32
	var bP int64
	var bQ, bR, q, r float64
	_, _ = aY, bO
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 95675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+106803, b)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	aR = m.G1
	Fn11697(m, aR+95639, 76, aR+934)
	a = m.M
	p = 0
h:
	m.G0 = b + 80
	return p
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 95675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106803, b+32)
	a = m.M
	goto f
A:
	o = j + 2
	goto d
B:
	o = j + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
D:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G25
	if l != ba {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G25
	if ah != bb {
		goto F
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bc = m.G26
	if base.F64_eq(bR, bQ) != 0 {
		goto c
	}
	e = bc
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		i = e
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if f == 0 {
		p = i
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		p = i
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		p = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = i
	goto h
u:
	U = (2 - l2) & 3
	if U == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	V = U
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a1 == 0 {
		o = C
		goto d
	}
	W = C + 1
	X = V + -1
	if X != 0 {
		C = W
		D = D + 4
		V = X
		goto H
	}
	E = W
G:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = E
	k = b + 72 + E<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2 == 0 {
		o = j
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a3 != 0 {
		goto J
	}
	o = j + 1
	goto d
x:
	aZ = m.G1
	a0 = Fn11737(m, l3, P, b+56, b+72, l2, s, aZ+95675)
	a = m.M
	if a0 < 0 {
		goto f
	}
	goto u
n:
	if l2 != 2 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aU = m.G1
	aV = Fn11737(m, l3, P, b+56, b+72, l2, s, aU+95675)
	a = m.M
	if aV < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto u
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto o
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a5 == 0 {
		goto B
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto I
	}
	goto i
e:
	aI = m.G1
	Fn11697(m, aI+95639, 77, aI+934)
	a = m.M
	i = 0
	goto l
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
j:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
w:
	bL = m.G14
	h = bL
	goto j
m:
	bK = m.G26
	if N != 0 {
		h = bK
		goto j
	}
	goto w
c:
	bJ = m.G14
	e = bJ
	goto a
b:
	ay = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if ay == 0 {
		goto r
	}
	e = ay
	goto a
E:
	bh = m.G27
	if l != bh {
		goto O
	}
	if d == c {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G27
	if al != bi {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != G {
		goto Q
	}
	n = int32(uint32(u) >> 3)
R:
	if n == 0 {
		goto w
	}
	if n == 1 {
		goto S
	}
	aq = n<<2 + 8
	H = d + aq
	I = n
	J = c + aq
T:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bl - bm
	if uint32(I) < 2 {
		N = K
		goto m
	}
	ar = -4
	if K == 0 {
		H = H + ar
		I = I + -1
		J = J + ar
		goto T
	}
	N = K
	goto m
F:
	bd = m.G27
	if ah != bd {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(F) {
		goto U
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = m.G26
	if base.F64_eq(q, base.F64_convert_i32_s(be*(1-F&3))) != 0 {
		goto c
	}
	e = bf
	goto a
U:
	bg = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		e = bg
		goto a
	}
	ai = F & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto V
	}
	aj = m.G26
	if 1 < uint32(ai) {
		e = aj
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = aj
	goto a
V:
	ak = m.G26
	if ai == 0 {
		e = ak
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = ak
	goto a
S:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bH - bI
	goto m
O:
	br = m.G33
	if l != br {
		goto W
	}
	if d == c {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G33
	if bs != bt {
		goto b
	}
	bu = m.G26
	bv = m.G14
	bw = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bw != 0 {
		goto X
	}
	av = bu
Y:
	e = av
	goto a
P:
	bn = m.G25
	if al != bn {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(L) {
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = m.G26
	if base.F64_ne(r, base.F64_convert_i32_s(bo*(1-L&3))) != 0 {
		e = bp
		goto a
	}
	goto c
Q:
	bj = m.G26
	am = 3
	an = u & am
	if an != G&am {
		h = bj
		goto j
	}
	bk = m.G26
	ao = 3
	ap = int32(uint32(u) >> (uint(ao) % 32))
	if base.B2i32(ap-int32(uint32(G)>>(uint(ao)%32)) != 0)&base.B2i32(an != 1) != 0 {
		h = bk
		goto j
	}
	n = ap
	goto R
Z:
	bq = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		e = bq
		goto a
	}
	as = L & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	at = m.G26
	if 1 < uint32(as) {
		e = at
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = at
		goto a
	}
	goto b
aa:
	au = m.G26
	if as == 0 {
		e = au
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = au
	goto a
W:
	bx = m.G42
	if l != bx {
		goto ab
	}
	if d == c {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G42
	if aw != by {
		goto ac
	}
	bz = Fn11757(m, d, c)
	a = m.M
	e = bz
	goto a
X:
	av = bv
	goto Y
ab:
	bC = m.G38
	if l != bC {
		goto b
	}
	if d == c {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G38
	if ax != bD {
		goto ad
	}
	bE = Fn11759(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bA = m.G38
	if aw != bA {
		goto b
	}
	bB = Fn11758(m, d, c)
	a = m.M
	e = bB
	goto a
ad:
	bF = m.G42
	if ax != bF {
		goto b
	}
	bG = Fn11760(m, d, c)
	a = m.M
	e = bG
	goto a
}
func Fn12142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, T, bj, B, U, H, V, I, W, bk, bl, J, X, K, Y int32
	var C, bm, bn, bo, bp, bq, Z, L, N, aa, br, ab, ac, O, v, w int32
	var bs, bt, bu, bv, ad, bw, ae, o, c, bx, af, by, bz, g, P, Q int32
	var bA, ag, bB, ah, bC, bD, p, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, bE, R, bF, y, as, at, bG, bH, bI, au, q, av, aw, ax, ay int32
	var az, aA, bJ, aB, bK, aC, bL, bM, d, x, S, aD, aE, aF, bN, aG int32
	var bO, aH, bP, bQ, e, bR, aI, bS, aJ, bT, bU, r, aK, aL, s, aM int32
	var aN, aO, aP, bV, aQ, bW, aR, bX, bY, f, bZ, aS, b0, aT, b1, b2 int32
	var t, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, i int32
	var j, k, a7, a8, l, n, a9, ba, u, D, bb, bc, z, E, b3, b4 int32
	var b5, F, bd, be, G, bf, bg, bh, A int32
	var b6 int64
	_, _ = bo, b5
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto j
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto k
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 88795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29060
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+106803, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn11819(m, bh+88634, 731, bh+1278)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 88795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29060
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+106803, b+32)
	a = m.M
	goto d
D:
	z = v + 2
	goto b
E:
	z = v + 3
	goto b
g:
	bw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[234])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if af == 0 {
		goto F
	}
	by = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	g = by
G:
	P = 733
	Q = 0
	if g == Q {
		a2 = P
		goto l
	}
	bA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[234])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ah == 0 {
		goto H
	}
	bC = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, ag)
	a = m.M
	p = bC
I:
	if p == 0 {
		aD = g
		aE = P
		goto m
	}
	ai = 0
	aj = Fn12026(m, g, p)
	a = m.M
	if aj < ai {
		h = g
		i = p
		j = ai
		k = P
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if aj == 0 {
		goto J
	}
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = ao
		n = c
		goto c
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = aq
	n = c
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		u = l
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		u = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		A = u
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		A = u
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		A = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	A = u
	goto f
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 72 + l2<<2
	aa = Z
L:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if br == 0 {
		z = L
		goto b
	}
	ab = L + 1
	ac = aa + -1
	if ac != 0 {
		L = ab
		N = N + 4
		aa = ac
		goto L
	}
	O = ab
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = O
	w = b + 72 + O<<2
M:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if bs == 0 {
		z = v
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bt != 0 {
		goto N
	}
	z = v + 1
	goto b
A:
	bp = m.G1
	bq = Fn12005(m, l3, U, b+56, b+72, l2, B, bp+88795)
	a = m.M
	if bq < 0 {
		goto d
	}
	goto p
j:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bk = m.G1
	bl = Fn12005(m, l3, U, b+56, b+72, l2, B, bk+88795)
	a = m.M
	if bl < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
N:
	bu = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bu == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bv == 0 {
		goto E
	}
	ad = v + 4
	if ad != 2 {
		v = ad
		w = w + 16
		goto M
	}
	goto g
F:
	bz = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	g = bz
	goto G
a:
	Fn11778(m, h)
	a = m.M
	Fn11778(m, i)
	a = m.M
	Fn11778(m, j)
	a = m.M
	a7 = m.G1
	Fn11819(m, a7+88634, k, a7+1278)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 == 0 {
		u = Q
		goto i
	}
	l = Q
	n = a8
	goto c
q:
	h = 0
	i = a4
	j = a5
	k = a6
	goto a
l:
	a3 = 0
	a4 = a3
	a5 = a3
	a6 = a2
	goto q
H:
	bD = m.Env.PyObject_GetAttr(m, o, ag)
	a = m.M
	p = bD
	goto I
r:
	a2 = 736
	goto l
S:
	bN = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[235])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aH == 0 {
		goto T
	}
	bP = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	e = bP
U:
	if e != 0 {
		goto V
	}
	h = S
	i = d
	j = 0
	k = x
	goto a
m:
	aF = 0
	h = aD
	i = aF
	j = aF
	k = aE
	goto a
J:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[236])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[237])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if y == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		q = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	q = y
s:
	av = m.Env.PyObject_IsInstance(m, o, q)
	a = m.M
	if av != -1 {
		goto X
	}
	a4 = q
	a5 = 0
	a6 = 736
	goto q
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto Y
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	au = Fn11826(m, R)
	a = m.M
	if au == 0 {
		goto r
	}
	q = au
	goto s
X:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if av == 0 {
		goto Z
	}
	ay = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		l = ay
		n = c
		goto c
	}
	aA = m.G14
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	l = aA
	n = c
	goto c
Z:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[238])))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aC == 0 {
		goto aa
	}
	bL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, o, aB)
	a = m.M
	d = bL
ab:
	x = 741
	S = 0
	if d != 0 {
		goto S
	}
	aD = S
	aE = x
	goto m
aa:
	bM = m.Env.PyObject_GetAttr(m, o, aB)
	a = m.M
	d = bM
	goto ab
T:
	bQ = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	e = bQ
	goto U
V:
	bR = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[238])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aJ == 0 {
		goto ac
	}
	bT = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	r = bT
ad:
	if r != 0 {
		goto ae
	}
	h = e
	i = d
	j = 0
	k = x
	goto a
ac:
	bU = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	r = bU
	goto ad
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	s = Fn12036(m, d, r)
	a = m.M
	if s == 0 {
		h = S
		i = d
		j = r
		k = x
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[239])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aR == 0 {
		goto af
	}
	bX = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = bX
ag:
	if f != 0 {
		goto ah
	}
	aU = 0
ai:
	h = s
	i = 0
	j = aU
	k = x
	goto a
af:
	bY = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = bY
	goto ag
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aX = Fn12107(m, s, t)
	a = m.M
	if aX != 0 {
		goto ak
	}
	h = s
	i = t
	j = 0
	k = x
	goto a
ah:
	bZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[238])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aT == 0 {
		goto al
	}
	b1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, f, aS)
	a = m.M
	t = b1
am:
	if t != 0 {
		goto aj
	}
	aU = f
	goto ai
al:
	b2 = m.Env.PyObject_GetAttr(m, f, aS)
	a = m.M
	t = b2
	goto am
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	l = aX
	n = c
	goto c
}
