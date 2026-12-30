//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p112"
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
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 69843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29034
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+105968, b)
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
	Fn277(m, bc+69839, 73, bc+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 69843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29034
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, G+105968, b+32)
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
	bl = Fn410(m, l3, ag, b+64, P, b+56, l2, u, bk+69843, P)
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
	bg = Fn410(m, l3, ag, b+64, L, b+56, l2, u, bf+69843, L)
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
	Fn277(m, bT+69839, r, q)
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
	bD = Fn411(m, j, h)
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
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bG = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 55903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106588
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+105968, b)
	a = m.M
b:
	aV = m.G1
	Fn277(m, aV+55899, 879, aV+2009)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[94])))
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
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[96])))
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
	aZ = Fn410(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aY+55903, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 55903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106588
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+105968, b+32)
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
	Fn277(m, aQ+55899, A, aQ+2009)
	a = m.M
	goto u
a:
	aN = m.G1
	Fn277(m, aN+55899, k, aN+2009)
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
	Fn277(m, ap+55899, 882, ap+2009)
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
	Fn277(m, ao+55899, 882, ao+2009)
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
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[98])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[94])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[98])))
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
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a3, b, T, u, U, D, V, E, W, F, X, G, a4, a5, H int32
	var Y, I, Z, J, aa, v, a6, a7, a8, K, a9, ba, ab, ac, L, N int32
	var bb, O, P, l, n, bc, bd, be, bf, ad, c, ae, bg, bh, bi, af int32
	var bj, ag, bk, bl, d, ah, bm, r, bn, bo, bp, Q, bq, br, bs, bt int32
	var bu, bv, bw, bx, ai, aj, f, ak, al, by, g, am, bz, bA, h, an int32
	var ao, ap, aq, ar, as, bB, at, bC, au, bD, bE, e, bF, av, bG, aw int32
	var bH, bI, ax, bJ, bK, bL, bM, ay, az, w, aA, aB, aC, aD, aE, aF int32
	var o, aG, aH, p, q, aI, aJ, aK, aL, aM, aN, aO, R, aP, i, j int32
	var aQ, aR, k, x, aS, aT, y, aU, aV, s, z, bN, bO, bP, A, aW int32
	var aX, B, aY, aZ, C, a0, a1, a2, t int32
	var bQ, bR int64
	_, _ = a8, bP
	S = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l3 == S {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto r
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29034
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+105968, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	a2 = m.G1
	Fn1329(m, a2+536, 346, a2+2799)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29034
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+105968, b+32)
	a = m.M
	goto b
F:
	s = n + 2
	goto a
G:
	s = n + 3
	goto a
H:
	s = l2 + N
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
I:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[101])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ag == 0 {
		goto J
	}
	bk = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = bk
K:
	ah = 0
	if d != 0 {
		goto L
	}
	p = 0
	q = ah
u:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aO = m.G1
	Fn1329(m, aO+536, 355, aO+2799)
	a = m.M
	R = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == R {
		k = R
		goto m
	}
	i = aP
	j = R
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		k = j
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		k = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		t = k
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		t = k
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto d
w:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		P = l2
		goto M
	}
	L = b + 64 + l2<<2
	N = 0
N:
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if bb == 0 {
		goto H
	}
	O = N + 1
	if ac^O != 3 {
		L = L + 4
		N = O
		goto N
	}
	P = l2 + O
M:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 64 + P<<2
	n = P
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		s = n
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto P
	}
	s = n + 1
	goto a
C:
	K = 0
	a9 = m.G1
	ba = Fn1404(m, l3, U, b+80, K, b+64, l2, u, a9+563, K)
	a = m.M
	if ba < K {
		goto b
	}
	goto w
r:
	if l2 != 3 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto e
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = 0
	a4 = m.G1
	a5 = Fn1404(m, l3, U, b+80, G, b+64, l2, u, a4+563, G)
	a = m.M
	if a5 < G {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto s
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto t
P:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto G
	}
	ad = n + 4
	if ad != 3 {
		l = l + 16
		n = ad
		goto O
	}
	goto e
J:
	bl = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = bl
	goto K
L:
	bm = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	bn = m.G5
	if r != bn {
		goto W
	}
	bo = m.G5
	bp = m.G26
	if d != bo {
		goto g
	}
	f = bp
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	by = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[103])))
	if g == 0 {
		p = f
		q = ah
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
X:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[104])))
	h = m.Env.PyObject_VectorcallMethod(m, bA, b+80, int32(-2147483645), g)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto z
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto A
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if h == 0 {
		goto Y
	}
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[105])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if au == 0 {
		goto Z
	}
	bD = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	e = bD
aa:
	if e == 0 {
		goto o
	}
	bF = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[106])))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+64))
	if aw == 0 {
		goto ab
	}
	bH = m.G1
	bI = m.Env.Py_EnterRecursiveCall(m, bH+14034)
	a = m.M
	if bI != 0 {
		goto p
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, e, av, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		w = ax
		goto B
	}
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ != 0 {
		goto p
	}
	bK = m.G1
	bL = m.G24
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+52893)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aF = m.G1
	Fn1329(m, aF+536, 356, aF+2799)
	a = m.M
	o = 0
q:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		i = c
		j = o
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		i = c
		j = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = c
	j = o
	goto f
g:
	aj = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if aj != 0 {
		f = aj
		goto h
	}
	p = 0
	q = d
	goto u
W:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G25
	if Q == bq {
		goto g
	}
	br = m.G27
	if Q != br {
		goto ac
	}
	bs = m.G26
	if d == r {
		f = bs
		goto h
	}
	goto g
ac:
	bt = m.G33
	if Q != bt {
		goto g
	}
	bu = m.G26
	if d == r {
		f = bu
		goto h
	}
	bv = m.G14
	bw = m.G26
	bx = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	if bx != 0 {
		goto ad
	}
	ai = bv
ae:
	f = ai
	goto h
ad:
	ai = bw
	goto ae
Y:
	aC = m.G1
	Fn1329(m, aC+536, 355, aC+2799)
	a = m.M
	i = c
	j = 0
	goto f
Z:
	bE = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	e = bE
	goto aa
B:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		o = w
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		o = w
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = w
	goto q
ab:
	ay = 0
	az = m.Env.PyObject_Call(m, e, av, ay)
	a = m.M
	if az == ay {
		goto p
	}
	w = az
	goto B
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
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
	aG = n + 29034
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+105968, b)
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
	Fn1537(m, aN+12582, 139, aN+1088)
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
	Fn1522(m, g)
	a = m.M
	Fn1522(m, h)
	a = m.M
	bb = m.G1
	Fn1537(m, bb+12582, i, bb+1088)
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
	aR = Fn1585(m, d, e)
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
	aP = Fn1539(m, W)
	a = m.M
	if aP == 0 {
		goto t
	}
	e = aP
	goto m
