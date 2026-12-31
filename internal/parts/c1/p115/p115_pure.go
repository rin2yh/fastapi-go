//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p114"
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
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, f, bl, T, p, U, g, bm, G, V, bn, bo, v, r, W, bp int32
	var bq, br, H, X, bs, bt, Y, Z, aa, ab, y, ac, bu, ad, d, I int32
	var ae, b, q, bv, bw, af, bx, J, ag, K, ah, ai, L, N, aj, ak int32
	var by, bz, bA, al, am, an, ao, ap, z, A, aq, ar, as, B, at, au int32
	var av, bB, bC, s, O, aw, ax, ay, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var az, aA, bL, t, n, aB, aC, bM, bN, aD, bO, bP, bQ, aE, C, D int32
	var bR, bS, bT, c, bU, o, bV, bW, aF, bX, aG, bY, aH, aI, aJ, bZ int32
	var aK, aL, b0, b1, aM, b2, aN, aO, b3, aP, aQ, b4, aR, b5, aS, b6 int32
	var aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, w, aU, ch, P, E int32
	var Q, aV, e, ci, cj, ck, cl, aW, aX, aY, aZ, a0, F, cm, R, a1 int32
	var cn, co, a2, a3, a4, a5, h, i, j, k, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, u, S, cp, bg, x, bh int32
	var cq, cr, bi, bj int64
	var cs float64
	_, _, _ = br, bQ, cf
	bk = m.G0
	f = bk - 48
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bl != 0 {
		bh = 0
		goto C
	}
	T = 636
	if l2 == 0 {
		u = T
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 0
	g = m.Env.PyList_New(m, U)
	a = m.M
	if g == U {
		u = T
		goto b
	}
	bm = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[75])))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		v = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[75])))
	v = bo
D:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if r != 0 {
		goto E
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 99089
	bp = m.G43
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, W+10711, f)
	a = m.M
	H = 0
	h = 636
	i = H
	j = H
	k = v
	l = H
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if l == 0 {
		u = h
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		u = h
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		u = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = h
b:
	S = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == S {
		x = S
		goto d
	}
	bg = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, bg+37302, u, bg+2009)
	a = m.M
	x = S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	bh = x
C:
	m.G0 = f + 48
	return bh
E:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = m.G11
	if X == bs {
		goto F
	}
	bt = m.G13
	if X != bt {
		goto G
	}
F:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		Z = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	Z = 0
H:
	d = r
	I = Z
	ae = 0
I:
	b = v
	q = ae
l:
	if I != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G11
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if af <= q {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bx+q<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag < 1073741824 {
		ai = ag
		L = J
		goto q
	}
	N = J
r:
	ap = N
	z = q + 1
L:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	if A == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
M:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	if B == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G27
	bC = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[87])))
	if av != bB {
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O&1 == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	n = s
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN != 0 {
		goto P
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD + 58668
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aD+68239, f+16)
	a = m.M
	aE = 0
	h = 637
	i = aE
	j = d
	k = n
	l = aE
	goto a
u:
	h = a3
	i = a4
	j = a5
	k = a2
	l = 0
	goto a
G:
	aa = 636
	ab = 0
	y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if y == 0 {
		ac = 0
		h = aa
		i = ab
		j = ac
		k = v
		l = ac
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if ad == 0 {
		a2 = v
		a3 = aa
		a4 = ab
		a5 = y
		goto u
	}
	d = y
	I = ad
	ae = -1
	goto I
v:
	a2 = b
	a3 = 636
	a4 = 0
	a5 = d
	goto u
w:
	h = 636
	i = 0
	j = d
	k = n
	l = C
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		x = g
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	x = g
	goto d
J:
	aj = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aj != 0 {
		ap = aj
		z = q
		goto L
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto e
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn276(m, ak, bz)
	a = m.M
	if bA == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
	N = L
	goto r
K:
	if af <= q {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		N = K
		goto r
	}
	ai = ah
	L = K
	goto q
c:
	if t == 0 {
		goto v
	}
	n = t
	goto s
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax != 0 {
		goto R
	}
	aA = az
S:
	bL = m.Env.PyLong_FromLong(m, aA+1)
	a = m.M
	t = bL
	goto c
N:
	bI = m.G25
	if av != bI {
		goto T
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(cs, float64(1)))
	a = m.M
	t = bJ
	goto c
O:
	ax = O & 2
	ay = int32(uint32(O) >> 3)
	if ay == 1 {
		goto Q
	}
	if ay != 2 {
		goto U
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bi = cq<<30 | cr
	if ax != 0 {
		goto V
	}
	bj = bi
W:
	bD = m.Env.PyLong_FromLongLong(m, bj+1)
	a = m.M
	t = bD
	goto c
U:
	bE = m.G27
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	t = bH
	goto c
V:
	bj = 0 - bi
	goto W
T:
	bK = m.Env.PyNumber_Add(m, b, s)
	a = m.M
	t = bK
	goto c
R:
	aA = 0 - az
	goto S
P:
	C = 0
	D = 637
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[87])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = m.Env.PyNumber_Lshift(m, bS, bT)
	a = m.M
	if c == 0 {
		h = D
		i = 0
		j = d
		k = n
		l = C
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	o = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = m.G27
	if bV != bW {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G27
	if aF != bX {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(aG) {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = bY * (1 - aG&3)
	if aH != 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
aa:
	aU = o
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aU
	Q = ch
ac:
	if 1073741823 < Q {
		e = E
		goto f
	}
	aV = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		e = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = E
f:
	ci = m.G26
	if e == ci {
		goto y
	}
	cj = m.G14
	if e == cj {
		goto y
	}
	ck = m.G5
	if e != ck {
		goto ad
	}
y:
	cl = m.G26
	aY = base.B2i32(e == cl)
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aY == 0 {
		b = n
		q = z
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm <= R {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cn+R<<2))) = F
	b = n
	q = z
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	E = c
	Q = P
	goto ac
g:
	if w == 0 {
		h = D
		i = c
		j = d
		k = n
		l = C
		goto a
	}
	aU = w
	goto ab
X:
	cg = m.Env.PyNumber_And(m, o, c)
	a = m.M
	w = cg
	goto g
o:
	aP = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	if aP == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	if aQ == 0 {
		goto h
	}
	b4 = m.G39
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	if b4 != aR {
		w = aR
		goto g
	}
	b5 = m.G39
	aS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aS {
		goto h
	}
	b6 = m.G39
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT
	if aT != 0 {
		goto h
	}
	b7 = m.G39
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 38
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = b9
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 44
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+107679, f+32)
	a = m.M
	h = D
	i = c
	j = d
	k = n
	l = C
	goto a
B:
	b2 = m.G27
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if aO == 0 {
		goto o
	}
	b3 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	w = b3
	goto g
Y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b1&1 == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto ah
	}
	e = c
	goto f
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aJ) {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = bZ * (1 - aJ&3)
	if aK != 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 1073741823 {
		goto aj
	}
	e = c
	goto f
ai:
	b0 = m.Env.PyLong_FromSsize_t(m, aK&aH)
	a = m.M
	w = b0
	goto g
aj:
	P = aL + 1
	goto A
ah:
	P = aM + 1
	goto A
ad:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW <= aX {
		aY = aX
		goto ae
	}
	h = D
	i = aW
	j = d
	k = n
	l = e
	goto a
af:
	co = m.Env.PyList_Append(m, g, F)
	a = m.M
	if co == 0 {
		b = n
		q = z
		goto l
	}
	goto w
	goto w
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aW, b, aX, C, D, N, E, aY, aZ, g, u, a0, a1, a2, v int32
	var O, d, a3, a4, F, P, a5, a6, w, a7, a8, a9, Q, R, S, T int32
	var ba, bb, q, U, V, bc, W, X, x, G, bd, be, bf, Y, Z, bg int32
	var bh, e, aa, ab, ac, ad, bi, h, ae, bj, bk, c, af, ag, ah, ai int32
	var bl, aj, ak, bm, bn, bo, bp, bq, al, am, an, ao, ap, H, br, I int32
	var aq, bs, bt, bu, bv, ar, as, i, J, at, au, av, bw, K, bx, r int32
	var aw, ax, by, bz, bA, ay, j, az, aA, y, aB, aC, aD, aE, bB, bC int32
	var l, aF, aG, bD, aH, aI, aJ, bE, bF, n, z, aK, aL, s, aM, k int32
	var aN, o, A, aO, aP, aQ, p, aR, aS, f, B, aT, aU, aV, t int32
	var bG int64
	var bH float64
	_, _ = a2, a9
	L = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aX = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == L {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 56802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107899
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+107279, b)
	a = m.M
b:
	aV = m.G1
	Fn277(m, aV+56798, 879, aV+2009)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = f
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		t = f
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		t = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = f
	goto e
F:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	if G != bd {
		goto H
	}
	Y = 24
I:
	Z = *(*int32)(unsafe.Add(a, uint32(x+Y)))
	if Z == 0 {
		goto o
	}
	bg = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, W, -2147483646, 0)
	a = m.M
	e = bg
J:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	if h == ac {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
L:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[92])))
	c = m.Env.PyObject_Vectorcall(m, bk, b+68, int32(-2147483647), h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if c == 0 {
		goto f
	}
	bl = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[82])))
	if c == aj {
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G27
	if ak != bm {
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn&-6 != 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = base.B2i32(bo == 1)
t:
	if H == 0 {
		goto O
	}
M:
	br = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[75])))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		p = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[75])))
	p = bt
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		f = p
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	goto c
P:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
i:
	a3 = m.G5
	if d != a3 {
		goto F
	}
	a4 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[75])))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		f = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[75])))
	f = a6
	goto c