d:
	aC = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[110])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[111])))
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
	bo = Fn1584(m, l3, l1+l2<<2, b+64, b+96, l2, H, bn+12596)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106588
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, t+105968, b+32)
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
	aG = n + 106588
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	bR = m.G34
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	q = Fn1564(m, bS, b+68, -2147483647)
	a = m.M
	if q == X {
		goto n
	}
	Fn1586(m, q)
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
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[110])))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[112])))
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
	a2 = Fn1539(m, Z)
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
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bc, b, d, J, K, i, L, N, bd, E, F, O, P, Q, be int32
	var bf, j, R, S, T, U, V, W, X, Y, Z, aa, x, ab, y, bg int32
	var bh, bi, c, bj, ac, bk, bl, bm, p, bn, ad, bo, ae, bp, bq, af int32
	var ag, ah, ai, br, aj, bs, bt, bu, q, bv, ak, bw, al, bx, by, am int32
	var an, ao, ap, bz, aq, bA, bB, bC, r, bD, ar, bE, as, bF, bG, at int32
	var au, av, aw, s, bH, bI, bJ, ax, ay, az, z, G, bK, bL, bM, aA int32
	var aB, bN, bO, k, aC, aD, bP, aE, bQ, aF, bR, bS, e, aG, aH, g int32
	var bT, aI, H, bU, bV, aJ, bW, bX, bY, bZ, aK, A, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, h, l, n, aU, aV, B, C, aW, aX, f, aY int32
	var I, aZ, v, w, a0, a1, u, a2, a3, a4, a5, a6, D, b0, b1, b2 int32
	var a7, a8, a9, ba, bb, t int32
	var b3 int64
	_, _ = bi, b2
	o = 0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == o {
		t = o
		goto d
	}
	J = 1
	if J < l2 {
		goto z
	}
	K = J
A:
	i = m.Env.PyTuple_FromArray(m, l1+4, K+-1)
	a = m.M
	if i != 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		t = o
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		a6 = o
		goto g
	}
	t = o
d:
	m.G0 = b + 80
	return t
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	bb = m.G1
	Fn2260(m, bb+11562, 418, bb+777)
	a = m.M
	t = o
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 106588
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, D+105968, b+32)
	a = m.M
	goto b
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = a6
	goto d
B:
	bd = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto k
	}
	if l2 == 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
C:
	P = 1
	if l2 < P {
		goto E
	}
	Q = P
F:
	be = m.G1
	bf = Fn2349(m, l3, l1+l2<<2, b+64, d, b+60, Q, E, be+11825, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf < 0 {
		goto G
	}
	if 0 < l2 {
		c = j
		goto e
	}
	R = (1 - l2) & 7
	if R == 0 {
		W = l2
		goto H
	}
	S = l2
	T = R
I:
	if j == 0 {
		goto j
	}
	U = S + 1
	V = T + -1
	if V != 0 {
		S = U
		T = V
		goto I
	}
	W = U
H:
	if uint32(l2+6) < 7 {
		c = j
		goto e
	}
	X = W + -1
J:
	if j == 0 {
		goto j
	}
	Y = X + 8
	if Y != 0 {
		X = Y
		goto J
	}
	c = j
e:
	bj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[115])))
	bk = m.Env.PyDict_Pop(m, d, ac, b+64)
	a = m.M
	if bk != 0 {
		goto K
	}
	bl = m.G21
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetObject(m, bm, ac)
	a = m.M
	f = 419
a:
	aY = m.G1
	Fn2260(m, aY+11562, f, aY+777)
	a = m.M
	I = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == I {
		u = I
		goto f
	}
	v = aZ
	w = I
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		u = w
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		u = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = w
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		t = u
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		t = u
		goto d
	}
	a6 = u
	goto g
z:
	K = l2
	goto A
k:
	if l2 < 1 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
E:
	Q = l2
	goto F
G:
	if j == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106588
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+105968, b)
	a = m.M
	goto b
K:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		f = 419
		goto a
	}
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[116])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ae == 0 {
		goto N
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, p)
	a = m.M
	af = bp
O:
	ag = 0
	if ag <= af {
		goto P
	}
	h = p
	l = 419
	n = ag
c:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if n == 0 {
		f = l
		goto a
	}
	B = l
	C = n
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		f = B
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = B
	goto a
N:
	bq = m.Env.PyObject_SetAttr(m, c, ad, p)
	a = m.M
	af = bq
	goto O
o:
	f = 422
	goto a
P:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	br = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	bs = m.Env.PyDict_Pop(m, d, aj, b+64)
	a = m.M
	if bs == 0 {
		bt = m.G21
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		m.Env.PyErr_SetObject(m, bu, aj)
		a = m.M
		f = 420
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		f = 420
		goto a
	}
	bv = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if al == 0 {
		goto R
	}
	bx = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, q)
	a = m.M
	am = bx
S:
	an = 0
	if an <= am {
		goto T
	}
	h = q
	l = 420
	n = an
	goto c
R:
	by = m.Env.PyObject_SetAttr(m, c, ak, q)
	a = m.M
	am = by
	goto S
T:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bz = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[119])))
	bA = m.Env.PyDict_Pop(m, d, aq, b+64)
	a = m.M
	if bA == 0 {
		bB = m.G21
		bC = *(*int32)(unsafe.Add(a, uint32(bB)))
		m.Env.PyErr_SetObject(m, bC, aq)
		a = m.M
		f = 421
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		f = 421
		goto a
	}
	bD = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[120])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if as == 0 {
		goto U
	}
	bF = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, r)
	a = m.M
	at = bF
V:
	au = 0
	if au <= at {
		goto W
	}
	h = r
	l = 421
	n = au
	goto c
U:
	bG = m.Env.PyObject_SetAttr(m, c, ar, r)
	a = m.M
	at = bG
	goto V
W:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		bH = m.G1
		bI = m.G6
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		m.Env.PyErr_SetString(m, bJ, bH+52740)
		a = m.M
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = b + 68
	az = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	G = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	if G != bK {
		goto Y
	}
	aA = 24
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(z+aA)))
	if aB == 0 {
		goto s
	}
	bN = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ay, -2147483646, 0)
	a = m.M
	k = bN
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if k == 0 {
		goto o
	}
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aF == 0 {
		goto ab
	}
	bR = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, k, aE)
	a = m.M
	e = bR
ac:
	if e != 0 {
		goto ad
	}
	h = k
	l = 422
	n = 0
	goto c
s:
	bO = m.Env.PyObject_VectorcallDict(m, z, ay, int32(-2147483646), int32(0))
	a = m.M
	k = bO
	goto aa
Y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if bL&8 == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aA = bM
	goto Z