k:
	if l2 != 1 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto i
l:
	E = 0
	aY = m.G1
	aZ = Fn411(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aY+56802, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < E {
		goto P
	}
	if l2 != 0 {
		d = g
		goto i
	}
	if g != 0 {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 56802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+107279, b+32)
	a = m.M
	goto b
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
u:
	p = 0
	goto h
g:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aQ = m.G1
	Fn277(m, aQ+56798, A, aQ+2009)
	a = m.M
	goto u
a:
	aN = m.G1
	Fn277(m, aN+56798, k, aN+2009)
	a = m.M
	goto u
j:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J != -1 {
		goto S
	}
	o = i
	A = 886
	goto g
s:
	as = m.Env.PyObject_Str(m, c)
	a = m.M
	if as != 0 {
		i = as
		goto j
	}
	k = 886
	goto a
O:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G33
	if bu != bv {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		i = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	i = c
	goto j
w:
	f = 0
	goto c
n:
	ap = m.G1
	Fn277(m, ap+56798, 882, ap+2009)
	a = m.M
	goto w
o:
	bh = m.Env.PyObject_VectorcallDict(m, x, W, int32(-2147483646), int32(0))
	a = m.M
	e = bh
	goto J
H:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if be&8 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)+28))
	Y = bf
	goto I
f:
	ao = m.G1
	Fn277(m, ao+56798, 882, ao+2009)
	a = m.M
	goto w
K:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
N:
	bp = m.G25
	if ak == bp {
		bH = *(*float64)(unsafe.Add(a, uint32(c)+8))
		H = base.F64_eq(bH, float64(-1))
		goto t
	}
	bq = m.Env.PyObject_RichCompare(m, c, aj, int32(2))
	a = m.M
	al = Fn284(m, bq)
	a = m.M
	if 0 <= al {
		H = al
		goto t
	}
	k = 883
	goto a
S:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	av = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[93])))
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bw, K, bx)
	a = m.M
	if r == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		j = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	j = r
y:
	az = m.Env.PyObject_Size(m, j)
	a = m.M
	if az != -1 {
		goto U
	}
	o = j
	A = 887
	goto g
T:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto z
	}
	by = m.G20
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ax, bz)
	a = m.M
	if bA != 0 {
		goto V
	}
	k = 887
	goto a
z:
	ay = Fn278(m, K)
	a = m.M
	if ay != 0 {
		j = ay
		goto y
	}
	k = 887
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
U:
	aA = 3
	if aA < J {
		goto W
	}
	y = aA
X:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if az <= y {
		s = y
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
Y:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if l != 0 {
		goto Z
	}
	k = 887
	goto a
W:
	y = J
	goto X
d:
	aM = m.Env.PyLong_FromSsize_t(m, s)
	a = m.M
	if aM != 0 {
		p = aM
		goto h
	}
	k = 889
	goto a
Z:
	bD = m.G5
	aH = m.Env.PySequence_Contains(m, l, bD)
	a = m.M
	if !(0 <= aH) {
		o = l
		A = 887
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if aH != 1 {
		s = y
		goto d
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[94])))
	n = Fn259(m, bF)
	a = m.M
	if n == 0 {
		k = 888
		goto a
	}
	z = m.Env.PyObject_Size(m, n)
	a = m.M
	if z == -1 {
		o = n
		A = 888
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		s = z
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		s = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = z
	goto d
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, ae, bh, z, af, R, ag, S, ah, bi, bj, T, ai, U, aj int32
	var A, bk, bl, bm, bn, bo, ak, V, W, al, bp, am, an, X, k, l int32
	var bq, br, bs, bt, ao, bu, ap, i, Y, bv, aq, bw, bx, e, ar, by int32
	var bz, as, at, au, av, aw, B, bA, ax, bB, Z, C, D, E, ay, F int32
	var c, q, g, h, bC, bD, az, bE, aa, aA, ab, aB, ac, aC, ad, aD int32
	var aE, bF, bG, bH, aF, aG, aH, d, r, aI, aJ, bI, aK, bJ, aL, bK int32
	var bL, j, aM, aN, aO, bM, aP, bN, aQ, bO, bP, f, bQ, bR, aR, G int32
	var aS, bS, bT, bU, bV, aT, H, aU, aV, aW, aX, aY, aZ, I, s, J int32
	var K, a0, a1, n, o, p, a2, a3, t, u, a4, v, w, a5, a6, L int32
	var a7, a8, N, a9, ba, x, O, bW, bX, bY, P, bb, bc, Q, bd, be int32
	var bf, y int32
	var bZ int64
	_, _ = bm, bY
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bZ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto s
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 96858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29282
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+107279, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bf = m.G1
	Fn1193(m, bf+96829, 539, bf+2429)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 96858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29282
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, O+107279, b+32)
	a = m.M
	goto b
F:
	x = k + 2
	goto a
G:
	x = k + 3
	goto a
e:
	bu = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[97])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aq == 0 {
		goto H
	}
	bw = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Y, ap)
	a = m.M
	e = bw
I:
	if e != 0 {
		goto J
	}
	t = 0
	u = 541
f:
	a4 = m.G1
	Fn1193(m, a4+96829, u, a4+2429)
	a = m.M
	v = t
	w = 0
K:
	if v == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		y = w
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		y = w
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = w
	goto d
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto L
	}
	V = l2
	W = b + 72 + l2<<2
	al = ak
M:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if bp == 0 {
		x = V
		goto a
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto M
	}
	X = am
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = X
	l = b + 72 + X<<2
N:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq == 0 {
		x = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if br != 0 {
		goto O
	}
	x = k + 1
	goto a
C:
	bn = m.G1
	bo = Fn1234(m, l3, af, b+56, b+72, l2, z, bn+96858)
	a = m.M
	if bo < 0 {
		goto b
	}
	goto t
r:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bi = m.G1
	bj = Fn1234(m, l3, af, b+56, b+72, l2, z, bi+96858)
	a = m.M
	if bj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto s
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bs == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bt == 0 {
		goto G
	}
	ao = k + 4
	if ao != 2 {
		k = ao
		l = l + 16
		goto N
	}
	goto e
H:
	bx = m.Env.PyObject_GetAttr(m, Y, ap)
	a = m.M
	e = bx
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G11
	if ar == by {
		goto T
	}
	bz = m.G13
	if ar != bz {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	F = 0
	c = e
	q = 0
m:
	g = 0
	h = F
g:
	if q != 0 {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto X
	}
	if az <= h {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		ac = aa
		aC = aA
		goto u
	}
	ad = aa
v:
	d = ad
	r = h + 1
Y:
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
	bI = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[97])))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aL == 0 {
		goto Z
	}
	bK = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = bK
aa:
	if j != 0 {
		goto ab
	}
	n = d
	o = 542
	p = c
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		t = n
		u = o
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		t = n
		u = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = n
	u = o
	goto f
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if K == 0 {
		t = I
		u = J
		goto f
	}
	n = I
	o = J
	p = K
	goto o
x:
	if 1073741823 < Z {
		F = C
		c = D
		q = E
		goto m
	}
	ay = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		F = C
		c = D
		q = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = C
	c = D
	q = E
	goto m
U:
	av = 0
	aw = 541
	B = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if B != 0 {
		goto ac
	}
	I = av
	s = e
	J = aw
	K = 0
	goto p
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	Z = at
	C = au
	D = e
	E = au
	goto x
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		I = av
		s = e
		J = aw
		K = B
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bB
	C = -1
	D = B
	E = ax
	goto x
y:
	I = d
	s = aY
	J = aZ
	K = c
	goto p
ad:
	aY = f
	aZ = 543
	goto y
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
ae:
	v = g
	w = i
	goto K
W:
	aD = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aD != 0 {
		d = aD
		r = h
		goto Y
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto h
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn1272(m, aE, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	n = g
	o = 541
	p = c
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto v
X:
	if az <= h {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto v
	}
	ac = ab
	aC = aB
	goto u
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
Z:
	bL = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = bL
	goto aa
ab:
	aM = m.Env.PySequence_Contains(m, j, d)
	a = m.M
	if !(0 <= aM) {
		aY = j
		aZ = 542
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aM != 0 {
		g = d
		h = r
		goto g
	}
	bM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[97])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aQ == 0 {
		goto ag
	}
	bO = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	f = bO
ah:
	if f != 0 {
		goto ai
	}
	n = d
	o = 543
	p = c
	goto o
ag:
	bP = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	f = bP
	goto ah
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G11
	if bQ != bR {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR <= G {
		goto B
	}
	if G <= aR>>1 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G + 1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bS+G<<2))) = d
i:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		g = d
		h = r
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		g = d
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = d
	h = r
	goto g
q:
	goto ad
aj:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto i
B:
	bT = m.Env.PyList_Append(m, f, d)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto q
	goto q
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
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12792
	bI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	aE = n + 7868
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
	aG = n + 29282
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+107279, b)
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
	Fn1541(m, aN+12778, 139, aN+1088)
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
	Fn1541(m, bb+12778, i, bb+1088)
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
	bG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[102])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[103])))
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
	bo = Fn1588(m, l3, l1+l2<<2, b+64, b+96, l2, H, bn+12792)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 12792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, t+107279, b+32)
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
	aE = n + 8549
	goto E