ab:
	bS = m.Env.PyObject_GetAttr(m, k, aE)
	a = m.M
	e = bS
	goto ac
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, d)
	a = m.M
	if g == 0 {
		B = 422
		C = e
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if aI == 0 {
		goto ae
	}
	H = 422
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+14034)
	a = m.M
	if bV != 0 {
		h = g
		l = H
		n = e
		goto c
	}
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, e, i, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		A = aJ
		goto v
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		h = g
		l = H
		n = e
		goto c
	}
	bX = m.G1
	bY = m.G24
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+52893)
	a = m.M
	h = g
	l = H
	n = e
	goto c
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		v = c
		w = aR
		goto l
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	v = c
	w = aT
	goto l
ae:
	aK = m.Env.PyObject_Call(m, e, i, g)
	a = m.M
	if aK != 0 {
		A = aK
		goto v
	}
	h = g
	l = 422
	n = e
	goto c
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29034
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+105968, b)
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
	Fn2260(m, a2+64182, 508, a2+777)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29034
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+105968, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[126])))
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
	Fn2260(m, ai+64182, 510, ai+777)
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
	ba = Fn2349(m, l3, V, b+64, J, b+80, l2, r, a9+64411, J)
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
	a5 = Fn2349(m, l3, V, b+64, F, b+80, l2, r, a4+64411, F)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127])))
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
	Fn2260(m, aN+64182, aK, aN+777)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[128])))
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
	Fn2260(m, aJ+64182, Q, aJ+777)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[129])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2385(m, n, ao)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[130])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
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
	Fn2260(m, aI+64182, 512, aI+777)
	a = m.M
	goto v
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29034
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+105968, b)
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
	Fn2260(m, a2+64374, 528, a2+777)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29034
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+105968, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[126])))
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
	Fn2260(m, ai+64374, 530, ai+777)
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
	ba = Fn2349(m, l3, V, b+64, J, b+80, l2, r, a9+64411, J)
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
	a5 = Fn2349(m, l3, V, b+64, F, b+80, l2, r, a4+64411, F)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127])))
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
	Fn2260(m, aN+64374, aK, aN+777)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[128])))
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
	Fn2260(m, aJ+64374, Q, aJ+777)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[129])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2385(m, n, ao)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[130])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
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
	Fn2260(m, aI+64374, 532, aI+777)
	a = m.M
	goto v
}
func Fn2423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29034
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+105968, b)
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
	Fn2260(m, a2+64093, 540, a2+777)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29034
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+105968, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[126])))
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
	Fn2260(m, ai+64093, 542, ai+777)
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
	ba = Fn2349(m, l3, V, b+64, J, b+80, l2, r, a9+64411, J)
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
	a5 = Fn2349(m, l3, V, b+64, F, b+80, l2, r, a4+64411, F)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127])))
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
	Fn2260(m, aN+64093, aK, aN+777)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[128])))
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
	Fn2260(m, aJ+64093, Q, aJ+777)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[129])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2385(m, n, ao)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[130])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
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
	Fn2260(m, aI+64093, 544, aI+777)
	a = m.M
	goto v
}
func Fn2729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, U, a8, u, V, F, W, G, X, H, a9, ba, I, Y, J int32
	var Z, v, bb, bc, bd, K, be, bf, aa, L, N, ab, bg, ac, ad, O int32
	var l, n, bh, bi, bj, bk, ae, d, e, P, bl, af, bm, ag, bn, bo int32
	var o, ah, ai, bp, f, aj, bq, br, ak, bs, al, bt, bu, am, an, ao int32
	var q, bv, Q, g, bw, ap, R, aq, S, ar, bx, h, i, j, by, as int32
	var bz, at, bA, bB, c, bC, bD, au, w, av, bE, bF, bG, aw, x, ax int32
	var ay, bH, bI, bJ, bK, T, az, bL, bM, bN, r, aA, aB, aC, aD, aE int32
	var y, z, aF, aG, k, A, aH, aI, B, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, p, aY, aZ, a0, a1, s, C, bO int32
	var bP, bQ, D, a2, a3, E, a4, a5, a6, t int32
	var bR int64
	_, _ = bd, bQ
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto p
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 57551
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29034
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+105968, b)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a6 = m.G1
	Fn2583(m, a6+57529, 233, a6+2886)
	a = m.M
	t = 0
g:
	m.G0 = b + 96
	return t
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 57551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29034
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, C+105968, b+32)
	a = m.M
	goto e
C:
	s = l + 2
	goto c
D:
	s = l + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bl = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[134])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ag == P {
		goto E
	}
	bn = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	o = bn
F:
	if o != 0 {
		goto G
	}
	k = 240
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	aL = m.G1
	Fn2583(m, aL+57529, k, aL+2886)
	a = m.M
	p = 0
r:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if d == 0 {
		t = p
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		t = p
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		t = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = p
	goto g
t:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto H
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
I:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if bg == 0 {
		s = L
		goto c
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto I
	}
	O = ac
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	l = O
	n = b + 72 + O<<2
J:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if bh == 0 {
		s = l
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bi != 0 {
		goto K
	}
	s = l + 1
	goto c
z:
	K = 0
	be = m.G1
	bf = Fn2685(m, l3, V, b+56, K, b+72, l2, u, be+57551, K)
	a = m.M
	if bf < K {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto h
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	a9 = m.G1
	ba = Fn2685(m, l3, V, b+56, H, b+72, l2, u, a9+57551, H)
	a = m.M
	if ba < H {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto q
K:
	bj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bj == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bk == 0 {
		goto D
	}
	ae = l + 4
	if ae != 2 {
		l = ae
		n = n + 16
		goto J
	}
	goto h
E:
	bo = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	o = bo
	goto F
b:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		p = aV
		goto r
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	p = aX
	goto r
u:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto b
d:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if j == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto b
	}
	aU = i
	goto u
G:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto w
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bp = m.G5
	if o != bp {
		goto P
	}
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto Q
	}
	k = 241
	goto a
x:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		k = y
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		k = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
	goto a
P:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)+92))
	Q = bv
R:
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	if g == 0 {
		goto S
	}
	bw = m.G5
	if g != bw {
		goto T
	}
S:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ap != 0 {
		Q = ap
		goto R
	}
	R = 0
	h = R
	i = R
	j = R
U:
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[134])))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto V
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, e, as)
	a = m.M
	c = bA
W:
	if c == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	if bC != bD {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au <= w {
		goto y
	}
	if w <= au>>1 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bE+w<<2))) = d
	goto d
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	br = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[134])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if al == 0 {
		goto aa
	}
	bt = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, ak, f)
	a = m.M
	am = bt
ab:
	if 0 <= am {
		goto ac
	}
	y = 241
	z = f
	goto x
aa:
	bu = m.Env.PyObject_SetAttr(m, e, ak, f)
	a = m.M
	am = bu
	goto ab
ac:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao == 0 {
		aU = f
		goto u
	}
	goto b
T:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
ad:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ae:
	bx = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	h = g
	i = bx
	j = S
	goto U
V:
	bB = m.Env.PyObject_GetAttr(m, e, as)
	a = m.M
	c = bB
	goto W
n:
	Fn2559(m, c)
	a = m.M
	bI = m.G4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn2704(m, q, bJ)
	a = m.M
	if bK != 0 {
		goto af
	}
	Fn2705(m, q, j, h, i)
	a = m.M
	k = 244
	goto a
y:
	bH = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bH {
		goto d
	}
	goto n
X:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aw = 0
	x = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483646), aw)
	a = m.M
	if x == aw {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
af:
	T = m.G1
	Fn2583(m, T+57529, 244, T+2886)
	a = m.M
	Fn2696(m, q, b+92, b+88, b+84)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	bL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	r = Fn2575(m, bN, b+60, -2147483647)
	a = m.M
	if r == az {
		goto o
	}
	aA = 0
	Fn2618(m, r, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2705(m, q, j, h, i)
	a = m.M
	aE = 246
	if aD == 0 {
		k = aE
		goto a
	}
	y = aE
	z = aD
	goto x
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, ba, b, bb, F, G, S, H, bc, bd, i, w, be, bf, bg, x int32
	var T, d, bh, bi, U, q, V, W, bj, bk, y, j, X, Y, z, bl int32
	var bm, bn, Z, aa, ab, A, bo, bp, ac, ad, ae, af, bq, I, br, s int32
	var ag, ah, bs, bt, bu, ai, aj, g, bv, bw, J, K, ak, al, am, an int32
	var t, ao, r, ap, k, aq, ar, as, at, au, L, N, f, B, av, aw int32
	var O, bx, by, c, ax, P, ay, az, aA, aB, aC, bz, bA, e, aD, aE int32
	var bB, aF, aG, bC, bD, bE, bF, bG, aH, u, aI, aJ, bH, Q, aK, bI int32
	var bJ, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, C, D int32
	var aY, aZ, l, n, a0, a1, o, p, a2, a3, a4, a5, a6, a7, h, E int32
	var a8, a9, v int32
	var bK int64
	var bL float64
	_, _ = bg, bn
	R = 0
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bb = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == R {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 65997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 106588
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, z+105968, b)
	a = m.M
b:
	aZ = m.G1
	Fn2583(m, aZ+65975, 608, aZ+2886)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		v = h
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		v = h
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		v = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = h
	goto d
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if p == 0 {
		h = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		h = o
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	goto c
p:
	o = 0
	p = a1
	goto e
a:
	a0 = m.G1
	Fn2583(m, a0+65975, n, a0+2886)
	a = m.M
	a1 = l
	goto p
i:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G32
	if bv == bw {
		goto D
	}
	t = g
	ao = U
	r = 0
	ap = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	k = Fn2575(m, t, ao, ap)
	a = m.M
	if r == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	au = 626
	L = 0
	if k == L {
		l = L
		n = au
		goto a
	}
	N = 0
	f = Fn2699(m, k, N, N)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == N {
		goto F
	}
	if 1073741823 < B {
		goto r
	}
	av = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
G:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	P = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		az = P
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto k
	}
	az = ay
H:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if c == 0 {
		l = O
		n = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
I:
	aC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e != 0 {
		goto J
	}
	l = c
	n = 628
	goto a
K:
	aj = m.G1
	Fn2583(m, aj+65975, 621, aj+2886)
	a = m.M
	h = 0
	goto c
L:
	if j != q {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
N:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483647), A)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if ac != 0 {
		o = ac
		p = A
		goto e
	}
	l = A
	n = 625
	goto a
O:
	if i == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[138])))
	U = b + 68
	q = Fn2575(m, bi, U, -2147483648)
	a = m.M
	if q == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	y = 0
	j = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), y)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if j != 0 {
		goto L
	}
	l = y
	n = 622
	goto a
m:
	if l2 != 1 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	d = x
	goto l
n:
	H = 0
	bc = m.G1
	bd = Fn2685(m, l3, l1+l2<<2, b+64, H, b+60, l2, F, bc+65997, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd < H {
		goto O
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106588
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+105968, b+32)
	a = m.M
	goto b
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
M:
	af = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[141])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[142])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bq, I, br)
	a = m.M
	if s == 0 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		g = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	g = s
	goto i
S:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ah, bt)
	a = m.M
	if bu != 0 {
		goto T
	}
	l = y
	n = 626
	goto a
v:
	ai = Fn2586(m, I)
	a = m.M
	if ai != 0 {
		g = ai
		goto i
	}
	l = y
	n = 626
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
D:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	t = J
	ao = b + 64
	r = K
	ap = 2
	goto E
x:
	o = c
	p = c
	goto e
f:
	aY = m.G1
	Fn2583(m, aY+65975, C, aY+2886)
	a = m.M
	a1 = D
	goto p
y:
	C = aW
	D = aX
	goto f
z:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aW = aT
	aX = aV
	goto y
F:
	if B <= 1073741823 {
		goto W
	}
	C = 626
	D = L
	goto f
J:
	bB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[147])))
	if e != aF {
		goto X
	}
	u = 0
g:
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
	if u == 0 {
		goto Y
	}
	bH = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[148])))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		aL = Q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[148])))
	aL = bJ
Z:
	o = aL
	p = c
	goto e
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN <= 1073741823 {
		goto ab
	}
	aW = 628
	aX = c
	goto y
X:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G27
	if aG != bC {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD&-6 == 8 {
		goto ad
	}
	u = 1
	goto g
ac:
	bF = m.G25
	if aG != bF {
		goto ae
	}
	bL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	u = base.F64_ne(bL, float64(1))
	goto g
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = base.B2i32(bE != 1)
	goto g
ae:
	bG = m.Env.PyObject_RichCompare(m, e, aF, int32(3))
	a = m.M
	aH = Fn2708(m, bG)
	a = m.M
	if aH < 0 {
		goto aa
	}
	u = aH
	goto g
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
	goto x
ab:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	aP = 628
	if aO == 0 {
		aT = aP
		aU = e
		aV = c
		goto z
	}
	C = aP
	D = c
	goto f
W:
	aQ = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	aR = 0
	aS = 626
	if aQ != 0 {
		C = aS
		D = aR
		goto f
	}
	aT = aS
	aU = k
	aV = aR
	goto z
}
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[149])))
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
	ba = Fn4565(m, l3, l1+l2<<2, b+72, b+68, N, z, a9+67094)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 67094
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, O+96123, b+48)
	a = m.M