F:
	aF = 1
	goto G
H:
	aG = n + 107899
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[105])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[102])))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 73726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+107279, b)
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
	Fn1541(m, a4+73673, 318, a4+1088)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 73726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29282
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+107279, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[108])))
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
	Fn1541(m, aP+73673, V, aP+1088)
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
	bd = Fn1588(m, l3, X, b+64, b+56, l2, w, bc+73726)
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
	a8 = Fn1588(m, l3, X, b+64, b+56, l2, w, a7+73726)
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
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[109])))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		d = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[109])))
	d = bt
b:
	aq = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[102])))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[111])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[112])))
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
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a6, b, aa, s, ab, F, ac, G, ad, H, ae, I, a7, a8, J int32
	var af, K, ag, L, ah, t, a9, ba, bb, N, bc, bd, ai, aj, O, P int32
	var be, Q, R, j, k, bf, bg, bh, bi, ak, c, al, bj, l, bk, bl int32
	var bm, am, an, ao, bn, S, bo, o, ap, aq, bp, bq, br, ar, d, bs int32
	var as, bt, at, bu, bv, e, u, au, bw, bx, T, U, av, aw, ax, ay int32
	var az, p, n, aA, h, aB, aC, aD, aE, V, by, bz, v, w, aF, aG int32
	var aH, aI, bA, bB, aJ, aK, aL, aM, aN, aO, aP, f, g, aQ, aR, W int32
	var bC, x, X, Y, aS, i, y, aT, aU, z, aV, aW, A, aX, aY, q int32
	var B, bD, bE, bF, C, aZ, a0, D, a1, a2, E, a3, a4, a5, r int32
	var bG, bH int64
	_, _ = bb, bF
	Z = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == Z {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 64675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+107279, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a5 = m.G1
	Fn2925(m, a5+64560, 157, a5+873)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 64675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, B+107279, b+32)
	a = m.M
	goto c
E:
	q = k + 2
	goto b
F:
	q = k + 3
	goto b
G:
	q = l2 + P
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[115])))
	bm = m.Env.PyObject_HasAttrWithError(m, c, bl)
	a = m.M
	switch bm + 1 {
	case 0:
		f = 166
		g = c
		goto a
	case 1:
		goto I
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	i = c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		r = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		r = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = i
	goto e
q:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		R = l2
		goto K
	}
	O = b + 80 + l2<<2
	P = 0
L:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if be == 0 {
		goto G
	}
	Q = P + 1
	if aj^Q != 3 {
		O = O + 4
		P = Q
		goto L
	}
	R = l2 + Q
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + R<<2
	k = R
M:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		q = k
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bg != 0 {
		goto N
	}
	q = k + 1
	goto b
B:
	N = 0
	bc = m.G1
	bd = Fn3010(m, l3, ab, b+64, N, b+80, l2, s, bc+64675, N)
	a = m.M
	if bd < N {
		goto c
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = 0
	a7 = m.G1
	a8 = Fn3010(m, l3, ab, b+64, I, b+80, l2, s, a7+64675, I)
	a = m.M
	if a8 < I {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto p
N:
	bh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bi == 0 {
		goto F
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto M
	}
	goto f
r:
	if 1073741823 < X {
		i = x
		goto i
	}
	aS = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS
	if aS != 0 {
		i = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = x
	goto i
s:
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	x = aR
	X = bC
	Y = W
	goto r
a:
	aQ = m.G1
	Fn2925(m, aQ+64560, f, aQ+873)
	a = m.M
	aR = 0
	W = g
	goto s
I:
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[116])))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[117])))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, S, bo)
	a = m.M
	if o == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	d = o
t:
	bs = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[118])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if at == 0 {
		goto V
	}
	bu = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	e = bu
W:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto X
	}
	if 1073741823 < u {
		goto u
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = m.G32
	if bw == bx {
		goto Y
	}
	az = b + 68
	p = e
	n = 0
	aA = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	h = Fn2918(m, p, az, aA)
	a = m.M
	if n == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	V = 169
	if h == 0 {
		f = V
		g = c
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[119])))
	v = m.Env.PyUnicode_Join(m, bz, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto aa
	}
	if 1073741823 < w {
		goto w
	}
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aJ == 0 {
		goto ac
	}
	aR = aJ
	W = v
	goto s
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	x = c
	X = an
	Y = c
	goto r
m:
	f = 169
	g = c
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ad
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ar = Fn2928(m, S)
	a = m.M
	if ar == 0 {
		goto m
	}
	d = ar
	goto t
V:
	bv = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	e = bv
	goto W
z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto m
X:
	aN = 169
	if 1073741823 < u {
		f = aN
		g = c
		goto a
	}
	aO = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		f = aN
		g = c
		goto a
	}
	aP = d
	goto z
Y:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
af:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	az = b + 64
	p = T
	n = U
	aA = 2
	goto Z
aa:
	if 1073741823 < w {
		f = V
		g = c
		goto a
	}
	aM = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM == 0 {
		aP = h
		goto z
	}
	f = V
	g = c
	goto a
ac:
	f = 170
	g = v
	goto a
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
	Fn3061(m, bi+20096, j, bi+1860)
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
	p = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[121])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[122])))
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
	m.Env.PyErr_SetString(m, bq, bo+38944)
	a = m.M
	aa = ac
	ab = G
	goto h
Q:
	br = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[123])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		ae = H
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[123])))
	ae = bt
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[123])))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		n = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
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
	P = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[122])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		aD = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[122])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[122])))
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
	bU = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 76714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107899
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, E+107279, b)
	a = m.M
b:
	a8 = m.G1
	Fn3552(m, a8+76695, 376, a8+3459)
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
	Fn3552(m, a3+76695, a2, a3+3459)
	a = m.M
	f = 0
	goto a
h:
	a2 = 379
	goto p
f:
	a1 = m.G1
	Fn3552(m, a1+76695, J, a1+3459)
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
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[127])))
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
	Fn3552(m, aE+76695, 377, aE+3459)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[128])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[126])))
	j = Fn3540(m, bh, b+56, 1)
	a = m.M
	if j == 0 {
		goto g
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[125])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[130])))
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
	bc = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, L, bb+76714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 76714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107899
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+107279, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[127])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[132])))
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
	b6 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[133])))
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
	ba = Fn4584(m, l3, l1+l2<<2, b+72, b+68, N, z, a9+68219)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 68219
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, O+97391, b+48)
	a = m.M
b:
	a6 = m.G1
	Fn4497(m, a6+68191, 240, a6+1938)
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
	K = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[135])))
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[135])))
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
	Fn4497(m, aW+68191, d, aW+1938)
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
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 68219
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 29282
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+107279, b+16)
	a = m.M
	goto b
D:
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 68219
	bg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+97391, b)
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
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[139])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[137])))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[139])))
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
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, bP, w, b, bQ, bR, as, bS, bT, bU, x, at, bV, bW, au, av int32
	var A, bX, aw, ax, ay, B, az, bY, bZ, b0, b1, aA, C, b2, b3, Y int32
	var Z, aa, ab, aB, aC, c, aD, y, aE, aF, d, j, ac, D, t, b4 int32
	var b5, aG, b6, ad, aH, ae, aI, aJ, af, ag, aK, E, aL, F, aM, aN int32
	var aO, b7, ah, b8, z, aP, aQ, b9, ca, cb, aR, aS, cc, cd, ce, aT int32
	var n, cf, aU, aV, aW, u, aX, ai, cg, ch, e, aY, aZ, aj, a0, ci int32
	var cj, a1, a2, a3, G, ck, a4, cl, a5, ak, a6, a7, a8, H, k, l int32
	var cm, cn, a9, co, al, ba, am, bb, an, bc, ao, bd, be, cp, cq, cr int32
	var I, o, J, bf, bg, K, ap, bh, cs, bi, ct, bj, cu, cv, L, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, N, bv, bw, O, bx, by int32
	var cw, bz, aq, cx, bA, cy, cz, P, bB, Q, ar, bC, cA, bD, R, bE int32
	var bF, bG, f, g, h, i, S, T, U, V, bH, bI, p, q, r, bJ int32
	var bK, bL, bM, s, cB, bN, bO, W, X int32
	v = 0
	bP = m.G0
	w = bP - 16
	m.G0 = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bQ {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		X = v
	}
g:
	m.G0 = w + 16
	return X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	X = W
	goto g
b:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cB != 0 {
		goto H
	}
	W = 0
	goto c
d:
	if r == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if q == 0 {
		s = p
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		s = p
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		s = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = p
	goto b
o:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		p = S
		q = T
		r = V
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		p = S
		q = T
		r = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = S
	q = T
	r = V
	goto d
a:
	if h == 0 {
		p = f
		q = g
		r = i
		goto d
	}
	S = f
	T = g
	U = h
	V = i
	goto o
p:
	bG = 0
	f = 2219
	g = bG
	h = c
	i = bG
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	if O == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	cw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[141])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if bA == 0 {
		goto I
	}
	cy = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aq, bz)
	a = m.M
	P = cy
J:
	bB = 2221
	if P != 0 {
		goto K
	}
	f = bB
	g = N
	h = c
	i = 0
	goto a
r:
	f = 2223
	g = br
	h = bs
	i = 0
	goto a
s:
	d = aB
	j = aC
	ac = aD
	D = aE
	t = aF
t:
	switch ac {
	case 0:
		goto L
	default:
	}
	if D != 0 {
		goto M
	}
	H = d
	k = j
	l = t