b:
	a6 = m.G1
	Fn4479(m, a6+67066, 240, a6+1938)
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
	K = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[151])))
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[151])))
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
	Fn4479(m, aW+67066, d, aW+1938)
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
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[152])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 67094
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 29034
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+105968, b+16)
	a = m.M
	goto b
D:
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[152])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 67094
	bg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+96123, b)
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
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[153])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[154])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[155])))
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
	h = Fn4477(m, q, aj, ak)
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
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[153])))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[156])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[155])))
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
	i = Fn4477(m, t, aI, aJ)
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
	ac = Fn4482(m, C)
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
	aB = Fn4482(m, F)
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
func Fn5565(m *base.Module) int32 {
	a := m.M
	var x, b, l, c, h, y, z, A, B, C, n, g, D, E, F, G int32
	var H, I, o, d, J, K, L, N, O, P, Q, p, e, R, S, T int32
	var U, V, W, X, q, f, Y, Z, aa, ab, ac, ad, ae, r, s, t int32
	var j, u, k, v, w, i int32
	x = m.G0
	b = x - 32
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	h = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	n = Fn5586(m, b+16, b+20, A, B, C, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	o = Fn5586(m, b+12, b+20, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))) = o
	if o == 0 {
		goto b
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	p = Fn5586(m, b+8, b+20, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173]))) = p
	if p == 0 {
		goto b
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	q = Fn5586(m, b+4, b+20, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179]))) = q
	if q == 0 {
		goto b
	}
	f = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	r = Fn5586(m, b, b+20, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		i = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	j = 0
	if t == j {
		w = j
		goto c
	}
	i = j
a:
	m.G0 = b + 32
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = l
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = k
		goto a
	}
	w = k
	goto c
}
func Fn7389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 106588
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+105968, b+16)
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
	Fn7285(m, a0+84830, 59, a0+3488)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aL+96123, b+80)
	a = m.M
	goto b
y:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[190])))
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
	Fn7285(m, av+84830, e, av+3488)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 106588
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, q+105968, b+48)
	a = m.M
	goto b
k:
	if l2 != 1 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 86488
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+96123, b)
	a = m.M
	goto b
l:
	a2 = m.G1
	a3 = Fn7390(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+86488)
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
	o = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[191])))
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
	X = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[189])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[192])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[193])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[194])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[195])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[196])))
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
func Fn8994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var i, j, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, k int32
	var bz, bA, P, Q, aq, ar, as, at, l, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, bL, q, S, bM, aG, T, aH, aI, aJ, aK, r, aL, U int32
	var V, W, bN, bO, X, aM, aN, aO, aP, aQ, bP, bQ, s, aR, aS, bR int32
	var bS, n, aT, aU, aV, aW, e, aX, aY, aZ, h, y, a0, a1, z, a2 int32
	var a3, t, A, bT, bU, bV, B, a4, a5, C, a6, a7, a8, u int32
	var bW int64
	var o float64
	_, _, _ = bf, bp, bV
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bW = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29034
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+105968, b+16)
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
	Fn8790(m, a8+81660, 212, a8+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29034
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+105968, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 45986
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67114, b)
	a = m.M
a:
	aZ = m.G1
	Fn8790(m, aZ+81660, 213, aZ+1770)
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
	bh = Fn8950(m, l3, Z, b+80, I, b+72, l2, v, bg+81683, I)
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
	bc = Fn8950(m, l3, Z, b+80, F, b+72, l2, v, bb+81683, F)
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
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[199])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[199])))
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
	c = Fn8778(m, p, au, av)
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
		goto a
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[200])))
	bC = m.G5
	if g == bC {
		goto h
	}
	bD = m.G14
	if c == g {
		e = bD
		goto b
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
	if base.F64_lt(o, base.F64_convert_i32_s(bF*(1-R&3))) == 0 {
		goto i
	}
	e = bG
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		h = e
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		h = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto l
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
h:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(0))
	a = m.M
	if aU != 0 {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
o:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	e = n
	goto b
j:
	bS = m.G14
	n = bS
	goto o
y:
	bR = m.G26
	if aS < 0 {
		n = bR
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
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bP - bQ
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
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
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
	bL = m.G27
	if aE != bL {
		goto h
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
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bN - bO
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
i:
	bK = m.G14
	e = bK
	goto b
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_lt(o, float64(0)) == 0 {
		goto i
	}
	e = bH
	goto b
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aF) {
		goto i
	}
	bI = m.G26
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		e = bI
		goto b
	}
	goto h
ag:
	bJ = m.G26
	if aF == 0 {
		e = bJ
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto h
	}
	goto i
ac:
	bM = m.G26
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		n = bM
		goto o
	}
	if uint32(T) < uint32(aH) {
		goto j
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
func Fn8995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bW = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 86599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29034
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+105968, b+16)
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
	Fn8790(m, a8+86576, 214, a8+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 86599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29034
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+105968, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 45986
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67114, b)
	a = m.M
b:
	aX = m.G1
	Fn8790(m, aX+86576, 215, aX+1770)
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
	bh = Fn8950(m, l3, Z, b+80, I, b+72, l2, v, bg+86599, I)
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
	bc = Fn8950(m, l3, Z, b+80, F, b+72, l2, v, bb+86599, F)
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
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[199])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[199])))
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
	c = Fn8778(m, p, au, av)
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
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[200])))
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
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var j, k, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, l int32
	var bz, bA, P, Q, aq, ar, as, at, n, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, q, S, aG, T, aH, bL, aI, aJ, aK, r, bM, aL, U int32
	var V, W, bN, bO, X, aM, aN, aO, aP, aQ, bP, bQ, s, bR, aR, aS int32
	var bS, bT, h, aT, aU, aV, aW, aX, bU, e, aY, aZ, i, y, a0, a1 int32
	var z, a2, a3, t, A, bV, bW, bX, B, a4, a5, C, a6, a7, a8, u int32
	var bY int64
	var o float64
	_, _, _ = bf, bp, bX
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto q
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto r
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 95088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29034
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+105968, b+16)
	a = m.M
f:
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
	Fn8790(m, a8+95065, 220, a8+1770)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 95088
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29034
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+105968, b+48)
	a = m.M
	goto e
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 45986
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67114, b)
	a = m.M
b:
	aX = m.G1
	Fn8790(m, aX+95065, 221, aX+1770)
	a = m.M
	i = 0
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
		u = i
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = i
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto g
s:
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
		goto h
	}
	j = L
	k = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto J
	}
	t = j + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn8950(m, l3, Z, b+80, I, b+72, l2, v, bg+95088, I)
	a = m.M
	if bh < I {
		goto e
	}
	goto s
q:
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
	goto h
r:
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
	bc = Fn8950(m, l3, Z, b+80, F, b+72, l2, v, bb+95088, F)
	a = m.M
	if bc < F {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto r
J:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto I
	}
	goto h
a:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		i = e
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto l
i:
	bU = m.G14
	e = bU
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
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[199])))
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
		goto t
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[199])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	l = bx
S:
	if l == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	n = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	c = Fn8778(m, p, au, av)
	a = m.M
	if n == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if c == 0 {
		goto b
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[200])))
	bC = m.G5
	if g == bC {
		goto j
	}
	bD = m.G26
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
	if base.F64_ge(o, base.F64_convert_i32_s(bF*(1-R&3))) != 0 {
		e = bG
		goto a
	}
	goto i
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
j:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(5))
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
d:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
	e = h
	goto a
x:
	bT = m.G14
	h = bT
	goto d
y:
	bS = m.G26
	if -1 < aS {
		h = bS
		goto d
	}
	goto x
o:
	bR = m.G26
	if s == 0 {
		h = bR
		goto d
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bP - bQ
	goto o
t:
	if d == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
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
	l = by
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
	n = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bK = m.G27
	if aE != bK {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	bM = m.G26
	if r == 0 {
		h = bM
		goto d
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bN - bO
	if uint32(V) < 2 {
		s = X
		goto o
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto o
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_ge(o, float64(0)) == 0 {
		goto i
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
		goto i
	}
	goto j
ag:
	if aF == 0 {
		goto i
	}
	bJ = m.G26
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto j
	}
	e = bJ
	goto a
ac:
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		goto x
	}
	bL = m.G26
	if uint32(T) < uint32(aH) {
		h = bL
		goto d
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
func Fn9087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[201])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 89966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 106588
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, z+105968, b)
	a = m.M
a:
	aW = m.G1
	Fn8790(m, aW+89874, 1044, aW+1770)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
n:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[202])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[203])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = Fn9004(m, b+56, 3, bY+36, aI<<25>>31+int32(uint32(aI)>>2)&7)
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
	Fn8790(m, aR+89874, o, aR+1770)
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
	a0 = Fn8950(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, aZ+89966, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 106588
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+105968, b+32)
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
	Fn8781(m, t, bT, bU, bV)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8781(m, r, h, g, i)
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
	Fn8749(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bi = m.G4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn8780(m, r, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	Fn8781(m, r, h, g, i)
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
	Fn8790(m, R+89874, 1046, R+1770)
	a = m.M
	Fn9001(m, r, b+88, b+92, b+84)
	a = m.M
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8779(m, t, b+80, b+76, b+72)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[202])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[206])))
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
	Fn8749(m, bs)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8749(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8749(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	aD = S
T:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8749(m, bE)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8749(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8749(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	Fn8781(m, r, h, g, i)
	a = m.M
	c = aD
	goto d
P:
	bn = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	e = bn
	goto Q
q:
	Fn8749(m, e)
	a = m.M
	bv = m.G4
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = Fn8780(m, t, bw)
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
	U = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[207])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[207])))
	aC = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8781(m, t, bB, bC, bD)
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
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[208])))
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
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, ba, b, k, bb, bc, N, bd, be, bf, bg, bh, y, bi, bj, i int32
	var bk, bl, z, A, O, P, Q, R, S, o, B, T, bm, d, U, V int32
	var bn, bo, bp, bq, W, X, Y, Z, br, bs, aa, p, bt, bu, bv, bw int32
	var ab, ac, ad, bx, C, by, q, ae, af, bz, bA, bB, ag, g, bC, bD int32
	var D, E, ah, ai, aj, ak, al, r, n, am, e, an, ao, ap, aq, bE int32
	var bF, bG, bH, ar, as, at, au, av, bI, F, bJ, s, aw, ax, bK, bL int32
	var bM, ay, h, bN, bO, G, H, az, aA, aB, aC, aD, j, f, aE, bP int32
	var bQ, bR, l, aF, t, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, I int32
	var aQ, aR, aS, aT, bS, u, aU, aV, aW, aX, J, aY, aZ, a0, a1, a2 int32
	var a3, bT, bU, bV, bW, bX, bY, bZ, a4, v, a5, a6, w, x, a7, a8 int32
	var c, b0, a9, b1, K int32
	var b2, b3 int64
	_ = bX
	L = 0
	ba = m.G0
	b = ba - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bb {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		K = L
	}
i:
	m.G0 = b + 48
	return K
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = b1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9144(m, l0)
	a = m.M
	goto j
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b0 == 0 {
		goto b
	}
	a9 = m.G1
	Fn9300(m)
	a = m.M
	Fn9133(m, a9+97066, c, a9+3054)
	a = m.M
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		c = x
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = x
	goto a
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a2 == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 != 0 {
		goto K
	}
J:
	bT = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	bU = m.G1
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+71074, b)
	a = m.M
	c = 158
	goto a
L:
	if f == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	J = 159
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		c = J
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = J
	goto a
M:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
c:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aT + 1
	goto b
m:
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[211])))
	F = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[212])))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bI, F, bJ)
	a = m.M
	if s == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		h = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	h = s
n:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = m.G32
	if bN == bO {
		goto O
	}
	aD = b + 16 | 4
	j = h
	f = 0
	aE = -2147483645
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	b3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(b3, int64(32))
	bR = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[213])))
	if l == 0 {
		goto L
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
Q:
	t = m.Env.PyObject_Vectorcall(m, j, aD, aE, l)
	a = m.M
	if f == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aM = 159
	if t == 0 {
		c = aM
		goto a
	}
	aN = Fn9298(m, l0, t, b+44)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if aN == 1 {
		goto M
	}
	if aN != 0 {
		c = aM
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
r:
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = m.G26
	if p == bt {
		goto s
	}
	bu = m.G14
	if p == bu {
		goto s
	}
	bv = m.G5
	if p != bv {
		goto R
	}
s:
	bw = m.G26
	ac = base.B2i32(p == bw)
S:
	if ac == 0 {
		goto l
	}
	ad = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[211])))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[214])))
	by = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bx, C, by)
	a = m.M
	if q == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		g = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	g = q
t:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bD = m.G32
	if bC == bD {
		goto U
	}
	al = b + 20
	r = g
	n = 0
	am = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	b2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(b2, int64(32))
	e = Fn9126(m, r, al, am)
	a = m.M
	if n == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if e != 0 {
		goto W
	}
	c = 157
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto w
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if X != 0 {
		goto r
	}
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	aa = 0
	Fn9168(m, bs, aa, aa)
	a = m.M
	c = y
	goto a
I:
	if l2 != 0 {
		goto c
	}
	c = 159
	goto a
H:
	if l2 != 0 {
		goto m
	}
	c = 158
	goto a