N:
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cn = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cm != cn {
		goto O
	}
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(co+l<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if ba < 1073741824 {
		an = al
		bc = ba
		goto u
	}
	ao = al
v:
	bt = H
	bu = ao
	N = k
	bv = 0
	bw = l + 1
	goto q
j:
	aB = Y
	aC = Z
	c = aa
	aD = 0
	y = ab
	aE = v
	aF = v
	goto s
P:
	aB = b1
	aC = az
	c = ay
	aD = 1
	y = b0
	aE = bY
	aF = bZ
	goto s
Q:
	f = 2221
	g = az
	h = ay
	i = B
	goto a
G:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if l2 == C {
		br = C
		bs = aA
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = b3
	Z = C
	aa = aA
	ab = b2
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	if l2 == B {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto P
E:
	bR = m.G5
	if l2 == bR {
		goto R
	}
	as = 2215
	if l2 == 0 {
		s = as
		goto b
	}
	bS = m.G1
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+38944)
	a = m.M
	s = as
	goto b
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G11
	if at == bV {
		goto S
	}
	bW = m.G13
	if at != bW {
		goto T
	}
S:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		av = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
	av = 0
U:
	Y = 0
	Z = v
	aa = x
	ab = av
	goto j
T:
	A = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if A == 0 {
		s = 2218
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if aw != 0 {
		Y = -1
		Z = v
		aa = A
		ab = aw
		goto j
	}
	ax = 0
	S = 2218
	T = ax
	U = A
	V = ax
	goto o
k:
	d = I
	j = o
	ac = 0
	t = J
	goto t
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		W = bo
		goto c
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	W = bq
	goto c
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
W:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto X
	}
	br = 0
	bs = c
	goto r
e:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto k
M:
	bd = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bd != 0 {
		bt = d
		bu = bd
		N = j
		bv = D
		bw = t
		goto q
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		I = d
		o = j
		J = t
		goto e
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn6292(m, be, cq)
	a = m.M
	if cr != 0 {
		goto Y
	}
	f = 2220
	g = j
	h = c
	i = 0
	goto a
L:
	if y != 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 != b5 {
		goto aa
	}
	if aG <= d {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b6+d<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aH < 1073741824 {
		aJ = aH
		af = ad
		goto x
	}
	ag = ad
y:
	E = d + 1
	aL = ag
ab:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if F == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[142])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[143])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ah, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		n = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	n = z
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = m.Env.PyObject_IsInstance(m, cf, n)
	a = m.M
	if aU != -1 {
		goto ad
	}
	f = 2219
	g = 0
	h = c
	i = n
	goto a
ac:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ae
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aS, cd)
	a = m.M
	if ce == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aT = Fn6258(m, ah)
	a = m.M
	if aT == 0 {
		goto p
	}
	n = aT
	goto z
af:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto f
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn6292(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto V
	}
	aR = 0
	f = 2218
	g = aR
	h = c
	i = aR
	goto a
Z:
	aK = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aK == 0 {
		goto af
	}
	E = d
	aL = aK
	goto ab
x:
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
	ag = af
	goto y
aa:
	if aG <= d {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		ag = ae
		goto y
	}
	aJ = aI
	af = ae
	goto x
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if aU == 0 {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
ag:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	e = m.Env.PyObject_VectorcallMethod(m, ch, w+8, int32(-2147483647), ai)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aj = 2220
	if e == 0 {
		f = aj
		g = 0
		h = c
		i = ai
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G11
	if a0 == ci {
		goto ah
	}
	cj = m.G13
	if a0 != cj {
		goto ai
	}
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 <= 1073741823 {
		goto aj
	}
	H = E
	k = e
	l = 0
	goto N
C:
	if 1073741823 < ak {
		goto D
	}
	a8 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	d = E
	j = a5
	ac = 1
	D = a6
	t = a7
	goto t
ai:
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G != 0 {
		goto ak
	}
	f = aj
	g = 0
	h = c
	i = e
	goto a
aj:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	a3 = 0
	a5 = e
	ak = a2
	a6 = a3
	a7 = a3
	goto C
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	if a4 == 0 {
		f = aj
		g = G
		h = c
		i = e
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = G
	ak = cl
	a6 = a4
	a7 = -1
	goto C
u:
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
	ao = an
	goto v
O:
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+l<<2+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bb {
		ao = am
		goto v
	}
	an = am
	bc = bb
	goto u
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	I = d
	o = j
	J = t
	goto e
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bh {
		bi = ap
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bh + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = cs
al:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bi
	ct = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < bj {
		goto am
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = bj + 1
am:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	X = K
	goto g
I:
	cz = m.Env.PyObject_GetAttr(m, aq, bz)
	a = m.M
	P = cz
	goto J
K:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		f = bB
		g = N
		h = c
		i = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = P
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		bD = ar
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bC + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = cA
an:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	X = Q
	goto g
H:
	bN = 0
	Fn6696(m, bN)
	a = m.M
	bO = m.G1
	Fn6255(m, bO+6388, s, bO+2714)
	a = m.M
	W = bN
	goto c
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
	cd = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[145])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 74213
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 107899
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, C+107279, c)
	a = m.M
d:
	a2 = m.G1
	Fn8042(m, a2+74199, 26, a2+1882)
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
	p = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[146])))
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
	q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[147])))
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
	a6 = Fn8089(m, l3, l1+l2<<2, c+64, c+76, l2, G, a5+74213)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 74213
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 107899
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+107279, c+32)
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
	Fn8042(m, aX+74199, w, aX+1882)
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
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[148])))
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
	s = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[149])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[150])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[151])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[152])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[153])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[154])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[155])))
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
func Fn9167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, aF, G, H, e, j, s, I, J, t, aG, aH, K, L, N int32
	var u, v, w, O, P, x, Q, y, aI, R, S, aJ, aK, z, T, A int32
	var U, V, aL, aM, g, W, X, Y, Z, aa, ab, ac, ad, k, ae, l int32
	var aN, aO, aP, f, aQ, af, aR, ag, aS, aT, c, B, aU, ah, ai, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, n, C, D, aj, ak, d int32
	var al, a6, a7, a8, am, h, o, an, a9, ba, i, ao, ap, E, aq, ar int32
	var as, at, F, au, p, av, aw, ax, ay, q, bb, bc, bd, r, az, aA int32
	var aB, aC, aD int32
	var be int64
	_, _ = aP, bd
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aF = m.G1
	G = 1
	if G < l2 {
		goto p
	}
	H = G
q:
	e = m.Env.PyTuple_FromArray(m, l1+4, H+-1)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	if l2 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
r:
	J = 1
	if l2 < J {
		goto t
	}
	t = J
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if aH&4 == 0 {
		goto v
	}
	K = 2
	L = l1 + l2<<(uint(K)%32)
	N = t << (uint(K) % 32)
	u = b + 64 + N
	v = 0
w:
	w = v << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+w)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		goto x
	}
	x = u + 4
	Q = P
	y = b + 52 + N
y:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aI == O {
		goto z
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != 0 {
		x = x + R
		Q = S
		y = y + R
		goto y
	}
x:
	aJ = m.G1
	aK = Fn9115(m, O, b+64, u, b+56, aJ+88873)
	a = m.M
	switch aK + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto A
	}
i:
	V = v + 1
	if V != j {
		v = V
		goto w
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		f = g
		goto d
	}
	W = (1 - l2) & 7
	if W == 0 {
		ab = l2
		goto C
	}
	X = l2
	Y = W
D:
	if g == 0 {
		goto j
	}
	Z = X + 1
	aa = Y + -1
	if aa != 0 {
		X = Z
		Y = aa
		goto D
	}
	ab = Z
C:
	if uint32(l2+6) < 7 {
		f = g
		goto d
	}
	ac = ab + -1
E:
	if g == 0 {
		goto j
	}
	ad = ac + 8
	if ad != 0 {
		ac = ad
		goto E
	}
	f = g
d:
	aQ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[157])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if ag == 0 {
		goto F
	}
	aS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, f, af)
	a = m.M
	c = aS
G:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G33
	if B != aU {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto I
	}
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = ai
	aj = c
J:
	if 1073741823 < D {
		goto k
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	d = aj
I:
	al = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Fn9168(m, b+64, 3, a8+38, am<<25>>31+int32(uint32(am)>>2)&7)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto K
	}
	if 1073741823 < o {
		goto l
	}
	an = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = Fn8941(m, ba, b+60, -2147483647)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	E = 0
	Fn8986(m, i, E, E, E)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar == 0 {
		F = i
		goto e
	}
a:
	au = m.G1
	Fn8953(m, au+88846, 282, au+1770)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	m.G0 = b + 80
	return 0
p:
	H = l2
	goto q
b:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aD = m.G1
	Fn8953(m, aD+88846, 281, aD+1770)
	a = m.M
	goto g
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 88873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, q+107279, b+32)
	a = m.M
	goto c