G:
	bc = m.G5
	if l2 == bc {
		goto X
	}
	N = 155
	if l2 == 0 {
		c = N
		goto a
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+38691)
	a = m.M
	c = N
	goto a
X:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[209])))
	if bh == 0 {
		goto r
	}
	y = 156
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[215])))
	i = Fn9125(m, bj)
	a = m.M
	if i == 0 {
		c = y
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = m.G32
	if bk == bl {
		goto Y
	}
	S = b + 20
	o = i
	B = 0
	T = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	bm = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	d = Fn9126(m, o, S, T)
	a = m.M
	Fn9101(m, B)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto x
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if d == 0 {
		c = y
		goto a
	}
	bn = m.G26
	if d == bn {
		goto y
	}
	bo = m.G14
	if d == bo {
		goto y
	}
	bp = m.G5
	if d != bp {
		goto aa
	}
y:
	bq = m.G26
	X = base.B2i32(d == bq)
	goto v
Y:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
ab:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto z
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	S = b + 16
	o = z
	B = A
	T = 2
	goto Z
aa:
	W = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= W {
		X = W
		goto v
	}
	w = d
	x = 156
	goto k
R:
	ab = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto S
	}
	c = 157
	goto a
T:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto A
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, af, bA)
	a = m.M
	if bB != 0 {
		goto ad
	}
	c = 157
	goto a
A:
	ag = Fn9140(m, C)
	a = m.M
	if ag != 0 {
		g = ag
		goto t
	}
	c = 157
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	al = b + 16
	r = D
	n = E
	am = 3
	goto V
W:
	bE = m.G26
	if e == bE {
		goto C
	}
	bF = m.G14
	if e == bF {
		goto C
	}
	bG = m.G5
	if e != bG {
		goto ag
	}
C:
	bH = m.G26
	as = base.B2i32(e == bH)
ah:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto D
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if as != 0 {
		goto l
	}
	goto m
ag:
	ar = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ar {
		as = ar
		goto ah
	}
	w = e
	x = 157
	goto k
N:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto E
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ax, bL)
	a = m.M
	if bM != 0 {
		goto ai
	}
	c = 159
	goto a
E:
	ay = Fn9140(m, F)
	a = m.M
	if ay != 0 {
		h = ay
		goto n
	}
	c = 159
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto F
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aD = b + 16
	j = G
	f = H
	aE = 4
	goto P
K:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[210])))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, a0, bZ)
	a = m.M
	if a4 == 0 {
		c = 158
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = a4
	goto i
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 69874
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29034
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
	bm = m.Env.PyErr_Format(m, bl, l+105968, b)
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
	Fn9133(m, a9+69856, 381, a9+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 69874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29034
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, D+105968, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[218])))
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
	Fn9133(m, aT+69856, V, aT+3054)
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
	bc = Fn9283(m, l3, l1+l2<<2, b+80, b+64, l2, I, bb+69874)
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
	Fn9133(m, aO+69856, 382, aO+3054)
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
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[211])))
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[219])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[220])))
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
	Fn9133(m, aN+69856, 383, aN+3054)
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
	as = Fn9140(m, S)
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
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[221])))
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
	aE = Fn9126(m, o, aC, aD)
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
func Fn9353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a4, b, Y, w, Z, G, aa, H, ab, I, ac, a5, a6, J, ad int32
	var K, ae, L, af, x, a7, a8, a9, ba, bb, ag, ah, N, O, bc, P int32
	var Q, j, k, bd, be, bf, bg, ai, aj, y, l, d, R, ak, bh, al int32
	var am, n, bi, bj, an, ao, ap, aq, ar, c, as, bk, at, bl, bm, bn int32
	var bo, q, S, au, av, bp, aw, bq, br, bs, bt, bu, ax, bv, ay, bw int32
	var r, bx, az, aA, aB, aC, o, aD, by, bz, aE, aF, aG, T, bA, bB int32
	var bC, bD, aH, U, aI, p, aJ, bE, bF, aK, aL, aM, s, bG, bH, bI int32
	var bJ, e, bK, V, aN, t, g, h, aO, i, f, aP, aQ, z, aR, aS int32
	var A, aT, aU, B, aV, aW, u, C, bL, bM, bN, D, aX, aY, E, aZ int32
	var a0, F, a1, a2, a3, v int32
	var bO, bP, W int64
	_, _, _ = a9, bi, bN
	X = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == X {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 37675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29034
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+105968, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	a3 = m.G1
	Fn9133(m, a3+37657, 433, a3+3054)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 37675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29034
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+105968, b+32)
	a = m.M
	goto c
C:
	u = k + 2
	goto b
D:
	u = k + 3
	goto b
E:
	u = l2 + O
	goto b
f:
	aj = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[224])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[225])))
	if ak < 1 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bh != 24 {
		goto q
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[225]))) = am
	n = *(*int32)(unsafe.Add(a, uint32(al+983044+am<<2)+1772))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(n))) = W
	bi = m.Env.PyObject_Init(m, n, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
G:
	bk = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[226])))
	if d == at {
		goto r
	}
	bl = m.G5
	if d == bl {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G33
	if bm != bn {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bo != 1 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = q & 32
	au = int32(uint32(q)>>2) & 7
	if au == 1 {
		goto I
	}
	if au != 2 {
		goto J
	}
	if S == 0 {
		goto K
	}
	if q&64 != 0 {
		goto L
	}
	av = 28
M:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+av))))
	r = bp
h:
	if r != 42 {
		goto g
	}
r:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		T = aA
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	T = aC
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	bA = m.G26
	if l == bA {
		goto t
	}
	bB = m.G14
	if l == bB {
		goto t
	}
	bC = m.G5
	if l != bC {
		goto N
	}
t:
	bD = m.G26
	U = base.B2i32(l == bD)
O:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(U != aI)
	if U == aI {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aK = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if aK != 0 {
		goto Q
	}
	g = c
	h = 441
a:
	aO = m.G1
	Fn9133(m, aO+37657, h, aO+3054)
	a = m.M
	i = g
	f = 0
i:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		v = f
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		v = f
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = f
	goto e
x:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		Q = l2
		goto R
	}
	N = b + 80 + l2<<2
	O = 0
S:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if bc == 0 {
		goto E
	}
	P = O + 1
	if ah^P != 3 {
		N = N + 4
		O = P
		goto S
	}
	Q = l2 + P
R:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
T:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if bd == 0 {
		u = k
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if be != 0 {
		goto U
	}
	u = k + 1
	goto b
z:
	ba = m.G1
	bb = Fn9283(m, l3, Z, b+64, b+80, l2, w, ba+37675)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
n:
	if l2 != 3 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a5 = m.G1
	a6 = Fn9283(m, l3, Z, b+64, b+80, l2, w, a5+37675)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto o
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto p
U:
	bf = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bg == 0 {
		goto D
	}
	ai = k + 4
	if ai != 3 {
		j = j + 16
		k = ai
		goto T
	}
	goto f
q:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+152))
	an = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if an != 0 {
		c = an
		goto F
	}
	ao = 433
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		g = ap
		h = ao
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	g = ar
	h = ao
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aE = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if aE != 0 {
		T = aE
		goto s
	}
	g = c
	h = 438
	goto a
H:
	bx = m.Env.PyObject_RichCompare(m, d, at, int32(2))
	a = m.M
	az = Fn9307(m, bx)
	a = m.M
	if 0 <= az {
		goto ac
	}
	g = c
	h = 438
	goto a
J:
	if S == 0 {
		goto ad
	}
	if q&64 != 0 {
		goto ae
	}
	ax = 28
af:
	ay = d + ax
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = bw
	goto h
K:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	r = bu
	goto h
I:
	if S == 0 {
		goto ah
	}
	if q&64 != 0 {
		goto ai
	}
	aw = 28
aj:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+aw))))
	r = bq
	goto h
L:
	av = 20
	goto M
ah:
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	r = bs
	goto h
ai:
	aw = 20
	goto aj
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = bv
	goto ag
ae:
	ax = 20
	goto af
ac:
	if az == 0 {
		goto g
	}
	goto r
N:
	aH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aH {
		U = aH
		goto O
	}
	g = c
	h = 439
	goto a
u:
	s = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	e = Fn9124(m, s+856300, 0, bG, c, bH, bI, bJ)
	a = m.M
	if e != 0 {
		goto ak
	}
	g = c
	h = 443
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	goto u
ak:
	bK = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = V
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
al:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= t {
		i = c
		f = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		i = c
		f = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		i = c
		f = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	f = e
	goto i
}
func Fn10159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bY = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[234])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 55823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29034
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+105968, b)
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
	Fn9954(m, bg+55796, 885, bg+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 55823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29034
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+105968, b+32)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[235])))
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
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[236])))
	W = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[237])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[238])))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		d = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[238])))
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
	bp = Fn10054(m, l3, ac, b+56, S, b+72, l2, C, bo+55823, S)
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
	bk = Fn10054(m, l3, ac, b+56, P, b+72, l2, C, bj+55823, P)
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
	Fn9954(m, a5+55796, f, a5+1036)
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[239])))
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
	as = Fn9957(m, W)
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
	bP = Fn9952(m, i, bO)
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
	Fn9953(m, i, k, E, l)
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
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[240])))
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
	Fn9953(m, i, k, E, l)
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
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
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
	aj = q + 29034
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, q+105968, b)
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
	Fn10234(m, am+7295, 412, am+2132)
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
	Fn10234(m, a6+7295, i, a6+2132)
	a = m.M
	x = 0
	goto n
i:
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[245])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[243])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[244])))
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
	be = Fn10325(m, l3, l1+l2<<2, b+64, b+56, l2, H, bd+7349)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 106588
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+105968, b+32)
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
	aj = q + 106588
	goto L
r:
	ao = Fn10227(m, O)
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
	bA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[243])))
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[244])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[246])))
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
	aw = Fn10227(m, P)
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[247])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[250])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[251])))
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
func Fn10874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[252])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 57439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 106588
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+105968, b)
	a = m.M
b:
	bk = m.G1
	Fn10664(m, bk+57327, 239, bk+3421)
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
	af = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[254])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[255])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[254])))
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
	Fn10664(m, bf+57327, j, bf+3421)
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
	aa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[253])))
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
	bo = Fn10852(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, bn+57439, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 57439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 106588
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+105968, b+32)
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
	Fn10664(m, ar+57327, 241, ar+3421)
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
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[257])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[258])))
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
	a1 = bY + 66830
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	bP = m.G34
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	w = Fn10656(m, bQ, b+68, -2147483646, av)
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
	Fn10698(m, w, K, K, K)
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
	aF = Fn10671(m, L)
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
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[260])))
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
	D = Fn10656(m, b3, b+68, -2147483647, aN)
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
	a1 = b8 + 52893
	a2 = f
	a3 = b9
	goto W
}
func Fn10888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bO = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[262])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 91275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29034
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+105968, b)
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
	Fn10664(m, aP+90793, 301, aP+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 91275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29034
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+105968, b+32)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[263])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[263])))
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
	aY = Fn10852(m, l3, R, b+56, D, b+72, l2, s, aX+91275, D)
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
	aT = Fn10852(m, l3, R, b+56, A, b+72, l2, s, aS+91275, A)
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
	Fn10664(m, aG+90793, 302, aG+3421)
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
	by = Fn10889(m, d, c)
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
	bE = Fn10891(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bz = m.G38
	if au != bz {
		goto c
	}
	bA = Fn10890(m, d, c)
	a = m.M
	e = bA
	goto a
ad:
	bF = m.G42
	if av != bF {
		goto c
	}
	bG = Fn10892(m, d, c)
	a = m.M
	e = bG
	goto a
}
func Fn11651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bM = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[265])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 91275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29034
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+105968, b)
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
	Fn11597(m, aN+91147, 73, aN+934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 91275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29034
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, v+105968, b+32)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[266])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[266])))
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
	aW = Fn11637(m, l3, P, b+56, b+72, l2, s, aV+91275)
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
	aR = Fn11637(m, l3, P, b+56, b+72, l2, s, aQ+91275)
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
	Fn11597(m, aE+91147, 74, aE+934)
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
	bw = Fn11652(m, d, c)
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
	bC = Fn11654(m, d, c)
	a = m.M
	e = bC
	goto a
ac:
	bx = m.G38
	if as != bx {
		goto c
	}
	by = Fn11653(m, d, c)
	a = m.M
	e = by
	goto a
ad:
	bD = m.G42
	if at != bD {
		goto c
	}
	bE = Fn11655(m, d, c)
	a = m.M
	e = bE
	goto a
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[265])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29034
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+105968, b)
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
	Fn11597(m, aR+94847, 76, aR+934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29034
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+105968, b+32)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[266])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[266])))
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
	a0 = Fn11637(m, l3, P, b+56, b+72, l2, s, aZ+94883)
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
	aV = Fn11637(m, l3, P, b+56, b+72, l2, s, aU+94883)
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
	Fn11597(m, aI+94847, 77, aI+934)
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
	bz = Fn11657(m, d, c)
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
	bE = Fn11659(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bA = m.G38
	if aw != bA {
		goto b
	}
	bB = Fn11658(m, d, c)
	a = m.M
	e = bB
	goto a
ad:
	bF = m.G42
	if ax != bF {
		goto b
	}
	bG = Fn11660(m, d, c)
	a = m.M
	e = bG
	goto a
}