h:
	if l2 < 1 {
		goto L
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	f = k
	goto d
t:
	t = l2
	goto u
v:
	aL = m.G1
	aM = Fn9117(m, l3, b+64, b+52, t, j, aL+88873, 1)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto B
A:
	A = *(*int32)(unsafe.Add(a, uint32(L+w)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
z:
	z = *(*int32)(unsafe.Add(a, uint32(L+w)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 88873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107899
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, l+107279, b)
	a = m.M
	goto b
F:
	aT = m.Env.PyObject_GetAttr(m, f, af)
	a = m.M
	c = aT
	goto G
e:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
K:
	if 1073741823 < o {
		goto a
	}
	at = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	F = d
	goto e
P:
	if 1073741823 < C {
		goto a
	}
	as = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		F = c
		goto e
	}
	goto a
H:
	aV = m.G27
	if B != aV {
		goto Q
	}
	aW = m.G27
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = aY
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto P
	}
	D = C
	aj = n
	goto J
Q:
	aZ = m.G25
	if B == aZ {
		a0 = m.G25
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		n = a2
		goto o
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[160])))
	a5 = m.Env.PyObject_Format(m, c, a4)
	a = m.M
	n = a5
	goto o
}
func Fn9251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[161])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107899
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, z+107279, b)
	a = m.M
a:
	aW = m.G1
	Fn8953(m, aW+91142, 1044, aW+1770)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
n:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[162])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[163])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = Fn9168(m, b+56, 3, bY+36, aI<<25>>31+int32(uint32(aI)>>2)&7)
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
	Fn8953(m, aR+91142, o, aR+1770)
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
	a0 = Fn9114(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, aZ+91234, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107899
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+107279, b+32)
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
	Fn8944(m, t, bT, bU, bV)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8944(m, r, h, g, i)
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
	Fn8912(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bi = m.G4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn8943(m, r, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	Fn8944(m, r, h, g, i)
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
	Fn8953(m, R+91142, 1046, R+1770)
	a = m.M
	Fn9165(m, r, b+88, b+92, b+84)
	a = m.M
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8942(m, t, b+80, b+76, b+72)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[162])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[157])))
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
	Fn8912(m, bs)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8912(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8912(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	aD = S
T:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8912(m, bE)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8912(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8912(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	Fn8944(m, r, h, g, i)
	a = m.M
	c = aD
	goto d
P:
	bn = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	e = bn
	goto Q
q:
	Fn8912(m, e)
	a = m.M
	bv = m.G4
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = Fn8943(m, t, bw)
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
	U = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[166])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[166])))
	aC = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8944(m, t, bB, bC, bD)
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
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[160])))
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
func Fn9507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70999
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	bj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aj = l + 7868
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
	bm = m.Env.PyErr_Format(m, bl, l+107279, b)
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
	Fn9297(m, a9+70981, 381, a9+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29282
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, D+107279, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[169])))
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
	Fn9297(m, aT+70981, V, aT+3054)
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
	bc = Fn9448(m, l3, l1+l2<<2, b+80, b+64, l2, I, bb+70999)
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
	aj = l + 8549
	goto G
H:
	ak = 2
	goto I
h:
	aO = m.G1
	Fn9297(m, aO+70981, 382, aO+3054)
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
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[170])))
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[171])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[172])))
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
	Fn9297(m, aN+70981, 383, aN+3054)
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
	as = Fn9304(m, S)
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
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[173])))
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
	aE = Fn9290(m, o, aC, aD)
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
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, a3, b, d, a4, a5, K, a6, a7, a8, a9, h, L, ba, bb, bc int32
	var N, bd, be, bf, A, O, P, B, Q, l, R, bg, bh, bi, bj, S int32
	var bk, bl, bm, T, e, n, bn, bo, C, D, U, V, W, X, i, Y int32
	var o, Z, bp, f, aa, ab, ac, ad, ae, af, bq, br, bs, bt, ag, s int32
	var ah, ai, aj, ak, al, bu, am, t, an, bv, bw, bx, ao, by, bz, g int32
	var bA, bB, E, F, ap, aq, ar, as, at, j, au, p, bC, bD, q, av int32
	var aw, ax, ay, az, aA, aB, aC, G, aD, aE, u, v, aF, aG, H, aH int32
	var bE, aI, bF, aJ, aK, I, aL, bG, bH, k, bI, aM, aN, bJ, bK, bL int32
	var bM, r, aO, aP, aQ, aR, aS, w, aT, aU, J, aV, aW, bN, aX, aY int32
	var bO, x, y, aZ, a0, c, bP, a1, bQ, a2 int32
	_, _, _, _ = bc, bi, bx, bL
	z = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		a2 = z
	}
E:
	m.G0 = b + 80
	return a2
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = bQ
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9308(m, l0)
	a = m.M
	goto c
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP == 0 {
		goto b
	}
	a1 = m.G1
	Fn9465(m)
	a = m.M
	Fn9297(m, a1+60739, c, a1+3054)
	a = m.M
	goto b
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		c = y
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
j:
	I = aJ
	aL = aK
k:
	switch I {
	case 0:
		goto F
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = 0
	aL = bN
	goto k
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		aI = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = bE
H:
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	aJ = 0
	aK = u
	goto j
I:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
e:
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto G
	}
	c = 491
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if t != 0 {
		goto J
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 7323
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, an+68239, b+32)
	a = m.M
	c = 490
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = bu
	goto l
K:
	aJ = 1
	aK = z
	goto j
L:
	s = 489
	if e == 0 {
		c = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = s
	goto a
D:
	if l2 != 0 {
		goto K
	}
	c = 493
	goto a
C:
	if l2 != 0 {
		goto e
	}
	c = 490
	goto a
B:
	a5 = m.G5
	if l2 == a5 {
		goto M
	}
	K = 486
	if l2 == 0 {
		c = K
		goto a
	}
	a6 = m.G1
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+38944)
	a = m.M
	c = K
	goto a
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if h == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = L + 59937
		ba = m.G17
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, L+68239, b)
		a = m.M
		c = 487
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
N:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	A = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if A == 0 {
		c = 487
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	B = m.Env.PyObject_Size(m, A)
	a = m.M
	if B == -1 {
		c = 488
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 58510
		bg = m.G17
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, R+68239, b+16)
		a = m.M
		c = 489
		goto a
	}
	bj = m.G5
	if l == bj {
		am = Q
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		T = B
		e = l
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	T = bk
	e = bm
O:
	n = m.Env.PyLong_FromSsize_t(m, T)
	a = m.M
	if n == 0 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn == bo {
		goto P
	}
	i = 0
	Y = b + 68
	o = e
	Z = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	f = Fn9290(m, o, Y, Z)
	a = m.M
	if i == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if f != 0 {
		goto R
	}
	c = 489
	goto a
P:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	i = D
	Y = b + 64
	o = C
	Z = 3
	goto Q
R:
	bq = m.G26
	if f == bq {
		goto s
	}
	br = m.G14
	if f == br {
		goto s
	}
	bs = m.G5
	if f != bs {
		goto U
	}
s:
	bt = m.G26
	aj = base.B2i32(f == bt)
	goto m
U:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ag {
		aj = ag
		goto m
	}
	x = f
	y = 489
	goto i
J:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		g = t
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+20))
	g = bz
V:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G32
	if bA == bB {
		goto W
	}
	at = b + 68
	j = 0
	au = -2147483646
	p = g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	q = Fn9290(m, p, at, au)
	a = m.M
	if j == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	az = 490
	if q == 0 {
		c = az
		goto a
	}
	aA = Fn9463(m, l0, q, b+76)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aA == 1 {
		goto I
	}
	if aA != 0 {
		c = az
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto e
W:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	at = b + 64
	j = F
	au = 3
	p = E
	goto X
x:
	x = k
	y = 493
	goto i
aa:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		goto b
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aY + 1
	goto b
F:
	bG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if bG == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = m.Env.PyLong_FromSsize_t(m, bH)
	a = m.M
	if k == 0 {
		c = 493
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bI)+24))
	if aM == 0 {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 46743
		bJ = m.G17
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, aN+68239, b+48)
		a = m.M
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = Fn9524(m, aM, bM, k)
	a = m.M
	if r == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aQ = Fn9463(m, l0, r, b+76)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aQ == 1 {
		goto ab
	}
	if aQ != 0 {
		c = 493
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	I = 1
	goto k
ab:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn10327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bY = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 56722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+107279, b)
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
	Fn10121(m, bg+56695, 885, bg+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29282
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+107279, b+32)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[177])))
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
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[178])))
	W = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[180])))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		d = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[180])))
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
	bp = Fn10222(m, l3, ac, b+56, S, b+72, l2, C, bo+56722, S)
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
	bk = Fn10222(m, l3, ac, b+56, P, b+72, l2, C, bj+56722, P)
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
	Fn10121(m, a5+56695, f, a5+1036)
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[181])))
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
	as = Fn10124(m, W)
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
	bP = Fn10119(m, i, bO)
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
	Fn10120(m, i, k, E, l)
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
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[182])))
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
	Fn10120(m, i, k, E, l)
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
func Fn10373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bf, b, c, K, L, n, N, O, bg, D, E, P, Q, R, bh int32
	var bi, k, S, T, U, V, W, X, Y, Z, aa, ab, w, ac, x, bj int32
	var bk, bl, p, ad, bm, F, bn, t, ae, af, bo, bp, bq, ag, f, br int32
	var ah, bs, ai, bt, bu, l, y, aj, bv, bw, G, H, ak, al, am, an int32
	var s, u, ao, ap, bx, by, aq, z, ar, as, at, au, av, aw, bz, ax int32
	var bA, I, bB, ay, bC, bD, d, J, q, az, aA, e, aB, aC, g, bE int32
	var aD, bF, bG, aE, bH, bI, bJ, bK, aF, A, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, j, a2, v, B, a3, a4, a5, a6, a7, a8, a9, C, bL, bM int32
	var bN, ba, bb, bc, bd, be, r int32
	var bO int64
	_, _ = bl, bN
	o = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == o {
		r = o
		goto d
	}
	K = 1
	if K < l2 {
		goto D
	}
	L = K
E:
	n = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if n != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = o
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		a9 = o
		goto i
	}
	r = o
d:
	m.G0 = b + 80
	return r
b:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	be = m.G1
	Fn10121(m, be+87482, 1609, be+1036)
	a = m.M
	r = o
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107899
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+107279, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = a9
	goto d
F:
	bg = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto m
	}
	if l2 == 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
G:
	Q = 1
	if l2 < Q {
		goto I
	}
	R = Q
J:
	bh = m.G1
	bi = Fn10222(m, l3, l1+l2<<2, b+64, c, b+60, R, D, bh+87756, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto K
	}
	if 0 < l2 {
		p = k
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto L
	}
	T = l2
	U = S
M:
	if k == 0 {
		goto l
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto M
	}
	X = V
L:
	if uint32(l2+6) < 7 {
		p = k
		goto e
	}
	Y = X + -1
N:
	if k == 0 {
		goto l
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto N
	}
	p = k
e:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, F, bn)
	a = m.M
	if t == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		f = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	f = t
n:
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[185])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto P
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	l = bt
Q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto R
	}
	if 1073741823 < y {
		goto o
	}
	aj = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G32
	if bv == bw {
		goto S
	}
	s = 0
	u = l
	ao = -2147483646
	ap = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	aq = 0
	z = Fn10105(m, u, ap, ao, aq)
	a = m.M
	if s == aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if z != 0 {
		goto U
	}
	j = 1610
a:
	a2 = m.G1
	Fn10121(m, a2+87482, j, a2+1036)
	a = m.M
	v = 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		r = v
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		r = v
		goto d
	}
	a9 = v
	goto i
D:
	L = l2
	goto E
m:
	if l2 < 1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	p = w
	goto e
I:
	R = l2
	goto J
K:
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107899
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+107279, b)
	a = m.M
	goto b
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	j = 1610
	goto a
s:
	ag = Fn10124(m, F)
	a = m.M
	if ag != 0 {
		f = ag
		goto n
	}
	j = 1610
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
P:
	bu = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	l = bu
	goto Q
t:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	j = a1
	goto a
c:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if h == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		j = J
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		j = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	aZ = 1611
	if aY != 0 {
		j = aZ
		goto a
	}
	a0 = i
	a1 = aZ
	goto t
R:
	if y <= 1073741823 {
		goto Y
	}
	j = 1610
	goto a
S:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
Z:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	s = H
	u = G
	ao = 3
	ap = b + 64
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[185])))
	bA = m.G78
	I = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ay == 0 {
		goto ab
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, I, ax)
	a = m.M
	d = bC
ac:
	J = 1611
	if d == 0 {
		j = J
		goto a
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q != 0 {
		goto ad
	}
	az = 0
	h = az
	i = az
	goto c
ab:
	bD = m.Env.PyObject_GetAttr(m, I, ax)
	a = m.M
	d = bD
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	e = m.Env.PyNumber_Add(m, q, n)
	a = m.M
	if e == 0 {
		h = 0
		i = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	g = m.Env.PyDict_Copy(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = 0
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if aD == 0 {
		goto af
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+14230)
	a = m.M
	if bG != 0 {
		h = e
		i = g
		goto c
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		A = aE
		goto y
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		h = e
		i = g
		goto c
	}
	bI = m.G1
	bJ = m.G24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+53532)
	a = m.M
	h = e
	i = g
	goto c
y:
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
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		v = aO
		goto q
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	v = aQ
	goto q
af:
	aF = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if aF == 0 {
		h = e
		i = g
		goto c
	}
	A = aF
	goto y
Y:
	aR = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 1610
	if aR != 0 {
		j = aS
		goto a
	}
	a0 = f
	a1 = aS
	goto t
}
func Fn10506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 63396
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 107899
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, B+107279, b+16)
	a = m.M
a:
	bd = m.G1
	Fn10402(m, bd+63383, 205, bd+2132)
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
	Fn10376(m, k)
	a = m.M
	Fn10376(m, n)
	a = m.M
	a8 = m.G1
	Fn10402(m, a8+63383, o, a8+2132)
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
	d = Fn10500(m, c, K, K)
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
	bh = Fn10494(m, l3, l1+l2<<2, b+80, b+76, l2, G, bg+63396)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 63396
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 107899
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+107279, b+48)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[188])))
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
	e = Fn10500(m, c, -1, 1)
	a = m.M
	if e == 0 {
		W = C
		goto i
	}
	au = 0
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[188])))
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
	ar = Fn10507(m, bD)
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
	bW = m.Env.PyErr_Format(m, bV, bT+72199, b)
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
	aC = Fn10507(m, bR)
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[189])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[190])))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[191])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[190])))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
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
	aZ = Fn10394(m, x, aX, aY)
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
	aO = Fn10395(m, P)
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
	aS = Fn10395(m, Q)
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
func Fn10542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[194])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 7521
	bp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ah = q + 7868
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
	aj = q + 29282
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, q+107279, b)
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
	Fn10402(m, am+7467, 412, am+2132)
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
	Fn10402(m, a6+7467, i, a6+2132)
	a = m.M
	x = 0
	goto n
i:
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[196])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[190])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[195])))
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
	be = Fn10494(m, l3, l1+l2<<2, b+64, b+56, l2, H, bd+7521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 7521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107899
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+107279, b+32)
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
	ah = q + 8549
	goto H
I:
	ai = 1
	goto J
K:
	aj = q + 107899
	goto L
r:
	ao = Fn10395(m, O)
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
	bA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[190])))
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[195])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[197])))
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
	aw = Fn10395(m, P)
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[198])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[201])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[202])))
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
func Fn11044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 58494
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107899
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+107279, b)
	a = m.M
b:
	bk = m.G1
	Fn10833(m, bk+58382, 239, bk+3421)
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
	af = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[205])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[206])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[205])))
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
	Fn10833(m, bf+58382, j, bf+3421)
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
	aa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[204])))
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
	bo = Fn11022(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, bn+58494, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 58494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107899
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+107279, b+32)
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
	Fn10833(m, ar+58382, 241, ar+3421)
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
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207])))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[208])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[209])))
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
	a1 = bY + 67955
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	bP = m.G34
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	w = Fn10825(m, bQ, b+68, -2147483646, av)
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
	Fn10867(m, w, K, K, K)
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
	aF = Fn10840(m, L)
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
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[211])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if aS == 0 {
		goto aa
	}
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+14230)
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
	D = Fn10825(m, b3, b+68, -2147483647, aN)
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
	a1 = b8 + 53532
	a2 = f
	a3 = b9
	goto W
}
func Fn11080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bM, d, b, bN, bO, ar, bP, bQ, bR, k, as, bS, bT, bU, J, bV int32
	var bW, at, au, K, bX, av, A, L, aw, ax, ay, bY, Z, h, l, bZ int32
	var az, b0, aa, aA, ab, aB, aC, ac, ad, x, aD, ae, aE, aF, b1, b2 int32
	var b3, y, aG, aH, aI, aJ, aK, aL, n, aM, aN, N, aO, aP, aQ, b4 int32
	var af, b5, B, aR, aS, b6, b7, b8, aT, c, b9, aU, ag, ca, aV, cb int32
	var cc, f, O, aW, cd, aX, ce, aY, cf, cg, e, aZ, a0, a1, ch, a2 int32
	var ah, ci, a3, cj, ck, g, cl, a4, cm, a5, cn, co, i, a6, a7, cp int32
	var a8, ai, cq, a9, cr, cs, o, ct, cu, aj, ak, ba, bb, bc, bd, be int32
	var p, z, bf, cv, q, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, P, bu, bv, al, am, an, ao, bw, bx, by, Q, C, D int32
	var E, F, G, H, I, R, S, T, U, V, W, X, bz, bA, r, s int32
	var t, u, v, w, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, j, ap int32
	var cw, bL, Y, aq int32
	_ = bU
	bM = m.G0
	d = bM - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto H
	case 1:
		goto I
	default:
		aq = 0
	}
o:
	m.G0 = d + 32
	return aq
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10844(m, l0)
	a = m.M
	aq = Y
	goto o
a:
	ap = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cw == ap {
		Y = ap
		goto b
	}
	bL = m.G1
	Fn11034(m)
	a = m.M
	Fn10833(m, bL+37302, j, bL+3421)
	a = m.M
	Y = ap
	goto b
c:
	if t == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		j = s
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		j = s
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		j = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = s
	goto a
p:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = R
	s = S
	t = U
	u = V
	v = W
	w = X
	goto c
d:
	if E == 0 {
		r = C
		s = D
		t = F
		u = G
		v = H
		w = I
		goto c
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	X = I
	goto p
q:
	Q = 0
	C = Q
	D = bw
	E = bx
	F = Q
	G = Q
	H = Q
	I = by
	goto d
j:
	bw = an
	bx = ao
	by = 0
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	if N == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	aQ = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[207])))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[212])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if B == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		c = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aR + 1
	c = B
s:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[205])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto K
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ag, aU)
	a = m.M
	f = cb
L:
	O = 368
	aW = 0
	if f != 0 {
		goto M
	}
	aZ = 0
N:
	al = aZ
	am = 0
t:
	C = al
	D = O
	E = n
	F = aW
	G = 0
	H = am
	I = c
	goto d
e:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Y = aI
		goto b
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Y = aK
	goto b
v:
	aE = m.T0[ae].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aE != 0 {
		aL = aE
		n = x
		aM = aD
		aN = ae
		goto r
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		y = x
		goto e
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn10856(m, aF, b2)
	a = m.M
	if b3 != 0 {
		goto O
	}
	an = 369
	ao = x
	goto j
l:
	bZ = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z != bZ {
		goto P
	}
	if az <= l {
		y = h
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0+l<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		aC = aA
		ac = aa
		goto w
	}
	ad = aa
x:
	aL = ad
	n = h
	aM = l + 1
	aN = 0
	goto r
I:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	if l2 != 0 {
		goto Q
	}
	bw = 368
	bx = L
	by = aw
	goto q
H:
	bO = m.G5
	if l2 == bO {
		goto R
	}
	ar = 368
	if l2 == 0 {
		j = ar
		goto a
	}
	bP = m.G1
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+38944)
	a = m.M
	j = ar
	goto a
R:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		as = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = as + 99089
		bS = m.G43
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, as+10711, d)
		a = m.M
		j = 369
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G11
	if J == bV {
		goto S
	}
	bW = m.G13
	if J != bW {
		goto T
	}
S:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		Z = J
		h = k
		l = at
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	Z = J
	h = k
	l = at
	goto l
T:
	K = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if K == 0 {
		j = 369
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if av != 0 {
		x = K
		aD = -1
		ae = av
		goto v
	}
	A = 0
	R = A
	S = 369
	T = K
	U = A
	V = A
	W = A
	X = A
	goto p
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay != 0 {
		x = L
		aD = ax
		ae = ay
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Z = bY
	h = L
	l = ax
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto x
P:
	if az <= l {
		y = h
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto x
	}
	aC = aB
	ac = ab
	goto w
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = x
	goto e
y:
	an = 368
	ao = n
	goto j
J:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto U
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aS, b7)
	a = m.M
	if b8 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aT = Fn10840(m, af)
	a = m.M
	if aT == 0 {
		goto y
	}
	c = aT
	goto s
K:
	cc = m.Env.PyObject_GetAttr(m, ag, aU)
	a = m.M
	f = cc
	goto L
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[205])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto W
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, ah, a2)
	a = m.M
	g = cj
X:
	if g != 0 {
		goto Y
	}
	al = 0
	am = e
	goto t
M:
	cd = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[213])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aY == 0 {
		goto Z
	}
	cf = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, aX)
	a = m.M
	e = cf
aa:
	if e != 0 {
		goto V
	}
	aZ = f
	goto N
Z:
	cg = m.Env.PyObject_GetAttr(m, f, aX)
	a = m.M
	e = cg
	goto aa
W:
	ck = m.Env.PyObject_GetAttr(m, ah, a2)
	a = m.M
	g = ck
	goto X
Y:
	cl = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[205])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a5 == 0 {
		goto ab
	}
	cn = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	i = cn
ac:
	if i == 0 {
		al = g
		am = e
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cp = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[213])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a9 == 0 {
		goto ad
	}
	cr = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ai, a8)
	a = m.M
	o = cr
ae:
	if o != 0 {
		goto af
	}
	C = 0
	D = O
	E = n
	F = aW
	G = i
	H = e
	I = c
	goto d
ab:
	co = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	i = co
	goto ac
ad:
	cs = m.Env.PyObject_GetAttr(m, ai, a8)
	a = m.M
	o = cs
	goto ae
af:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G32
	if ct == cu {
		goto ag
	}
	be = d + 16 | 4
	p = 0
	z = c
	bf = -2147483648
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	cv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[214])))
	if q == 0 {
		C = o
		D = O
		E = n
		F = p
		G = i
		H = e
		I = z
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ai:
	bh = m.Env.PyObject_Vectorcall(m, z, be, bf, q)
	a = m.M
	if p == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if bh == 0 {
		an = O
		ao = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aq = bh
	goto o
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	be = d + 16
	p = ak
	z = aj
	bf = 1
	goto ah
}
func Fn11822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bM = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+107279, b)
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
	Fn11768(m, aN+92415, 73, aN+934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, v+107279, b+32)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[217])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[217])))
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
	aW = Fn11808(m, l3, P, b+56, b+72, l2, s, aV+92543)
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
	aR = Fn11808(m, l3, P, b+56, b+72, l2, s, aQ+92543)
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
	Fn11768(m, aE+92415, 74, aE+934)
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
	bw = Fn11823(m, d, c)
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
	bC = Fn11825(m, d, c)
	a = m.M
	e = bC
	goto a
ac:
	bx = m.G38
	if as != bx {
		goto c
	}
	by = Fn11824(m, d, c)
	a = m.M
	e = by
	goto a
ad:
	bD = m.G42
	if at != bD {
		goto c
	}
	bE = Fn11826(m, d, c)
	a = m.M
	e = bE
	goto a
}
func Fn11827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 96151
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+107279, b)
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
	Fn11768(m, aR+96115, 76, aR+934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 96151
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+107279, b+32)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[217])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[217])))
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
	a0 = Fn11808(m, l3, P, b+56, b+72, l2, s, aZ+96151)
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
	aV = Fn11808(m, l3, P, b+56, b+72, l2, s, aU+96151)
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
	Fn11768(m, aI+96115, 77, aI+934)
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
	bz = Fn11828(m, d, c)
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
	bE = Fn11830(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bA = m.G38
	if aw != bA {
		goto b
	}
	bB = Fn11829(m, d, c)
	a = m.M
	e = bB
	goto a
ad:
	bF = m.G42
	if ax != bF {
		goto b
	}
	bG = Fn11831(m, d, c)
	a = m.M
	e = bG
	goto a
}
func Fn12213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 89271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29282
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+107279, b)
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
	Fn11890(m, bh+89110, 731, bh+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 89271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29282
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+107279, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[220])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[220])))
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
	aj = Fn12097(m, g, p)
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
	bq = Fn12076(m, l3, U, b+56, b+72, l2, B, bp+89271)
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
	bl = Fn12076(m, l3, U, b+56, b+72, l2, B, bk+89271)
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
	Fn11849(m, h)
	a = m.M
	Fn11849(m, i)
	a = m.M
	Fn11849(m, j)
	a = m.M
	a7 = m.G1
	Fn11890(m, a7+89110, k, a7+1278)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[221])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[222])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[223])))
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
	au = Fn11897(m, R)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[224])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[224])))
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
	s = Fn12107(m, d, r)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[225])))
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
	aX = Fn12178(m, s, t)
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
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[224])))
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
func Fn12304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bj, b, bk, O, P, ac, bl, bm, j, E, bn, bo, bp, F, ad int32
	var c, bq, ae, br, af, bs, G, bt, bu, bv, ag, ah, bw, e, ai, bx int32
	var k, by, bz, f, bA, bB, aj, ak, bC, al, bD, am, bE, bF, d, an int32
	var bG, bH, bI, ao, Q, ap, aq, ar, as, bJ, bK, bL, bM, bN, at, au int32
	var bO, bP, z, R, bQ, S, H, av, h, bR, aw, bS, ax, bT, bU, l int32
	var I, ay, T, n, az, aA, bV, aB, J, bW, bX, bY, aC, i, aD, aE int32
	var bZ, b0, aF, b1, g, aG, b2, b3, aH, b4, b5, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, U, V, o, b6, b7, A, aS, aT, b8, b9, W int32
	var X, aU, aV, aW, aX, aY, Y, B, aZ, C, a0, a1, a2, a3, Z, s int32
	var a4, a5, t, u, a6, a7, a8, a9, v, w, x, p, y, ba, K, L int32
	var bb, bc, q, r, bd, be, N, bf, bg, bh, D int32
	var ca, cb, cc, bi, aa int64
	_, _ = bp, bv
	ab = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bk = m.G1
	ca = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == ab {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 29480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 107899
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+107279, b)
	a = m.M
a:
	bh = m.G1
	Fn11890(m, bh+29458, 1980, bh+1278)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
m:
	ai = 0
	if e != 0 {
		goto D
	}
	t = 0
	u = 1992
b:
	a6 = 0
	a7 = t
	a8 = u
E:
	a9 = 0
	v = a6
	w = a9
	x = a7
	p = a9
	y = a8
c:
	Fn11849(m, w)
	a = m.M
	Fn11849(m, x)
	a = m.M
	Fn11849(m, v)
	a = m.M
	ba = m.G1
	Fn11890(m, ba+29458, y, ba+1278)
	a = m.M
	if e == 0 {
		q = p
		r = ai
		goto f
	}
	K = p
	L = ai
F:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		q = K
		r = L
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		q = K
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = K
	r = L
f:
	if q == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		D = r
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		D = r
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		D = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = r
	goto d
G:
	bw = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bw
	goto m
H:
	if j == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[227])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto G
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bs
	goto m
k:
	if l2 != 1 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto h
l:
	bl = m.G1
	bm = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, O, bl+29480)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto H
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 29480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107899
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, E+107279, b+32)
	a = m.M
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto l
D:
	bx = m.G5
	if e != bx {
		goto K
	}
	k = 1994
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[230])))
	f = Fn11885(m, bz)
	a = m.M
	if f == 0 {
		Z = k
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G33
	if bA != bB {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		o = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	o = c
o:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[231])))
	A = m.Env.PyUnicode_Format(m, b7, o)
	a = m.M
	if A == 0 {
		a6 = o
		a7 = f
		a8 = k
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = m.G32
	if b8 == b9 {
		goto M
	}
	aY = b + 68
	Y = 0
	B = f
	aZ = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	C = Fn11883(m, B, aY, aZ)
	a = m.M
	Fn11849(m, Y)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C != 0 {
		goto O
	}
	Z = k
n:
	t = 0
	u = Z
	goto b
O:
	s = 0
	Fn11924(m, C, s, s, s)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		t = s
		u = k
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		t = s
		u = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	u = k
	goto b
K:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[224])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if am == 0 {
		goto P
	}
	bE = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bE
Q:
	an = 1995
	if d == 0 {
		Z = an
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G27
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[228])))
	if bG != bH {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q&1 == 0 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto S
	}
	h = d
j:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[229])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ax == 0 {
		goto T
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = bT
U:
	I = 1996
	if l != 0 {
		goto V
	}
	ay = 0
	U = ay
	V = ay
s:
	v = U
	w = 0
	x = V
	p = h
	y = I
	goto c
L:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		o = ak
		goto o
	}
	t = f
	u = k
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bF
	goto Q
t:
	if 1073741823 < S {
		h = H
		goto j
	}
	av = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		h = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = H
	goto j
e:
	if z != 0 {
		goto W
	}
	R = 0
	v = R
	w = d
	x = R
	p = R
	y = an
	goto c
X:
	bP = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	z = bP
	goto e
i:
	bO = m.Env.PyNumber_Rshift(m, d, ao)
	a = m.M
	z = bO
	goto e
R:
	ar = Q & 2
	as = int32(uint32(Q) >> 3)
	if as == 1 {
		goto Y
	}
	if as != 2 {
		goto Z
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bi = cb<<30 | cc
	if ar != 0 {
		goto aa
	}
	aa = bi
ab:
	if aa < 0 {
		goto i
	}
	bJ = m.Env.PyLong_FromLongLong(m, int64(uint64(aa)>>32))
	a = m.M
	z = bJ
	goto e
S:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	S = aq
	H = d
	goto t
Y:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar != 0 {
		goto ac
	}
	au = at
ad:
	if 0 <= au {
		goto X
	}
	goto i
Z:
	bK = m.G27
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+48))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	z = bN
	goto e
aa:
	aa = 0 - bi
	goto ab
ac:
	au = 0 - at
	goto ad
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bQ
	H = z
	goto t
T:
	bU = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = bU
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	n = Fn11883(m, l, b+68, -2147483647)
	a = m.M
	if n == T {
		U = T
		V = l
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bV = m.G1
	aB = 0
	J = m.Env.PyObject_Str(m, n)
	a = m.M
	if J == 0 {
		v = 0
		w = n
		x = aB
		p = h
		y = I
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[232])))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bY = m.G33
	if bX == bY {
		i = J
		goto v
	}
	aC = Fn12077(m, J, bW)
	a = m.M
	if aC != 0 {
		i = aC
		goto v
	}
	v = 0
	w = n
	x = aB
	p = h
	y = I
	goto c
v:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G33
	if bZ != b0 {
		goto ae
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		g = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
	g = e
x:
	aG = 0
	if g != 0 {
		goto af
	}
	U = aG
	V = i
	goto s
ae:
	b1 = m.Env.PyObject_Str(m, e)
	a = m.M
	g = b1
	goto x
af:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	aN = Fn12120(m, b+64, 3, b4+b5+1, aI<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aI)>>(uint(aL)%32))&aM|(aH<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aH)>>(uint(aL)%32))&aM))
	a = m.M
	if aN == 0 {
		v = aG
		w = g
		x = i
		p = h
		y = I
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	K = h
	L = aN
	goto F
M:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aV {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aV + 1
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aY = b + 64
	Y = X
	B = W
	aZ = 2
	goto N
}
func Fn12617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aQ, d, aR, A, B, S, aS, aT, n, v, aU, aV, aW, w, T int32
	var c, U, x, V, aX, W, X, i, aY, y, aZ, a0, a1, Y, Z, C int32
	var a2, aa, ab, ac, ad, ae, af, b, a3, ag, a4, ah, a5, a6, D, h int32
	var a7, ai, a8, aj, a9, ba, E, bb, ak, bc, al, bd, be, F, am, bf int32
	var G, bg, q, an, ao, bh, bi, bj, ap, j, bk, aq, bl, ar, bm, bn int32
	var H, as, at, bo, au, bp, av, bq, br, I, bs, aw, bt, ax, bu, bv int32
	var J, bw, ay, bx, az, by, bz, K, bA, aA, bB, aB, bC, bD, L, bE int32
	var aC, bF, aD, bG, bH, N, bI, aE, bJ, aF, bK, bL, O, bM, aG, bN int32
	var aH, bO, bP, P, bQ, aI, bR, aJ, bS, bT, Q, r, bU, bV, bW, bX int32
	var aK, s, bY, bZ, b0, b1, k, t, e, f, g, aL, l, o, aM, aN int32
	var z, aO, aP, u int32
	var b2, p int64
	_, _, _ = aW, aY, a1
	R = 0
	aQ = m.G0
	d = aQ - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	aR = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = b2
	if l3 == R {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 42161
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 107899
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+107279, d)
	a = m.M
b:
	af = m.G1
	Fn12561(m, af+42148, 15, af+2304)
	a = m.M
	u = 0
d:
	m.G0 = d + 80
	return u
c:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z == 0 {
		u = l
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		u = l
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		u = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = l
	goto d
a:
	Fn12551(m, g)
	a = m.M
	aL = m.G1
	Fn12561(m, aL+42148, e, aL+2304)
	a = m.M
	l = 0
	o = f
	goto c
i:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[237])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto p
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	D = a5
q:
	h = 0
	if D != 0 {
		goto r
	}
	e = 16
	f = b
	g = h
	goto a
j:
	C = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aa = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, x, C)
	a = m.M
	if aa != 0 {
		b = aa
		goto i
	}
	ab = 15
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		e = ab
		f = ac
		g = C
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	e = ab
	f = ae
	g = C
	goto a
s:
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
e:
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[235])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[236])))
	if V < 1 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aX != 60 {
		goto j
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[236]))) = X
	i = *(*int32)(unsafe.Add(a, uint32(W+1039236+X<<2)+472))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	aY = m.Env.PyObject_Init(m, i, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
	goto i
f:
	if l2 != 1 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	c = w
	goto e
g:
	aS = m.G1
	aT = Fn12618(m, l3, l1+l2<<2, d+64, d+76, l2, A, aS+42161)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aT < 0 {
		goto s
	}
	if l2 != 0 {
		c = n
		goto e
	}
	if n != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v + 42161
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v + 107899
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+107279, d+32)
	a = m.M
	goto b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	goto g
p:
	a6 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	D = a6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[238])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto v
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	E = a9
w:
	if E != 0 {
		goto x
	}
	e = 17
	f = b
	g = h
	goto a
v:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	E = ba
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	bb = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[239])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if al == 0 {
		goto y
	}
	bd = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	F = bd
z:
	if F != 0 {
		goto A
	}
	e = 18
	f = b
	g = h
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	F = be
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[240])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[241])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if q == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		j = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
	j = q
k:
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[242])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto C
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	H = bm
D:
	if H != 0 {
		goto E
	}
	e = 19
	f = b
	g = j
	goto a
B:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bh = m.G20
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto F
	}
	e = 19
	f = b
	g = h
	goto a
l:
	ap = Fn12571(m, G)
	a = m.M
	if ap != 0 {
		j = ap
		goto k
	}
	e = 19
	f = b
	g = h
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
C:
	bn = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	H = bn
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[243])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto G
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	I = bq
H:
	if I != 0 {
		goto I
	}
	e = 20
	f = b
	g = h
	goto a
G:
	br = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	I = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[244])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto J
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	J = bu
K:
	if J != 0 {
		goto L
	}
	e = 21
	f = b
	g = h
	goto a
J:
	bv = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	J = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[245])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto M
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	K = by
N:
	if K != 0 {
		goto O
	}
	e = 22
	f = b
	g = h
	goto a
M:
	bz = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	K = bz
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[246])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto P
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	L = bC
Q:
	if L != 0 {
		goto R
	}
	e = 23
	f = b
	g = h
	goto a
P:
	bD = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	L = bD
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	bE = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[247])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aD == 0 {
		goto S
	}
	bG = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	N = bG
T:
	if N != 0 {
		goto U
	}
	e = 24
	f = b
	g = h
	goto a
S:
	bH = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	N = bH
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[248])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto V
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	O = bK
W:
	if O != 0 {
		goto X
	}
	e = 25
	f = b
	g = h
	goto a
V:
	bL = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	O = bL
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[249])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aH == 0 {
		goto Y
	}
	bO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	P = bO
Z:
	if P != 0 {
		goto aa
	}
	e = 26
	f = b
	g = h
	goto a
Y:
	bP = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	P = bP
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bQ = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[250])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aJ == 0 {
		goto ab
	}
	bS = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	Q = bS
ac:
	if Q != 0 {
		goto ad
	}
	e = 27
	f = b
	g = h
	goto a
ab:
	bT = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	Q = bT
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	r = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251])))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[252])))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[253])))
	aK = Fn12567(m, r+912072, bU, b, bV, bW, bX)
	a = m.M
	if aK == 0 {
		e = 29
		f = b
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[254])))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	k = Fn12567(m, s+912088, bY, b, bZ, b0, b1)
	a = m.M
	if k == 0 {
		e = 66
		f = b
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= t {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	if t == 1073741823 {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		l = k
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	o = b
	goto c
}
