//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p108"
	"math"
	"unsafe"
)

func Fn210(m *base.Module) int32 {
	a := m.M
	var ax, b, r, ay, s, t, u, az, v, w, x, y, z, aA, A, B int32
	var aB, C, D, E, aC, F, G, aD, H, I, J, aE, K, h, aF, aG int32
	var L, i, aH, aI, N, j, aJ, O, d, aK, aL, aM, aN, P, Q, aO int32
	var R, k, aP, aQ, S, T, aR, U, e, aS, aT, aU, aV, V, l, aW int32
	var aX, W, n, aY, aZ, X, Y, a0, Z, aa, ab, a1, ac, ad, a2, ae int32
	var f, a3, a4, a5, a6, af, c, a7, a8, a9, ba, bb, bc, bd, be, ag int32
	var g, bf, bg, bh, bi, ah, bj, bk, ai, bl, bm, aj, ak, bn, al, o int32
	var p, bo, bp, am, q, bq, an, br, bs, ao, bt, ap, bu, aq, ar, as int32
	var bv, at, au, av, aw int32
	var bw, bx, by, bz int64
	ax = m.G0
	b = ax - 32
	m.G0 = b
	r = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	s = m.G5
	t = m.Env.PySlice_New(m, s, ay, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	v = m.G5
	w = m.Env.PySlice_New(m, az, v, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	C = m.G5
	D = m.Env.PySlice_New(m, aB, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, H, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bx = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))) = W
	if W == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, a0, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	af = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = af
	if af == 0 {
		goto a
	}
	c = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	ag = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	ah = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))) = ah
	if ah == 0 {
		goto a
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61]))) = ai
	if ai == 0 {
		goto a
	}
	bl = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[62]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64]))) = al
	if al == 0 {
		goto a
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	am = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66]))) = am
	if am == 0 {
		goto a
	}
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	by = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	an = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69]))) = an
	if an == 0 {
		goto a
	}
	br = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = m.G1
	ao = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[70]))) = ao
	if ao == 0 {
		goto a
	}
	bt = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[72]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	at = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76]))) = av
	if av != 0 {
		aw = 0
		goto b
	}
a:
	aw = -1
b:
	m.G0 = b + 32
	return aw
}
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aP, b, N, B, C, O, D, P, E, aQ, aR, Q, aS, R, aT int32
	var S, n, aU, F, aV, G, T, H, U, aW, V, aX, W, o, aY, aZ int32
	var a0, p, X, a1, a2, a3, I, a4, i, Y, Z, a5, a6, a7, aa, d int32
	var a8, ab, a9, ac, ba, bb, f, q, ad, bc, bd, j, k, ae, af, J int32
	var K, ag, ah, c, e, r, s, be, g, ai, t, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, h, u, aB int32
	var aC, v, aD, aE, w, aF, aG, aH, x, bf, bg, bh, y, aI, aJ, z int32
	var aK, aL, A, aM, aN, aO, l int32
	var bi, bj int64
	_, _ = a0, bh
	L = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	N = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	if l3 == L {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+104387, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn225(m, aO+54902, 1226, aO+2828)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 54915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+104387, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, I, a4)
	a = m.M
	if i == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
q:
	a8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ac == 0 {
		goto A
	}
	ba = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	f = ba
B:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < q {
		goto r
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = m.G22
	if bc == bd {
		goto D
	}
	c = 0
	e = f
	r = b + 80 | 4
	s = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	be = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14])))
	if g == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
F:
	t = m.Env.PyObject_Vectorcall(m, e, r, s, g)
	a = m.M
	if c == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if t == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		h = ar
		goto v
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	h = at
v:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		l = h
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		l = h
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = h
	goto c
m:
	if l2 != 2 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aW = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < V {
		goto I
	}
	aX = m.G12
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
I:
	W = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	p = W
	goto d
n:
	E = 0
	aQ = m.G1
	aR = Fn351(m, l3, l1+l2<<2, b+80, E, b+64, l2, B, aQ+54915, E)
	a = m.M
	if aR < E {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q != 0 {
		n = Q
		goto J
	}
	aS = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < R {
		goto K
	}
	aT = m.G12
	*(*int32)(unsafe.Add(a, uint32(aT))) = R + 1
K:
	S = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	n = S
J:
	if 1 < uint32(l2) {
		p = n
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aU == 0 {
		aH = l2
		goto p
	}
	F = l2 + 1
	if F == 2 {
		p = n
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+64+F<<2)))
	if aV == 0 {
		aH = F
		goto p
	}
	p = n
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto n
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto o
a:
	aA = m.G1
	Fn225(m, aA+54902, 1230, aA+2828)
	a = m.M
	h = 0
	goto v
z:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn244(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto q
A:
	bb = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	f = bb
	goto B
w:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
C:
	if 1073741823 < q {
		goto a
	}
	ay = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto a
	}
	az = d
	goto w
D:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
P:
	J = 3
	K = b + 80
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		c = k
		e = j
		r = K
		s = J
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		c = k
		e = j
		r = K
		s = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = k
	e = j
	r = K
	s = J
	goto h
E:
	if c == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax == 0 {
		az = e
		goto w
	}
	goto a
	goto a
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aM, b, K, y, z, L, A, N, B, O, C, aN, aO, P, aP int32
	var Q, aQ, R, l, aR, D, aS, n, S, E, F, T, G, U, aT, V int32
	var aU, W, g, aV, X, Y, aW, aX, aY, h, Z, aZ, a0, a1, H, a2 int32
	var i, aa, ab, a3, a4, a5, ac, c, a6, ad, a7, ae, a8, a9, d, o int32
	var af, ba, bb, I, J, ag, ah, ai, aj, j, e, ak, al, am, p, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, f, q, ay, az, r, aA int32
	var aB, s, aC, aD, aE, t, bc, bd, be, u, aF, aG, v, aH, aI, w int32
	var aJ, aK, aL, k int32
	var bf, bg int64
	_, _, _ = aV, aY, be
	x = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35683
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	X = g + 4536
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 2 {
		goto A
	}
	Y = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+104387, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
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
g:
	aL = m.G1
	Fn225(m, aL+35670, 1409, aL+2828)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 35683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+104387, b+32)
	a = m.M
	goto e
b:
	Z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if i == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		c = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
p:
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[84])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ae == 0 {
		goto D
	}
	a8 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = a8
E:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < o {
		goto q
	}
	af = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G22
	if ba == bb {
		goto G
	}
	j = d
	e = 0
	ak = b + 80 | 4
	al = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	am = 0
	p = Fn236(m, j, ak, al, am)
	a = m.M
	if e == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if p == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		goto t
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	f = av
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		k = f
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = f
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		E = x
		goto u
	case 1:
		goto I
	default:
		goto x
	}
l:
	C = 0
	aN = m.G1
	aO = Fn351(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+35683, C)
	a = m.M
	if aO < C {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		l = P
		goto J
	}
	aP = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Q {
		goto K
	}
	aQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q + 1
K:
	R = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	l = R
J:
	if 1 < uint32(l2) {
		h = l
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aR == 0 {
		aE = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		h = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aS == 0 {
		aE = D
		goto o
	}
	h = l
	goto b
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto n
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if E != 0 {
		h = E
		goto b
	}
	aT = m.G11
	V = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < V {
		goto Q
	}
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(aU))) = V + 1
Q:
	W = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	h = W
	goto b
I:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	E = n
	goto u
y:
	X = g + 5039
	goto z
A:
	Y = 2
	goto B
a:
	ax = m.G1
	Fn225(m, ax+35670, 1414, ax+2828)
	a = m.M
	f = 0
	goto t
C:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ab, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn244(m, H)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto p
D:
	a9 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = a9
	goto E
F:
	if 1073741823 < o {
		goto a
	}
	aw = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	j = I
	e = J
	ak = b + 80
	al = 4
	goto H
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, y, z, F, aG, aH, g, q, aI, aJ, aK, r, G int32
	var c, H, I, aL, aM, h, J, K, A, l, s, L, N, aN, aO, i int32
	var O, P, t, aP, aQ, aR, Q, R, S, aS, B, aT, n, T, U, aU int32
	var aV, aW, V, W, X, Y, e, aX, aY, C, D, Z, aa, ab, ac, o int32
	var ad, j, ae, d, af, ag, ah, ai, aZ, a0, aj, u, ak, a1, a2, a3 int32
	var al, v, am, an, a4, ao, ap, aq, ar, as, at, au, av, aw, w, ax int32
	var k, ay, az, aA, aB, f, x, aC, aD, p int32
	var a5 int64
	_, _ = aK, aR
	E = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == E {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 98232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+104387, b)
	a = m.M
a:
	aw = m.G1
	Fn886(m, aw+98214, 1432, aw+2447)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = f
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		p = f
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto c
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if i == 0 {
		f = k
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		f = k
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = k
	goto b
m:
	k = 0
	goto f
d:
	ax = m.G1
	Fn886(m, ax+98214, w, ax+2447)
	a = m.M
	goto m
g:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = m.G22
	if aX == aY {
		goto A
	}
	o = e
	ad = b + 60
	j = 0
	ae = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	d = Fn895(m, o, ad, ae)
	a = m.M
	if j == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if d != 0 {
		goto C
	}
	w = 1435
	goto d
D:
	Y = m.G1
	Fn886(m, Y+98214, 1433, Y+2447)
	a = m.M
	f = 0
	goto b
E:
	if 1073741823 < s {
		goto o
	}
	W = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	X = m.G1
	Fn886(m, X+98214, 1433, X+2447)
	a = m.M
	f = 0
	goto b
F:
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if n == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		e = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	e = n
	goto g
H:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
I:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h == 0 {
		goto D
	}
	A = 0
	l = Fn896(m, h, A, A)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == A {
		goto E
	}
	if 1073741823 < s {
		goto q
	}
	L = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i != 0 {
		goto F
	}
	w = 1434
	goto d
j:
	if l2 != 1 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto i
k:
	aG = m.G1
	aH = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+98232)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto H
	}
	if l2 != 0 {
		c = g
		goto i
	}
	if g != 0 {
		c = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 98232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b+32)
	a = m.M
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto k
G:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto s
	}
	aU = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, U, aV)
	a = m.M
	if aW != 0 {
		goto M
	}
	w = 1435
	goto d
s:
	V = Fn899(m, B)
	a = m.M
	if V != 0 {
		e = V
		goto g
	}
	w = 1435
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	o = C
	ad = b + 56
	j = D
	ae = 2
	goto B
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G37
	if aZ != a0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj <= u {
		goto u
	}
	if u <= aj>>1 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a1+u<<2))) = d
e:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		k = at
		goto f
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	k = av
	goto f
w:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aq = m.G1
	Fn886(m, aq+98214, 1435, aq+2447)
	a = m.M
	goto m
u:
	a4 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= a4 {
		goto e
	}
	goto w
P:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = 0
	v = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), al)
	a = m.M
	if v == al {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, N, aK, q, O, A, P, B, Q, aL, aM, C, R, D, S int32
	var r, aN, aO, aP, aQ, aR, T, E, F, U, aS, V, W, G, i, j int32
	var aT, aU, aV, aW, X, aX, c, Y, k, aY, aZ, l, n, Z, aa, H int32
	var I, ab, ac, g, f, s, t, e, ad, ae, af, ag, ah, a0, a1, d int32
	var ai, aj, ak, al, a2, a3, u, am, an, ao, ap, aq, ar, as, a4, a5 int32
	var a6, J, at, au, o, av, a7, K, L, aw, v, ax, ay, az, h, aA int32
	var aB, aC, aD, p, w, a8, a9, ba, x, aE, aF, y, aG, aH, aI, z int32
	var bb int64
	_, _, _ = aP, a6, ba
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	N = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 64384
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 21106
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+104387, b+16)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aI = m.G1
	Fn2460(m, aI+64247, 598, aI+2690)
	a = m.M
	z = 0
h:
	m.G0 = b + 96
	return z
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 64384
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+104387, b+48)
	a = m.M
	goto b
w:
	p = i + 2
	goto a
x:
	p = i + 3
	goto a
d:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
y:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G22
	if aY == aZ {
		goto z
	}
	g = c
	f = 0
	s = b + 76
	t = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	e = Fn2447(m, g, s, t)
	a = m.M
	if f == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if e == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, a1, b+72, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d != 0 {
		goto C
	}
	o = 600
e:
	av = m.G1
	Fn2460(m, av+64247, o, av+2690)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	K = 0
	L = a7
D:
	if 1073741823 < L {
		goto p
	}
	aw = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if d == 0 {
		h = K
		goto f
	}
	v = K
E:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		h = v
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		h = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = v
f:
	if k == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		z = h
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		z = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = h
	goto h
q:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto F
	}
	E = l2
	F = b + 88 + l2<<2
	U = T
G:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		p = E
		goto a
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto G
	}
	G = V
F:
	if uint32(l2+1) < 3 {
		goto d
	}
	i = G
	j = b + 88 + G<<2
H:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if aT == 0 {
		p = i
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aU != 0 {
		goto I
	}
	p = i + 1
	goto a
t:
	aQ = m.G1
	aR = Fn2662(m, l3, O, b+72, b+88, l2, q, aQ+64384)
	a = m.M
	if aR < 0 {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	aL = m.G1
	aM = Fn2662(m, l3, O, b+72, b+88, l2, q, aL+64384)
	a = m.M
	if aM < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto q
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto m
I:
	aV = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aW == 0 {
		goto x
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto H
	}
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
O:
	H = 2
	I = b + 72
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		g = l
		f = n
		s = I
		t = H
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = l
		f = n
		s = I
		t = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	f = n
	s = I
	t = H
	goto i
A:
	az = m.G1
	Fn2460(m, az+64247, 599, az+2690)
	a = m.M
	h = 0
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
P:
	al = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if al == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	u = m.Env.PyObject_VectorcallMethod(m, a3, b+72, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if u != 0 {
		goto R
	}
	o = 601
	goto e
Q:
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 18425
	a4 = m.G14
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, as+50000, b)
	a = m.M
	J = 601
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		o = J
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		o = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = J
	goto e
R:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aq <= 1073741823) {
		v = e
		goto E
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	K = e
	L = ar
	goto D
}
func Fn3481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, q, O, z, P, A, Q, B, aR, aS, C, R, D int32
	var S, r, aT, aU, aV, E, aW, aX, T, F, G, U, aY, V, W, H int32
	var g, h, aZ, a0, a1, a2, X, a3, i, Y, a4, Z, a5, aa, a6, a7 int32
	var a8, a9, ab, ac, ba, I, bb, l, ad, ae, bc, bd, be, af, c, bf int32
	var ag, bg, ah, bh, bi, d, s, ai, bj, bk, J, K, aj, ak, al, am int32
	var n, an, j, ao, ap, e, aq, ar, as, at, L, bl, au, bm, av, bn int32
	var bo, aw, t, ax, ay, az, aA, aB, aC, aD, aE, f, aF, k, u, aG int32
	var aH, v, aI, aJ, o, w, bp, bq, br, x, aK, aL, y, aM, aN, aO int32
	var p int32
	var bs int64
	_, _ = aV, br
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bs = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aO = m.G1
	Fn3304(m, aO+76207, 762, aO+2006)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+104387, b+32)
	a = m.M
	goto c
x:
	o = g + 2
	goto b
y:
	o = g + 3
	goto b
f:
	a3 = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a3 != Y {
		goto z
	}
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[97])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if aa == 0 {
		goto A
	}
	a6 = m.G5
	a7 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, i, Z, a6)
	a = m.M
	ab = a7
B:
	if 0 <= ab {
		goto g
	}
	f = 766
a:
	aF = m.G1
	Fn3304(m, aF+76207, f, aF+2006)
	a = m.M
	k = 0
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = k
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		p = k
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto C
	}
	F = l2
	G = b + 72 + l2<<2
	U = T
D:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		o = F
		goto b
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto D
	}
	H = V
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aZ == 0 {
		o = g
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a0 != 0 {
		goto F
	}
	o = g + 1
	goto b
u:
	E = 0
	aW = m.G1
	aX = Fn3405(m, l3, O, b+56, E, b+72, l2, q, aW+77019, E)
	a = m.M
	if aX < E {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aR = m.G1
	aS = Fn3405(m, l3, O, b+56, B, b+72, l2, q, aR+77019, B)
	a = m.M
	if aS < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a2 == 0 {
		goto y
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto E
	}
	goto f
j:
	f = 768
	goto a
p:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto j
K:
	aC = 768
	if 1073741823 < s {
		f = aC
		goto a
	}
	aD = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		f = aC
		goto a
	}
	aE = c
	goto p
L:
	if 1073741823 < t {
		f = L
		goto a
	}
	aB = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB == 0 {
		aE = e
		goto p
	}
	f = L
	goto a
g:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		k = ay
		goto n
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	k = aA
	goto n
z:
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[98])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if l == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
q:
	bf = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[100])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ah == 0 {
		goto N
	}
	bh = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bh
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto K
	}
	if 1073741823 < s {
		goto r
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G22
	if bj == bk {
		goto P
	}
	n = d
	an = b + 60
	j = 0
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ap = 0
	e = Fn3295(m, n, an, ao, ap)
	a = m.M
	if j == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	L = 768
	if e == 0 {
		f = L
		goto a
	}
	bl = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[97])))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if av == 0 {
		goto R
	}
	bn = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, i, au, e)
	a = m.M
	aw = bn
S:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto L
	}
	if 1073741823 < t {
		goto g
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
A:
	a8 = m.G5
	a9 = m.Env.PyObject_SetAttr(m, i, Z, a8)
	a = m.M
	ab = a9
	goto B
M:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto T
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ae, bd)
	a = m.M
	if be == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	af = Fn3307(m, I)
	a = m.M
	if af == 0 {
		goto j
	}
	c = af
	goto q
N:
	bi = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bi
	goto O
P:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
U:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	n = J
	an = b + 56
	j = K
	ao = 2
	goto Q
R:
	bo = m.Env.PyObject_SetAttr(m, i, au, e)
	a = m.M
	aw = bo
	goto S
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, Q, aJ, q, R, B, S, C, T, aK, U, aL, D, V, E int32
	var W, r, aM, aN, aO, aP, X, aQ, Y, F, G, Z, aR, aa, ab, H int32
	var g, h, aS, aT, aU, aV, ac, aW, ad, ae, I, aX, af, aY, aZ, c int32
	var i, J, a0, ag, ah, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var s, ai, bc, K, t, aj, e, bd, be, L, d, N, bf, ak, al, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, u, br, v, O, am, f int32
	var P, bs, bt, bu, an, bv, bw, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, j, k, l, ay, n, w, az, aA, x, aB, aC, o, y, bx, by int32
	var bz, z, aD, aE, A, aF, aG, aH, p int32
	var bA int64
	_, _ = aO, bz
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+104387, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aH = m.G1
	Fn3641(m, aH+83563, 54, aH+1694)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 83603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+104387, b+32)
	a = m.M
	goto b
w:
	o = g + 2
	goto a
x:
	o = g + 3
	goto a
e:
	aW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[103])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if af == 0 {
		goto y
	}
	aY = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	c = aY
z:
	i = 0
	if c == i {
		j = i
		k = i
		l = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G25
	if J != a0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto B
	}
	e = c
h:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	d = Fn3647(m, be, b+68, -2147483647)
	a = m.M
	if d != 0 {
		goto C
	}
	j = 0
	k = e
	l = L
f:
	Fn3620(m, l)
	a = m.M
	Fn3620(m, k)
	a = m.M
	Fn3620(m, j)
	a = m.M
	ay = m.G1
	Fn3641(m, ay+83563, 57, ay+1694)
	a = m.M
	n = i
D:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		p = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = n
	goto d
m:
	Y = (2 - l2) & 3
	if Y == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 56 + l2<<2
	Z = Y
F:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR == 0 {
		o = F
		goto a
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		F = aa
		G = G + 4
		Z = ab
		goto F
	}
	H = aa
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = H
	h = b + 56 + H<<2
G:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		o = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto H
	}
	o = g + 1
	goto a
t:
	aP = m.G1
	X = 0
	aQ = Fn3746(m, l3, R, b+64, b+56, l2, q, aP+83603, X)
	a = m.M
	if aQ < X {
		goto b
	}
	goto m
k:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aK = m.G1
	U = 0
	aL = Fn3746(m, l3, R, b+64, b+56, l2, q, aK+83603, U)
	a = m.M
	if aL < U {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
H:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto x
	}
	ac = g + 4
	if ac != 2 {
		g = ac
		h = h + 16
		goto G
	}
	goto e
y:
	aZ = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	c = aZ
	goto z
n:
	if 1073741823 < K {
		e = t
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		e = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = t
	goto h
A:
	a1 = m.G24
	if J != a1 {
		goto M
	}
	a2 = m.G24
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = a4
o:
	if s != 0 {
		goto N
	}
	ai = 0
	j = ai
	k = ai
	l = c
	goto f
B:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	K = ah
	t = c
	goto n
M:
	a5 = m.G23
	if J == a5 {
		a6 = m.G23
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a8
		goto o
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[105])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	s = bb
	goto o
N:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bc
	t = s
	goto n
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G25
	if N != bf {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= 1073741823 {
		goto P
	}
	f = d
j:
	P = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = 25
	aq = 31
	ar = 2
	as = 7
	at = Fn3760(m, b+64, 5, bv+bw+24, ao<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(ao)>>(uint(ar)%32))&as|(an<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(an)>>(uint(ar)%32))&as))
	a = m.M
	if at == 0 {
		j = f
		k = e
		l = L
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	n = at
	goto D
r:
	if 1073741823 < O {
		f = v
		goto j
	}
	am = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		f = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = v
	goto j
O:
	bg = m.G24
	if N != bg {
		goto Q
	}
	bh = m.G24
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = bj
s:
	if u != 0 {
		goto R
	}
	j = 0
	k = e
	l = d
	goto f
P:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	v = d
	O = al
	goto r
Q:
	bk = m.G23
	if N == bk {
		bl = m.G23
		bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
		bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = bn
		goto s
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[105])))
	bq = m.Env.PyObject_Format(m, d, bp)
	a = m.M
	u = bq
	goto s
R:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	v = u
	O = br
	goto r
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, I, aM, q, J, A, K, B, L, aN, N, aO, C, O, D int32
	var P, r, aP, aQ, aR, aS, Q, aT, R, E, F, S, aU, T, U, G int32
	var i, j, aV, aW, aX, aY, V, e, d, W, X, Y, aZ, a0, c, Z int32
	var aa, ab, s, ac, a1, ad, ae, f, a2, a3, af, ag, ah, ai, g, aj int32
	var a4, k, a5, a6, a7, a8, a9, l, ak, al, am, an, ba, bb, ao, ap int32
	var aq, ar, as, n, at, au, av, aw, ax, ay, az, aA, H, aB, t, u int32
	var aC, aD, h, v, aE, aF, o, w, bc, bd, be, x, aG, aH, y, aI int32
	var aJ, aK, p int32
	var bf, z int64
	_, _, _ = aR, a2, be
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 80641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn3641(m, aK+80601, 59, aK+1694)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 80641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+104387, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		goto g
	}
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[112])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	if ac < 1 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a1 != 32 {
		goto n
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[113]))) = ae
	f = *(*int32)(unsafe.Add(a, uint32(ad+820276+ae<<2)+828))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	a2 = m.Env.PyObject_Init(m, f, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
C:
	a4 = m.G2
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	l = Fn3753(m, a5, a4+1942, a6, g, a7, a8, a9)
	a = m.M
	if l == 0 {
		n = g
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto b
	}
	t = ao
	u = e
D:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		h = t
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		h = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = h
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = h
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = h
	goto e
s:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto E
	}
	E = l2
	F = b + 72 + l2<<2
	S = R
F:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if aU == 0 {
		o = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto F
	}
	G = T
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto H
	}
	o = i + 1
	goto a
u:
	aS = m.G1
	Q = 0
	aT = Fn3746(m, l3, J, b+56, b+72, l2, q, aS+80641, Q)
	a = m.M
	if aT < Q {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aN = m.G1
	N = 0
	aO = Fn3746(m, l3, J, b+56, b+72, l2, q, aN+80641, N)
	a = m.M
	if aO < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto y
	}
	V = i + 4
	if V != 2 {
		i = V
		j = j + 16
		goto G
	}
	goto f
b:
	aA = m.G1
	Fn3641(m, aA+80601, 60, aA+1694)
	a = m.M
	H = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == H {
		h = H
		goto j
	}
	t = H
	u = aB
	goto D
g:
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
	if c == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	at = m.G1
	Fn3641(m, at+28609, 60, at+1694)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	af = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if af != 0 {
		g = af
		goto B
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		n = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	n = ai
	goto i
}
func Fn3916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c, J, aL, b, v, K, L, n, N, aM, w, aN, aO, d, O int32
	var P, aP, Q, aQ, R, aR, q, aS, aT, aU, S, aV, e, x, T, aW int32
	var o, aX, aY, y, aZ, a0, a1, a2, j, a3, a4, a5, a6, a7, z, U int32
	var V, p, W, X, Y, Z, a8, a9, k, aa, ab, ba, bb, ac, bc, ad int32
	var bd, be, g, A, bf, ae, bg, af, bh, bi, f, r, ag, ah, bj, bk int32
	var ai, aj, B, ak, al, am, an, bl, ao, bm, ap, bn, bo, C, aq, ar int32
	var as, at, au, D, av, aw, ax, ay, az, aA, h, i, aB, E, F, bp int32
	var G, H, I, aC, s, t, aD, aE, aF, l, aG, aH, aI, aJ, u int32
	_ = aU
	aK = m.G0
	c = aK - 32
	m.G0 = c
	if l3 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto g
	}
	aL = m.G1
	Fn3910(m, aL+86042, l3)
	a = m.M
h:
	S = m.G1
	Fn3859(m, S+85029, 83, S+2464)
	a = m.M
	u = 0
e:
	m.G0 = c + 32
	return u
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		u = l
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
	goto e
v:
	aF = m.G1
	Fn3859(m, aF+85029, 84, aF+2464)
	a = m.M
	l = 0
	goto b
j:
	x = 0
	T = 85
	if e == x {
		h = x
		i = T
		goto a
	}
	aW = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[122])))
	aX = m.G5
	if o != aX {
		goto w
	}
	aY = m.G5
	if e != aY {
		goto c
	}
	p = 1
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
y:
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	k = m.Env.PyObject_VectorcallMethod(m, a9, c+24, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k != 0 {
		goto z
	}
	h = 0
	i = 86
a:
	aB = m.G1
	Fn3859(m, aB+85029, i, aB+2464)
	a = m.M
	E = 0
	F = h
m:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	G = E
	H = F
	I = bp
A:
	if 1073741823 < I {
		goto n
	}
	aC = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if H == 0 {
		l = G
		goto b
	}
	s = G
	t = H
B:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		l = s
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		l = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = s
	goto b
C:
	aV = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	e = aV
	goto j
g:
	if l2 != 2 {
		goto D
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		L = v
		goto E
	}
	K = v + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = K
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		w = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aM
F:
	if 1073741823 < w {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	d = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if d == 0 {
		goto v
	}
	aP = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[121])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if R == 0 {
		goto C
	}
	aR = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	e = aR
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 86042
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+104387, c)
	a = m.M
	goto h
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = az
	i = aA
	goto a
H:
	if 1073741823 < r {
		h = k
		i = A
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	ax = 88
	if aw != 0 {
		h = k
		i = ax
		goto a
	}
	ay = g
	az = k
	aA = ax
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = x
		i = T
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	D = 0
	av = 85
	if au == D {
		ay = e
		az = D
		aA = av
		goto p
	}
	h = D
	i = av
	goto a
c:
	j = m.Env.PyObject_RichCompare(m, e, o, int32(2))
	a = m.M
	if j == 0 {
		goto q
	}
	a3 = m.G12
	if j == a3 {
		goto r
	}
	a4 = m.G11
	if j == a4 {
		goto r
	}
	a5 = m.G5
	if j != a5 {
		goto I
	}
r:
	a6 = m.G12
	z = base.B2i32(j == a6)
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if z < 0 {
		goto q
	}
	p = z
	goto d
w:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G23
	if y == aZ {
		goto c
	}
	a0 = m.G24
	if y != a0 {
		goto K
	}
	if e != o {
		goto c
	}
	p = 1
	goto d
K:
	a1 = m.G25
	if y != a1 {
		goto c
	}
	if e == o {
		p = 1
		goto d
	}
	a2 = m.Env.PyUnicode_Equal(m, e, o)
	a = m.M
	p = base.B2i32(a2 != 0)
	goto d
I:
	a7 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	z = a7
	goto J
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	C = 0
	aq = m.Env.PyObject_VectorcallMethod(m, bo, c+24, int32(-2147483646), C)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	if aq != 0 {
		E = aq
		F = C
		goto m
	}
	h = C
	i = 91
	goto a
z:
	ba = m.G5
	if k == ba {
		goto M
	}
	bb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[126])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ad == 0 {
		goto N
	}
	bd = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	g = bd
O:
	A = 88
	if g == 0 {
		h = k
		i = A
		goto a
	}
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[127])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto P
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	f = bh
Q:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto H
	}
	if 1073741823 < r {
		goto u
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = m.Env.PyObject_VectorcallMethod(m, bk, c+24, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto f
	}
	B = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		al = B
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto f
	}
	al = ak
S:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if ai == 0 {
		h = k
		i = A
		goto a
	}
	E = ai
	F = k
	goto m
M:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = m.G5
	if an <= 1073741823 {
		goto T
	}
	s = d
	t = bl
	goto B
N:
	be = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	g = be
	goto O
P:
	bi = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	f = bi
	goto Q
T:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	bm = m.G5
	G = d
	H = bm
	I = ao
	goto A
}
func Fn4856(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G56
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G56
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, K, aP, s, L, B, N, C, O, aQ, aR, D, P, E, Q int32
	var t, aS, aT, aU, aV, aW, R, F, G, S, aX, T, U, H, k, l int32
	var aY, aZ, a0, a1, V, e, c, W, a2, X, a3, Y, a4, a5, d, a6 int32
	var a7, Z, aa, f, a8, a9, u, g, ab, ac, ad, ae, ba, af, I, bb int32
	var ag, h, o, ah, p, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, n, i, ax, ay, az, aA, aB, aC, aD, J, aE, v int32
	var w, aF, aG, j, x, aH, aI, q, y, bc, bd, be, z, aJ, aK, A int32
	var aL, aM, aN, r int32
	var bf int64
	_, _ = aU, be
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 32160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+104387, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aN = m.G1
	Fn4974(m, aN+32116, 117, aN+960)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 32160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+104387, b+32)
	a = m.M
	goto b
z:
	q = k + 2
	goto a
A:
	q = k + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
B:
	a2 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[131])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Y == 0 {
		goto C
	}
	a4 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	d = a4
D:
	if d != 0 {
		goto E
	}
	n = c
	i = 0
h:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if i == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aD = m.G1
	Fn4974(m, aD+32116, 127, aD+960)
	a = m.M
	J = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == J {
		j = J
		goto j
	}
	v = aE
	w = J
F:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		j = w
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		j = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = j
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		r = j
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		r = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = j
	goto d
o:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto G
	}
	F = l2
	G = b + 56 + l2<<2
	S = R
H:
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if aX == 0 {
		q = F
		goto a
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto H
	}
	H = T
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = H
	l = b + 56 + H<<2
I:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY == 0 {
		q = k
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aZ != 0 {
		goto J
	}
	q = k + 1
	goto a
w:
	aV = m.G1
	aW = Fn5019(m, l3, L, b+64, b+56, l2, s, aV+32160)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto e
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aQ = m.G1
	aR = Fn5019(m, l3, L, b+64, b+56, l2, s, aQ+32160)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto m
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a1 == 0 {
		goto A
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto e
C:
	a5 = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	d = a5
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G25
	if a6 != a7 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		f = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	f = e
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G22
	if a8 != a9 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ba = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[132])))
	if af == 0 {
		goto S
	}
	h = af
	o = u
	ah = b + 64
	p = g
	ai = 1
T:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
U:
	ak = m.Env.PyObject_Vectorcall(m, o, ah, ai, h)
	a = m.M
	if p == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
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
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if ak == 0 {
		goto f
	}
	v = c
	w = ak
	goto F
O:
	aa = m.Env.PyObject_Str(m, e)
	a = m.M
	if aa != 0 {
		f = aa
		goto p
	}
	n = c
	i = 0
	goto h
S:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	n = u
	i = f
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bb = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[132])))
	if ag == I {
		n = c
		i = f
		goto h
	}
	h = ag
	o = c
	ah = b + 68
	p = I
	ai = -2147483648
	goto T
}
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+104387, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn5325(m, aO+84156, 794, aO+878)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+104387, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[135])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[136])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G22
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn5318(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn5325(m, aF+84156, 796, aF+878)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn5429(m, l3, Q, b+56, b+72, l2, v, aW+84252)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn5429(m, l3, Q, b+56, b+72, l2, v, aR+84252)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn5325(m, ay+84156, 796, ay+878)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn5328(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn5333(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn5334(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn5726(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G56
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G56
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, J, aL, s, K, y, L, z, N, aM, aN, A, O, B, P int32
	var t, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E, i, j int32
	var aU, aV, aW, aX, U, aY, V, F, c, aZ, W, a0, a1, d, X, a2 int32
	var k, a3, a4, G, a5, a6, a7, a8, f, a9, ba, bb, bc, bd, H, Y int32
	var Z, l, aa, ab, ac, ad, be, bf, ae, bg, bh, bi, e, af, n, ag int32
	var ah, bj, bk, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, g, aw, ax, ay, az, aA, I, o, p, aB, aC, h, u, aD, aE int32
	var q, v, bl, bm, bn, w, aF, aG, x, aH, aI, aJ, r int32
	var bo int64
	_, _ = aQ, bn
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	K = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 65317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+104387, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aJ = m.G1
	Fn5516(m, aJ+65277, 1555, aJ+2659)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 65317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21106
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, v+104387, b+32)
	a = m.M
	goto c
B:
	q = i + 2
	goto b
C:
	q = i + 3
	goto b
f:
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[139])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if W == 0 {
		goto D
	}
	a0 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a0
E:
	X = 1567
	if d == 0 {
		g = X
		goto a
	}
	a2 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[140])))
	a3 = m.G5
	if k != a3 {
		goto F
	}
	a4 = m.G5
	if d != a4 {
		goto g
	}
	l = 1
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
G:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+4))
	be = m.G10
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[141])))
	if ad == be {
		goto H
	}
	bg = m.G38
	if ad != bg {
		goto I
	}
H:
	bh = Fn5674(m, F, ae)
	a = m.M
	e = bh
J:
	if e == 0 {
		goto n
	}
	if l != 0 {
		goto K
	}
	af = -1
L:
	n = Fn5647(m, e, af, 1)
	a = m.M
	if n == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ai != 0 {
		o = c
		p = ai
		goto r
	}
	g = 1568
a:
	aw = m.G1
	Fn5516(m, aw+65277, g, aw+2659)
	a = m.M
	o = c
	p = 0
r:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		h = p
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		h = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		r = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		r = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = h
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto M
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
N:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		q = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto N
	}
	E = S
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
O:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		q = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto P
	}
	q = i + 1
	goto b
y:
	aR = m.G1
	aS = Fn5653(m, l3, K, b+56, b+72, l2, s, aR+65317)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn5653(m, l3, K, b+56, b+72, l2, s, aM+65317)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
P:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto C
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto O
	}
	goto f
D:
	a1 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a1
	goto E
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5516(m, az+65277, ay, az+2659)
	a = m.M
	I = 0
	if aA == I {
		h = I
		goto j
	}
	o = aA
	p = I
	goto r
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	as = 1568
	if e == 0 {
		g = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		g = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 1568
	if au == 0 {
		ax = e
		ay = av
		goto t
	}
	g = av
	goto a
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		g = X
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = 1567
	if ao != 0 {
		g = ap
		goto a
	}
	ax = d
	ay = ap
	goto t
g:
	f = m.Env.PyObject_RichCompare(m, d, k, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	a9 = m.G12
	if f == a9 {
		goto w
	}
	ba = m.G11
	if f == ba {
		goto w
	}
	bb = m.G5
	if f != bb {
		goto U
	}
w:
	bc = m.G12
	H = base.B2i32(f == bc)
V:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto x
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if H < 0 {
		goto v
	}
	l = H
	goto h
F:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G23
	if G == a5 {
		goto g
	}
	a6 = m.G24
	if G != a6 {
		goto W
	}
	if d != k {
		goto g
	}
	l = 1
	goto h
W:
	a7 = m.G25
	if G != a7 {
		goto g
	}
	if d == k {
		l = 1
		goto h
	}
	a8 = m.Env.PyUnicode_Equal(m, d, k)
	a = m.M
	l = base.B2i32(a8 != 0)
	goto h
U:
	bd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	H = bd
	goto V
I:
	bi = m.Env.PyObject_GetItem(m, F, ae)
	a = m.M
	e = bi
	goto J
K:
	af = 0
	goto L
}
func Fn5864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aV, b, aW, K, L, X, aX, aY, g, z, aZ, a0, a1, A, Y int32
	var c, a2, Z, aa, B, ab, a3, ac, ad, p, a4, C, a5, a6, a7, ae int32
	var af, a8, ag, ah, ai, aj, ak, D, al, a9, am, an, h, ba, bb, ao int32
	var ap, aq, ar, as, at, i, au, bc, s, bd, be, bf, bg, bh, d, av int32
	var aw, bi, bj, ax, bk, t, E, ay, N, az, aA, aB, aC, bl, O, F int32
	var aD, aE, j, aF, bm, u, bn, bo, bp, bq, br, e, aG, aH, bs, bt int32
	var P, bu, bv, bw, v, G, aI, Q, aJ, aK, w, x, bx, by, R, S int32
	var f, aL, aM, T, bz, H, aN, aO, aP, aQ, k, l, n, aR, U, aS int32
	var o, q, bA, I, J, y, aT, r int32
	var bB, aU, V int64
	_, _, _, _, _ = a1, a4, a7, ba, by
	W = 0
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aW = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == W {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 52697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 104795
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, C+104387, b)
	a = m.M
b:
	aE = m.G1
	Fn5516(m, aE+52676, 2985, aE+2659)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
f:
	if 1073741823 < I {
		r = y
		goto d
	}
	aT = I + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		r = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = y
	goto d
c:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	I = bA
	J = o
	y = q
	goto f
a:
	Fn5484(m, k)
	a = m.M
	Fn5484(m, l)
	a = m.M
	aR = m.G1
	Fn5516(m, aR+52676, n, aR+2659)
	a = m.M
	U = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS == U {
		r = U
		goto d
	}
	o = aS
	q = U
	goto c
l:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	o = c
	q = aQ
	goto c
v:
	bx = m.G5
	by = Fn5534(m, e, bx, b+64)
	a = m.M
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(R)
	S = 2987
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if f == R {
		k = e
		l = R
		n = S
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = 0
	bz = m.Env.PyList_Sort(m, f)
	a = m.M
	if T <= bz {
		goto w
	}
	k = T
	l = f
	n = S
	goto a
e:
	k = 0
	l = w
	n = x
	goto a
g:
	G = 2987
	aI = m.G1
	Fn5516(m, aI+27549, G, aI+2659)
	a = m.M
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		w = Q
		x = G
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		w = Q
		x = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = Q
	x = G
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
x:
	bm = m.G2
	u = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[150])))
	e = Fn5656(m, bn, bm+2979, bo, j, bp, bq, br)
	a = m.M
	if e == 0 {
		v = j
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bt)
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if bs == P {
		goto v
	}
	bu = m.G1
	bv = m.G26
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+43162)
	a = m.M
	k = e
	l = P
	n = 2987
	goto a
y:
	if Z&33554432 == 0 {
		goto z
	}
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[145])))
	if al < 1 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a9 != 28 {
		goto p
	}
	am = m.G1
	an = al + -1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145]))) = an
	h = *(*int32)(unsafe.Add(a, uint32(am+838996+an<<2)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	ba = m.Env.PyObject_Init(m, h, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
A:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
B:
	bc = m.G2
	s = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	d = Fn5656(m, bd, bc+2978, be, i, bf, bg, bh)
	a = m.M
	if d == 0 {
		t = i
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G32
	if bi != bj {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bk
	J = c
	y = d
	goto f
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ag = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ag != 0 {
		j = ag
		goto n
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		v = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	v = aj
	goto g
E:
	if g == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if Z&536870912 == 0 {
		goto y
	}
	aa = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[153])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[154])))
	if ab < 1 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if a3 != 20 {
		goto r
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[154]))) = ad
	p = *(*int32)(unsafe.Add(a, uint32(ac+838996+ad<<2)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	a4 = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	j = p
	goto n
j:
	if l2 != 1 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	c = A
	goto i
k:
	aX = m.G1
	aY = Fn5653(m, l3, l1+l2<<2, b+64, b+76, l2, K, aX+52697)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY < 0 {
		goto E
	}
	if l2 != 0 {
		c = g
		goto i
	}
	if g != 0 {
		c = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 52697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, z+104387, b+32)
	a = m.M
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto k
s:
	if 1073741823 < O {
		o = c
		q = F
		goto c
	}
	aD = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD == 0 {
		aP = d
		aQ = F
		goto l
	}
	o = c
	q = F
	goto c
C:
	aC = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if aC != 0 {
		goto H
	}
	k = d
	l = 0
	n = 2989
	goto a
D:
	aB = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	O = aB
	F = d
	goto s
h:
	E = 2989
	ay = m.G1
	Fn5516(m, ay+27549, E, ay+2659)
	a = m.M
	N = 0
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		w = N
		x = E
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		w = N
		x = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = 0
	l = N
	n = E
	goto a
z:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto I
	}
	r = c
	goto d
p:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ao = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if ao != 0 {
		i = ao
		goto A
	}
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		t = ap
		goto h
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	goto h
I:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	I = at
	J = c
	y = c
	goto f
H:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bl
	F = aC
	goto s
w:
	H = m.Env.PyList_AsTuple(m, f)
	a = m.M
	if H == 0 {
		k = T
		l = f
		n = S
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		o = c
		q = H
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		o = c
		q = H
		goto c
	}
	aP = f
	aQ = H
	goto l
}
func Fn5875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+104387, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn5516(m, aO+84216, 3227, aO+2659)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+104387, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[158])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[159])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G22
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn5509(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn5516(m, aF+84216, 3228, aF+2659)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn5653(m, l3, Q, b+56, b+72, l2, v, aW+84252)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn5653(m, l3, Q, b+56, b+72, l2, v, aR+84252)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn5516(m, ay+84216, 3228, ay+2659)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn5519(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn5520(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn5521(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, c, I, i, j, o, J, K, L, N, p, O, P, Q, R int32
	var q, S, T, U, V, r, W, X, Y, Z, s, aa, ab, ac, ad, t int32
	var ae, af, ag, ah, u, ai, aj, ak, al, v, am, an, ao, ap, aq, k int32
	var ar, as, at, au, e, av, aw, ax, ay, w, az, l, f, x, y, aA int32
	var z, g, aB, aC, aD, A, B, aE, aF, aG, aH, aI, n, h, C, D int32
	var E, F, G int32
	var d, aJ, aK, aL, aM, aN int64
	_, _, _, _ = au, ax, aD, aI
	H = m.G0
	b = H - 192
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 104795
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+104387, b+16)
	a = m.M
a:
	n = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+144+n)))
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	E = n + 4
	if E != 40 {
		n = E
		goto i
	}
	F = m.G1
	Fn5905(m, F+55552, 485, F+1278)
	a = m.M
	G = 0
j:
	m.G0 = b + 192
	return G
f:
	B = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, B+91793, b+80)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 104795
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, g+104387, b+48)
	a = m.M
	goto a
l:
	ay = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= w {
		goto m
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = w + 1
m:
	l = 0
n:
	f = *(*int32)(unsafe.Add(a, uint32(b+144+l)))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	aA = m.G5
	z = l + 4
	if z != 40 {
		l = z
		goto n
	}
	G = aA
	goto j
d:
	if l2 != 1 {
		goto h
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 55621
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+91793, b)
	a = m.M
	goto a
e:
	J = m.G1
	K = Fn5962(m, l3, l1+l2<<2, b+96, b+144, l2, i, J+55621)
	a = m.M
	if K < 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if L != 0 {
		goto o
	}
	N = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p {
		goto p
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = p + 1
p:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Q != 0 {
		goto q
	}
	R = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < q {
		goto r
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = q + 1
r:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if U != 0 {
		goto s
	}
	V = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto t
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = r + 1
t:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Y != 0 {
		goto u
	}
	Z = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto v
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
v:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ac != 0 {
		goto w
	}
	ad = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < t {
		goto x
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = t + 1
x:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ag != 0 {
		goto y
	}
	ah = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u {
		goto z
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = u + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak != 0 {
		goto A
	}
	al = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < v {
		goto B
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = v + 1
B:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
A:
	if l2 != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto k
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap != 0 {
		goto D
	}
	A = b + 96 | 4
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	goto e
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq != 0 {
		goto l
	}
	A = b + 96 | 8
	goto f
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, T, aR, z, U, H, V, I, W, aS, aT, J, X, K, Y int32
	var A, aU, aV, aW, aX, aY, Z, L, N, aa, aZ, ab, ac, O, q, r int32
	var a0, a1, a2, a3, ad, ae, j, c, a4, P, a5, s, af, ag, a6, a7 int32
	var a8, ah, k, ai, aj, ak, al, am, an, Q, a9, ao, ba, ap, bb, bc int32
	var t, u, bd, aq, be, ar, bf, bg, B, as, at, d, bh, au, bi, av int32
	var bj, bk, v, aw, bl, ax, bm, ay, bn, bo, C, f, e, az, aA, aB int32
	var aC, aD, w, aE, R, l, n, o, p, aF, S, aG, g, h, aH, aI int32
	var i, D, aJ, aK, x, E, bp, bq, br, F, aL, aM, G, aN, aO, aP int32
	var y int32
	var bs int64
	_, _ = aW, br
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bs = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21106
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, A+104387, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aP = m.G1
	Fn5905(m, aP+83398, 1138, aP+1278)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+104387, b+32)
	a = m.M
	goto d
v:
	x = q + 2
	goto c
w:
	x = q + 3
	goto c
g:
	ae = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[169])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[170])))
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a4, P, a5)
	a = m.M
	if s == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	k = s
l:
	ai = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ai == -1 {
		aE = k
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if ai != 0 {
		goto y
	}
	al = m.G11
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		Q = al
		goto z
	}
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	Q = an
z:
	if c != 0 {
		g = c
		h = Q
		goto b
	}
	i = Q
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		y = i
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		y = i
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = i
	goto f
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		O = l2
		goto A
	}
	L = l2
	N = b + 72 + l2<<2
	aa = Z
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ == 0 {
		x = L
		goto c
	}
	ab = L + 1
	ac = aa + -1
	if ac != 0 {
		L = ab
		N = N + 4
		aa = ac
		goto B
	}
	O = ab
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = O
	r = b + 72 + O<<2
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 == 0 {
		x = q
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a1 != 0 {
		goto D
	}
	x = q + 1
	goto c
s:
	aX = m.G1
	aY = Fn5962(m, l3, U, b+56, b+72, l2, z, aX+83556)
	a = m.M
	if aY < 0 {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	aS = m.G1
	aT = Fn5962(m, l3, U, b+56, b+72, l2, z, aS+83556)
	a = m.M
	if aT < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if a2 == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a3 == 0 {
		goto w
	}
	ad = q + 4
	if ad != 2 {
		q = ad
		r = r + 16
		goto C
	}
	goto g
b:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		i = h
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto h
a:
	Fn5883(m, n)
	a = m.M
	Fn5883(m, l)
	a = m.M
	Fn5883(m, o)
	a = m.M
	Fn5883(m, p)
	a = m.M
	aF = m.G1
	Fn5905(m, aF+83398, 1139, aF+1278)
	a = m.M
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == S {
		i = S
		goto h
	}
	g = aG
	h = S
	goto b
m:
	R = 0
	l = R
	n = aE
	o = R
	p = R
	goto a
p:
	aE = 0
	goto m
x:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto I
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ah = Fn5908(m, P)
	a = m.M
	if ah == 0 {
		goto p
	}
	k = ah
	goto l
y:
	a9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[171])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ap == 0 {
		goto J
	}
	bb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	t = bb
K:
	u = 0
	if t != 0 {
		goto L
	}
	as = 0
M:
	at = 0
	l = at
	n = as
	o = at
	p = u
	goto a
J:
	bc = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	t = bc
	goto K
N:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto O
	}
	l = B
	n = t
	o = 0
	p = u
	goto a
L:
	bd = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[172])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ar == 0 {
		goto P
	}
	bf = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	B = bf
Q:
	if B != 0 {
		goto N
	}
	as = t
	goto M
P:
	bg = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	B = bg
	goto Q
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[171])))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto R
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	v = bj
S:
	if v != 0 {
		goto T
	}
	aw = 0
	l = aw
	n = aw
	o = d
	p = u
	goto a
R:
	bk = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	v = bk
	goto S
T:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[172])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto U
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	C = bn
V:
	if C != 0 {
		goto W
	}
	l = v
	n = 0
	o = d
	p = u
	goto a
U:
	bo = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	C = bo
	goto V
W:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		l = v
		n = C
		o = d
		p = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	e = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if e == 0 {
		az = 0
		l = az
		n = az
		o = d
		p = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		g = c
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	h = e
	goto b
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+104387, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn6406(m, aO+84110, 1006, aO+1553)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+104387, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G22
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn6392(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn6406(m, aF+84110, 1008, aF+1553)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn6510(m, l3, Q, b+56, b+72, l2, v, aW+84252)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn6510(m, l3, Q, b+56, b+72, l2, v, aR+84252)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn6406(m, ay+84110, 1008, ay+1553)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn6409(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn6414(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn6415(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+104387, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn6406(m, aO+84008, 1522, aO+1553)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+104387, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G22
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn6392(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn6406(m, aF+84008, 1524, aF+1553)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn6510(m, l3, Q, b+56, b+72, l2, v, aW+84252)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn6510(m, l3, Q, b+56, b+72, l2, v, aR+84252)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn6406(m, ay+84008, 1524, ay+1553)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn6409(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn6414(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn6415(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn6612(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G56
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G56
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn6957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, c, d, a3, a4, aa, H, a5, a6, a7, j, ab, a8, a9, ba, ac int32
	var bb, bc, ad, ae, af, I, t, J, bd, ag, ah, K, be, bf, b, s int32
	var u, k, bg, bh, ai, bi, L, aj, N, ak, al, O, P, am, an, bj int32
	var bk, bl, ao, ap, aq, ar, as, at, Q, v, au, av, bm, aw, R, bn int32
	var ax, bo, bp, f, ay, w, bq, br, bs, bt, az, aA, aB, aC, aD, bu int32
	var aE, S, bv, aF, bw, bx, h, x, by, aG, T, bz, aH, bA, bB, l int32
	var bC, bD, e, aI, aJ, U, bE, aK, aL, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, y, bQ, V, z, aM, g, aN, bR, bS, bT, aO, i int32
	var aP, aQ, bU, bV, bW, aR, aS, aT, aU, aV, aW, aX, A, aY, aZ, W int32
	var B, C, D, a0, E, F, X, n, o, p, q, r, Y, bX, a1, G int32
	var Z int32
	_ = ba
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a3 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		Z = 0
	}
k:
	m.G0 = c + 32
	return Z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6820(m, l0)
	a = m.M
	Z = G
	goto k
a:
	Fn6783(m, q)
	a = m.M
	Fn6783(m, n)
	a = m.M
	Fn6783(m, r)
	a = m.M
	Fn6783(m, p)
	a = m.M
	Y = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == Y {
		G = Y
		goto b
	}
	a1 = m.G1
	Fn6938(m)
	a = m.M
	Fn6807(m, a1+29050, o, a1+839)
	a = m.M
	G = Y
	goto b
c:
	X = 0
	n = X
	o = E
	p = F
	q = X
	r = X
	goto a
d:
	a0 = 0
	n = a0
	o = B
	p = C
	q = D
	r = a0
	goto a
e:
	k = u
y:
	if s != 0 {
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = m.G37
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg != bh {
		goto A
	}
	if ai <= k {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bi+k<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj < 1073741824 {
		al = aj
		O = L
		goto l
	}
	P = L
m:
	at = P
	Q = k + 1
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	bm = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[177])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ax == 0 {
		goto C
	}
	bo = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, R, aw)
	a = m.M
	f = bo
D:
	ay = 182
	w = 0
	if f == w {
		B = ay
		C = w
		D = b
		goto d
	}
	bq = m.G12
	if f == bq {
		goto n
	}
	br = m.G11
	if f == br {
		goto n
	}
	bs = m.G5
	if f != bs {
		goto E
	}
n:
	bt = m.G12
	aB = base.B2i32(f == bt)
F:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if aB == 0 {
		k = Q
		goto y
	}
	bu = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[178])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aF == 0 {
		goto G
	}
	bw = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, S, aE)
	a = m.M
	h = bw
H:
	x = 180
	if h == 0 {
		B = x
		C = w
		D = b
		goto d
	}
	by = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[178])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aH == 0 {
		goto I
	}
	bA = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, T, aG)
	a = m.M
	l = bA
J:
	if l == 0 {
		W = w
		goto h
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	e = Fn6806(m, bD, c+20, -2147483647)
	a = m.M
	if e != 0 {
		goto K
	}
	n = h
	o = x
	p = 0
	q = b
	r = l
	goto a
x:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	if l2 == K {
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = ah
	s = be
	u = bf
	goto e
w:
	a4 = m.G5
	if l2 == a4 {
		goto M
	}
	aa = 180
	H = 0
	if l2 == H {
		E = aa
		F = H
		goto c
	}
	a5 = m.G1
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.Env.PyErr_SetString(m, a7, a5+29677)
	a = m.M
	E = aa
	F = H
	goto c
M:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = ab + 99464
		a8 = m.G35
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
		ba = m.Env.PyErr_Format(m, a9, ab+5851, c)
		a = m.M
		E = 181
		F = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = m.G37
	if ac == bb {
		goto N
	}
	bc = m.G32
	if ac != bc {
		goto O
	}
N:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad <= 1073741823 {
		goto P
	}
	b = j
	s = 0
	u = 0
	goto e
O:
	af = 181
	I = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == I {
		E = af
		F = I
		goto c
	}
	J = 0
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ag == J {
		n = J
		o = af
		p = I
		q = t
		r = J
		goto a
	}
	b = t
	s = ag
	u = -1
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	ae = 0
	b = j
	s = ae
	u = ae
	goto e
L:
	B = 180
	C = K
	D = ah
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		G = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	G = as
	goto b
z:
	am = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if am != 0 {
		at = am
		Q = k
		goto B
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto f
	}
	bj = m.G27
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn6831(m, an, bk)
	a = m.M
	if bl != 0 {
		goto Q
	}
	B = 181
	C = 0
	D = b
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
	P = O
	goto m
A:
	if ai <= k {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		P = N
		goto m
	}
	al = ak
	O = N
	goto l
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
C:
	bp = m.Env.PyObject_GetAttr(m, R, aw)
	a = m.M
	f = bp
	goto D
E:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aB = aA
		goto F
	}
	n = f
	o = ay
	p = 0
	q = b
	r = az
	goto a
G:
	bx = m.Env.PyObject_GetAttr(m, S, aE)
	a = m.M
	h = bx
	goto H
I:
	bB = m.Env.PyObject_GetAttr(m, T, aG)
	a = m.M
	l = bB
	goto J
h:
	n = h
	o = x
	p = W
	q = b
	r = 0
	goto a
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G25
	if U != bE {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto S
	}
	g = e
i:
	aN = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = Fn6946(m, c+16, 3, bT+18, aO<<25>>31+int32(uint32(aO)>>2)&7)
	a = m.M
	if i != 0 {
		goto T
	}
	n = h
	o = x
	p = 0
	q = b
	r = g
	goto a
r:
	if 1073741823 < V {
		g = z
		goto i
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = z
	goto i
R:
	bF = m.G24
	if U != bF {
		goto U
	}
	bG = m.G24
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+44))
	bI = m.T0[bH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = bI
s:
	if y == 0 {
		W = e
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bQ
	z = y
	goto r
S:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	V = aL
	z = e
	goto r
U:
	bJ = m.G23
	if U == bJ {
		bK = m.G23
		bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
		bM = m.T0[bL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		y = bM
		goto s
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[182])))
	bP = m.Env.PyObject_Format(m, e, bO)
	a = m.M
	y = bP
	goto s
T:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[183])))
	bW = m.Env.PyObject_GetOptionalAttr(m, h, bV, c+28)
	a = m.M
	if bW != 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
W:
	aT = i
X:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Z = aT
	goto k
V:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aS == 0 {
		W = i
		goto h
	}
	aT = aS
	goto X
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, aR, C, D, Q, aS, aT, o, v, aU, aV, aW, w, R int32
	var n, E, f, S, aX, aY, T, x, aZ, a0, a1, U, V, W, X, y int32
	var a2, Y, F, d, z, e, g, a3, a4, Z, a5, G, aa, H, ab, I int32
	var ac, J, ad, ae, a6, a7, a8, af, ag, ah, ai, A, c, aj, ak, a9 int32
	var ba, bb, bc, al, am, an, ao, bd, K, be, r, ap, aq, bf, bg, bh int32
	var ar, h, bi, bj, L, N, as, at, au, av, s, q, aw, ax, p, ay int32
	var az, aA, aB, bk, O, bl, bm, aC, aD, i, j, aE, aF, k, l, aG int32
	var aH, aI, aJ, aK, aL, aM, t, B, aN, aO, aP, u int32
	var bn int64
	_, _ = aW, a1
	P = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aR = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == P {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 12641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104795
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, x+104387, b)
	a = m.M
a:
	aP = m.G1
	Fn6807(m, aP+12612, 281, aP+839)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		u = t
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		u = t
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		u = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = t
	goto e
c:
	aM = m.G1
	Fn6807(m, aM+12612, 282, aM+839)
	a = m.M
	t = E
	goto p
b:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if k == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
h:
	e = 0
	g = F
i:
	if z != 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G37
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 != a4 {
		goto E
	}
	if Z <= g {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a5+g<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	A = g + 1
	c = J
F:
	if e == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a9 = m.G12
	if c == a9 {
		goto t
	}
	ba = m.G11
	if c == ba {
		goto t
	}
	bb = m.G5
	if c != bb {
		goto G
	}
t:
	bc = m.G12
	an = base.B2i32(c == bc)
H:
	if an == 0 {
		e = c
		g = A
		goto i
	}
	ao = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[185])))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[186])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if r == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		h = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	h = r
u:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = m.G22
	if bi == bj {
		goto J
	}
	s = h
	q = 0
	aw = -2147483647
	ax = b + 60
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	p = Fn6806(m, s, ax, aw)
	a = m.M
	if q == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if p != 0 {
		goto L
	}
	i = c
	j = 0
d:
	if i == 0 {
		k = d
		l = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		k = d
		l = j
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		k = d
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = d
	l = j
	goto b
M:
	X = 0
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto N
	}
	k = 0
	l = X
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	W = 0
	F = W
	d = n
	z = W
	goto h
P:
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	E = 0
	f = m.Env.PyList_New(m, E)
	a = m.M
	if f == E {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = m.G37
	if S == aX {
		goto Q
	}
	aY = m.G32
	if S != aY {
		goto M
	}
Q:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T <= 1073741823 {
		goto O
	}
	F = 0
	d = n
	z = 0
	goto h
n:
	if l2 != 1 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	n = w
	goto l
o:
	aS = m.G1
	aT = Fn6927(m, l3, l1+l2<<2, b+56, b+52, l2, C, aS+12641)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < 0 {
		goto P
	}
	if l2 != 0 {
		n = o
		goto l
	}
	if o != 0 {
		n = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 12641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+104387, b+32)
	a = m.M
	goto a
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto o
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if Y == 0 {
		k = y
		l = X
		goto b
	}
	F = -1
	d = y
	z = Y
	goto h
w:
	i = c
	j = p
	goto d
f:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto x
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if e == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	t = f
	goto p
D:
	ad = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		A = g
		c = ad
		goto F
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto f
	}
	a6 = m.G27
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = Fn6831(m, ae, a7)
	a = m.M
	if a8 != 0 {
		goto T
	}
	i = e
	j = 0
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
E:
	if Z <= g {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
G:
	al = 0
	am = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if am < al {
		i = c
		j = al
		goto d
	}
	an = am
	goto H
I:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto y
	}
	bf = m.G17
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, aq, bg)
	a = m.M
	if bh != 0 {
		goto U
	}
	i = c
	j = 0
	goto d
y:
	ar = Fn6810(m, K)
	a = m.M
	if ar != 0 {
		h = ar
		goto u
	}
	i = c
	j = 0
	goto d
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
V:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
W:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	s = L
	q = N
	aw = 2
	ax = b + 56
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(bk <= O) {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = O + 1
		bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(bl+O<<2))) = p
		e = c
		g = A
		goto i
	}
	bm = m.Env.PyList_Append(m, f, p)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if bm == 0 {
		e = c
		g = A
		goto i
	}
	goto w
	goto w
}
func Fn7214(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G56
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G56
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn7487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aO, b, aP, y, z, I, A, aQ, aR, f, u, aS, aT, aU, v int32
	var J, l, K, aV, B, aW, n, L, w, aX, aY, aZ, N, O, P, a0 int32
	var a1, a2, Q, c, R, a3, C, a4, o, S, T, a5, a6, a7, U, e int32
	var a8, V, a9, W, ba, bb, d, X, Y, bc, Z, bd, aa, be, bf, g int32
	var bg, bh, D, E, ab, ac, ad, ae, p, h, af, ag, ah, q, ai, aj int32
	var ak, al, am, an, ao, bi, bj, F, G, ap, aq, ar, as, r, i, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, j, k, aE, aF, aG, aH int32
	var aI, aJ, aK, s, x, aL, aM, aN, t int32
	var bk int64
	_, _ = aU, aZ
	H = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aP = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == H {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 71633
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+104387, b)
	a = m.M
b:
	aN = m.G1
	Fn7346(m, aN+71509, 271, aN+1454)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		t = s
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		t = s
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = s
	goto c
a:
	aK = m.G1
	Fn7346(m, aK+71509, 272, aK+1454)
	a = m.M
	s = 0
	goto k
d:
	R = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[190])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a3, C, a4)
	a = m.M
	if o == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		e = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	e = o
l:
	a8 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[190])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if W == 0 {
		goto A
	}
	ba = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = ba
B:
	if d == 0 {
		aD = e
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[191])))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aa == 0 {
		goto C
	}
	be = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	g = be
D:
	if g != 0 {
		goto E
	}
	j = d
	k = 0
o:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if j == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
F:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto G
	}
	a0 = m.G17
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, P, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Q = Fn7352(m, B)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = Q
	goto d
H:
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	K = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[188])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[189])))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aV, B, aW)
	a = m.M
	if n == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	c = n
	goto d
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto f
j:
	A = 0
	aQ = m.G1
	aR = Fn7464(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aQ+71633, A)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < A {
		goto H
	}
	if l2 != 0 {
		l = f
		goto f
	}
	if f != 0 {
		l = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 71633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+104387, b+32)
	a = m.M
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
m:
	j = 0
	k = aD
	goto o
q:
	aD = 0
	goto m
z:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, T, a6)
	a = m.M
	if a7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn7352(m, C)
	a = m.M
	if U == 0 {
		goto q
	}
	e = U
	goto l
A:
	bb = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = bb
	goto B
C:
	bf = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	g = bf
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G22
	if bg == bh {
		goto L
	}
	p = d
	h = 0
	af = b + 60
	ag = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ah = 0
	q = Fn7343(m, p, af, ag, ah)
	a = m.M
	if h == ah {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q != 0 {
		goto N
	}
	ao = 0
	j = ao
	k = ao
	goto o
L:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
P:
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
	p = D
	h = E
	af = b + 56
	ag = 2
	goto M
N:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G22
	if bi == bj {
		goto Q
	}
	r = c
	i = 0
	at = b + 60
	au = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	av = 0
	aw = Fn7343(m, r, at, au, av)
	a = m.M
	if i == av {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if aw != 0 {
		s = aw
		goto k
	}
	goto a
Q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
T:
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
	r = F
	i = G
	at = b + 56
	au = 2
	goto R
}
func Fn7596(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G56
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G56
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn8573(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G56
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G56
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aK, b, e, aL, z, A, F, aM, aN, h, t, aO, aP, aQ, u int32
	var G, f, H, aR, B, aS, o, I, v, aT, aU, aV, J, K, L, aW int32
	var aX, aY, N, c, aZ, O, a0, P, a1, a2, d, Q, R, w, a3, a4 int32
	var i, S, C, T, U, V, a5, W, a6, X, a7, a8, g, a9, Y, ba int32
	var Z, bb, bc, l, aa, ab, bd, be, D, E, ac, ad, ae, af, p, n int32
	var ag, ah, ai, x, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, j, k, aw, ax, ay, az, aA, aB, aC, q, y, aD, aE, aF, aG int32
	var aH, aI, aJ, r int32
	var bf int64
	_, _ = aQ, aV
	s = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == s {
		r = s
		goto c
	}
	aL = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 17189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+104387, b)
	a = m.M
b:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aJ = m.G1
	Fn8637(m, aJ+17162, 832, aJ+2181)
	a = m.M
	r = s
c:
	m.G0 = b + 96
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		r = q
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = q
	goto c
a:
	aC = m.G1
	Fn8637(m, aC+17162, 837, aC+2181)
	a = m.M
	q = 0
	goto d
f:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[195])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if P == 0 {
		goto x
	}
	a1 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	d = a1
y:
	if d != 0 {
		goto z
	}
	Q = 0
	j = Q
	k = Q
g:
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
	if j == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if k == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
A:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto B
	}
	aW = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, L, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	N = Fn8640(m, B)
	a = m.M
	if N == 0 {
		goto a
	}
	c = N
	goto f
C:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
i:
	H = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[193])))
	B = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if o == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		c = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	c = o
	goto f
l:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	f = u
	goto i
m:
	aM = m.G1
	aN = Fn8768(m, l3, l1+l2<<2, b+64, e, b+60, l2, z, aM+17189, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto C
	}
	if l2 != 0 {
		f = h
		goto i
	}
	if h != 0 {
		f = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 17189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+104387, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
x:
	a2 = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	d = a2
	goto y
z:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
F:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	i = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483647), w)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto j
	}
	C = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		U = C
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto j
	}
	U = T
G:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if i == 0 {
		j = 0
		k = w
		goto g
	}
	a5 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[197])))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if X == 0 {
		goto H
	}
	a7 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	g = a7
I:
	if g == 0 {
		j = i
		k = w
		goto g
	}
	a9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[198])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if Z == 0 {
		goto J
	}
	bb = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, Y)
	a = m.M
	l = bb
K:
	if l != 0 {
		goto L
	}
	j = i
	k = g
	goto g
H:
	a8 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	g = a8
	goto I
J:
	bc = m.Env.PyObject_GetAttr(m, g, Y)
	a = m.M
	l = bc
	goto K
L:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G22
	if bd == be {
		goto M
	}
	p = c
	n = 0
	ag = b + 64 | 4
	ah = -2147483644
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ai = 0
	x = Fn8623(m, p, ag, ah, ai)
	a = m.M
	if n == ai {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if x == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		q = at
		goto d
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	q = av
	goto d
M:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = D
	n = E
	ag = b + 64
	ah = 5
	goto N
}
func Fn9035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a6, d, T, a7, G, a8, u, U, a9, V, W, ba, bb, bc, H, bd int32
	var v, I, X, be, bf, bg, J, Y, bh, bi, b, bj, K, Z, bk, bl int32
	var c, aa, bm, L, bn, w, ab, ac, bo, bp, bq, ad, i, br, ae, bs int32
	var af, bt, bu, e, ag, ah, ai, bv, bw, aj, bx, by, ak, al, am, an int32
	var ao, k, ap, bz, N, bA, x, aq, ar, bB, bC, bD, as, j, bE, at int32
	var bF, au, bG, bH, s, av, aw, bI, bJ, O, P, ax, ay, az, aA, t int32
	var y, aB, aC, aD, o, aE, aF, aG, aH, aI, aJ, aK, aL, A, aM, bK int32
	var bL, bM, B, aN, aO, Q, C, R, aP, aQ, D, aR, aS, p, E, aT int32
	var aU, aV, aW, l, n, aX, bN, S, bO, z, aY, aZ, bP, bQ, bR, a0 int32
	var f, g, h, a1, q, r, F, a2, a3, a4, a5 int32
	a6 = m.G0
	d = a6 - 48
	m.G0 = d
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[199])))
	G = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[200])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if u == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if U < 1073741824 {
		goto A
	}
	a9 = m.G5
	if u == a9 {
		goto b
	}
j:
	aW = 0
	l = aW
	n = aW
c:
	aX = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[199])))
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[200])))
	bO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, S, bO)
	a = m.M
	if z == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		q = l
		r = n
		F = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aY + 1
	q = l
	r = n
	F = z
d:
	if q == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	m.G0 = d + 48
	return F
a:
	a1 = m.G1
	Fn8910(m, a1+3952, h, a1+1306)
	a = m.M
	q = f
	r = g
	F = 0
	goto d
k:
	aV = 0
	f = aV
	g = aV
	h = 154
	goto a
b:
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[201])))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		b = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[201])))
	b = bi
C:
	bj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[202])))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		c = K
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[202])))
	c = bl
D:
	aa = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[199])))
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[203])))
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bm, L, bn)
	a = m.M
	if w == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		i = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	i = w
l:
	br = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[204])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if af == 0 {
		goto F
	}
	bt = m.T0[af].(func(*base.Module, int32, int32) int32)(m, i, ae)
	a = m.M
	e = bt
G:
	if e == 0 {
		Q = i
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	ai = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = 25
	am = 31
	an = 2
	ao = 7
	k = Fn9032(m, d+16, 5, bx+by<<1+8, ak<<(uint(al)%32)>>(uint(am)%32)+int32(uint32(ak)>>(uint(an)%32))&ao|(aj<<(uint(al)%32)>>(uint(am)%32)+int32(uint32(aj)>>(uint(an)%32))&ao))
	a = m.M
	if k != 0 {
		goto H
	}
	D = 0
I:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		p = D
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		p = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = D
h:
	E = 157
	if p == 0 {
		f = b
		g = c
		h = E
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		f = b
		g = c
		h = E
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		f = b
		g = c
		h = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = b
	g = c
	h = E
	goto a
n:
	if 1073741823 < I {
		goto o
	}
	X = I + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	be = m.G5
	if v != be {
		goto j
	}
	goto b
z:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto J
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, W, bb)
	a = m.M
	if bc == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	H = Fn8913(m, G)
	a = m.M
	if H == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	v = H
	I = bd
	goto n
A:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	v = u
	I = V
	goto n
o:
	bf = m.G5
	if v != bf {
		goto j
	}
	goto b
E:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto p
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ac, bp)
	a = m.M
	if bq != 0 {
		goto K
	}
	f = b
	g = c
	h = 157
	goto a
p:
	ad = Fn8913(m, L)
	a = m.M
	if ad != 0 {
		i = ad
		goto l
	}
	f = b
	g = c
	h = 157
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
F:
	bu = m.Env.PyObject_GetAttr(m, i, ae)
	a = m.M
	e = bu
	goto G
q:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if e == 0 {
		p = R
		goto h
	}
	D = R
	goto I
g:
	C = Q
	R = 0
	goto q
H:
	ap = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[199])))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[203])))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, N, bA)
	a = m.M
	if x == 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		j = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	j = x
s:
	bE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[207])))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if au == 0 {
		goto M
	}
	bG = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	s = bG
N:
	if s == 0 {
		C = k
		R = j
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G22
	if bI == bJ {
		goto O
	}
	t = 0
	y = e
	aB = d + 8
	aC = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	aD = 0
	o = Fn8906(m, y, aB, aC, aD)
	a = m.M
	if t == aD {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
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
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	A = 157
	if o == 0 {
		f = b
		g = c
		h = A
		goto a
	}
	aM = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[199])))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[200])))
	bM = m.Env.PyDict_SetItem(m, bK, bL, o)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM < 0 {
		goto Q
	}
	if 1073741823 < B {
		l = b
		n = c
		goto c
	}
	aN = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		l = b
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = b
	n = c
	goto c
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto R
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ar, bC)
	a = m.M
	if bD == 0 {
		Q = k
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	as = Fn8913(m, N)
	a = m.M
	if as == 0 {
		Q = k
		goto g
	}
	j = as
	goto s
M:
	bH = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	s = bH
	goto N
O:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
S:
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	t = P
	y = O
	aB = d + 4
	aC = 3
	goto P
Q:
	if 1073741823 < B {
		f = b
		g = c
		h = A
		goto a
	}
	aO = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		f = b
		g = c
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = b
	g = c
	h = A
	goto a
B:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto y
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aZ, bQ)
	a = m.M
	if bR != 0 {
		goto U
	}
	f = l
	g = n
	h = 158
	goto a
y:
	a0 = Fn8913(m, S)
	a = m.M
	if a0 != 0 {
		q = l
		r = n
		F = a0
		goto d
	}
	f = l
	g = n
	h = 158
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, c, a2, h, R, d, p, S, a3, a4, a5, T, a6, a7, U, V int32
	var W, w, X, F, a8, Y, b, x, G, i, a9, ba, Z, bb, H, aa int32
	var I, ab, ac, J, K, ad, ae, bc, bd, be, af, ag, y, ah, z, ai int32
	var aj, bf, f, ak, bg, bh, bi, al, L, bj, bk, bl, am, bm, bn, t int32
	var an, ao, ap, aq, ar, bo, q, N, bp, as, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, u, e, bC, g, at, bD, bE, bF, au, O int32
	var bG, bH, bI, av, bJ, bK, r, aw, ax, bL, A, bM, bN, bO, ay, o int32
	var az, aA, bP, bQ, aB, bR, bS, aC, aD, aE, aF, aG, s, aH, aI, aJ int32
	var aK, bT, P, bU, bV, aL, aM, aN, B, aO, C, D, E, j, k, l int32
	var n, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Q, bW, aZ, v, a0 int32
	_, _, _ = a5, bi, bF
	a1 = m.G0
	c = a1 - 48
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a2 != 0 {
		a0 = 0
		goto B
	}
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = 0
	d = m.Env.PyList_New(m, R)
	a = m.M
	if d == R {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p != 0 {
		goto C
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 99464
	a3 = m.G35
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, S+5851, c)
	a = m.M
	B = 0
e:
	aO = 0
	C = aO
	D = B
	E = aO
f:
	j = C
	k = D
	l = E
	n = 0
b:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if k == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a:
	Q = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == Q {
		v = Q
		goto c
	}
	aZ = m.G1
	Fn9065(m)
	a = m.M
	Fn8910(m, aZ+29050, 395, aZ+1306)
	a = m.M
	v = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8923(m, l0)
	a = m.M
	a0 = v
B:
	m.G0 = c + 48
	return a0
C:
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = m.G37
	if T == a6 {
		goto D
	}
	a7 = m.G32
	if T != a7 {
		goto E
	}
D:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U <= 1073741823 {
		goto F
	}
	b = p
	x = 0
	G = 0
n:
	i = G
j:
	if x != 0 {
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = m.G37
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 != ba {
		goto H
	}
	if Z <= i {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bb+i<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if aa < 1073741824 {
		ac = aa
		J = H
		goto o
	}
	K = H
p:
	y = i + 1
	ah = K
I:
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ah
	if z == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if f != 0 {
		goto J
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + 44986
	bg = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, ak+50000, c+16)
	a = m.M
	B = b
	goto e
E:
	W = 0
	w = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if w != 0 {
		goto K
	}
	X = 0
	C = W
	D = X
	E = X
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	V = 0
	b = p
	x = V
	G = V
	goto n
K:
	F = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	if Y == F {
		j = W
		k = w
		l = F
		n = F
		goto b
	}
	b = w
	x = Y
	G = -1
	goto n
q:
	j = 0
	k = b
	l = e
	n = r
	goto b
r:
	aN = 0
	j = aN
	k = b
	l = aN
	n = s
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		v = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		v = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	v = d
	goto c
G:
	ad = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ad != 0 {
		y = i
		ah = ad
		goto I
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto d
	}
	bc = m.G27
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = Fn8934(m, ae, bd)
	a = m.M
	if be == 0 {
		B = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
	K = J
	goto p
H:
	if Z <= i {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		K = I
		goto p
	}
	ac = ab
	J = I
	goto o
J:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
L:
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&16 == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if am == 0 {
		goto s
	}
	bm = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	t = bm
M:
	an = 0
	if t != 0 {
		goto N
	}
	j = f
	k = b
	l = 0
	n = an
	goto b
s:
	bn = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	t = bn
	goto M
N:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bo = m.G5
	if t == bo {
		i = y
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bp = m.G25
	if N != bp {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		e = q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = bq
l:
	if u == 0 {
		B = b
		goto e
	}
	e = u
P:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if g != 0 {
		goto Q
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at + 44986
	bD = m.G14
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, at+50000, c+32)
	a = m.M
	C = 0
	D = b
	E = e
	goto f
O:
	br = m.G24
	if N == br {
		bs = m.G24
		bt = *(*int32)(unsafe.Add(a, uint32(bs)+44))
		bu = m.T0[bt].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		u = bu
		goto l
	}
	bv = m.G23
	if N == bv {
		bw = m.G23
		bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
		by = m.T0[bx].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		u = by
		goto l
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[208])))
	bB = m.Env.PyObject_Format(m, q, bA)
	a = m.M
	u = bB
	goto l
Q:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
R:
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&16 == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto v
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	r = bJ
S:
	if r == 0 {
		j = g
		k = b
		l = e
		n = an
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bL = m.G1
	A = m.Env.PyObject_Repr(m, r)
	a = m.M
	if A == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[208])))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = m.G25
	if bN == bO {
		o = A
		goto T
	}
	ay = Fn9085(m, A, bM)
	a = m.M
	if ay == 0 {
		goto q
	}
	o = ay
T:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aD = 25
	aE = 31
	aF = 2
	aG = 7
	s = Fn9032(m, c+36, 3, bR+bS+1, aC<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aC)>>(uint(aF)%32))&aG|(aB<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aB)>>(uint(aF)%32))&aG))
	a = m.M
	if s == 0 {
		C = o
		D = b
		E = e
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bT <= P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P + 1
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bU+P<<2))) = s
	i = y
	goto j
v:
	bK = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	r = bK
	goto S
U:
	bV = m.Env.PyList_Append(m, d, s)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if bV == 0 {
		i = y
		goto j
	}
	goto r
	goto r
}
func Fn9095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, a6, b, w, a7, H, k, a8, T, I, U, J, V, a9, o, e int32
	var f, l, ba, bb, h, W, bc, bd, be, x, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, bf, y, n, i, bg, ak, bh, bi, bj int32
	var bk, bl, K, al, L, am, bm, an, N, ao, bn, bo, O, ap, d, aq int32
	var P, bp, bq, br, bs, r, ar, as, at, s, au, g, av, bt, aw, ax int32
	var ay, Q, az, t, aA, R, aB, u, v, aC, aD, aE, aF, z, aG, aH int32
	var aI, aJ, aK, aL, p, A, B, bu, bv, C, aM, aN, aO, aP, D, aQ int32
	var aR, c, j, aS, E, aT, aU, aV, aW, aX, aY, F, aZ, a0, a1, a2 int32
	var G, a3, a4, a5, S int32
	_ = bv
	q = 0
	a6 = m.G0
	b = a6 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	H = a7
A:
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == 0 {
		goto B
	}
	a8 = m.G5
	if k != a8 {
		goto C
	}
B:
	T = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if T != 0 {
		H = T
		goto A
	}
	I = 0
	o = I
	e = I
	f = I
D:
	l = 0
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[210])))
	h = Fn8895(m, bb, l, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == l {
		goto b
	}
	W = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[199])))
	bd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[210])))
	be = m.Env.PyDict_SetItem(m, bc, bd, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if be < 0 {
		goto E
	}
	if 1073741823 < x {
		goto u
	}
	X = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if e == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	if f == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		S = ae
		goto v
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	S = ag
v:
	m.G0 = b + 32
	return S
C:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
F:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
G:
	a9 = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	o = k
	e = J
	f = a9
	goto D
b:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(w)+88))
	bf = m.G3
	y = 578
	if aj == ai {
		c = l
		j = y
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	if n == i {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if ak&67108864 == 0 {
		goto H
	}
	bh = Fn9096(m, n, i)
	a = m.M
	O = bh
w:
	if O == 0 {
		c = l
		j = y
		goto a
	}
g:
	ap = m.G1
	Fn8910(m, ap+30802, 578, ap+1306)
	a = m.M
	Fn9066(m, w, b+28, b+20, b+16)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
I:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = m.G3
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	r = Fn8906(m, bs, b+4, -2147483647, P)
	a = m.M
	if r == P {
		goto h
	}
	ar = 0
	Fn8945(m, r, ar, ar, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(s)+92))
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if g == av {
		goto J
	}
	bt = m.G5
	if g != bt {
		goto K
	}
J:
	aw = 0
	if g == aw {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aB = 0
	u = aB
	v = aB
	aC = aw
L:
	Fn9066(m, s, b+24, b+12, b+8)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+92))
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	if z == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bu == p {
		goto y
	}
	bv = m.Env.PyException_SetTraceback(m, B, p)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = B
	if C == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	D = 580
	if p == 0 {
		c = d
		j = D
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = d
		j = D
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		c = d
		j = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = d
	j = D
a:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	if E == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	a5 = m.G1
	Fn8910(m, a5+30802, j, a5+1306)
	a = m.M
	S = 0
	goto v
E:
	if 1073741823 < x {
		goto b
	}
	ah = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
H:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if -1 < bj {
		goto c
	}
	if -1 < ak {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if bk&1073741824 == 0 {
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bl&64 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if K == 0 {
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if al < 1 {
		c = l
		j = y
		goto a
	}
	L = K + 16
	am = al
N:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if bm == i {
		goto g
	}
	an = am + -1
	if an == 0 {
		c = l
		j = y
		goto a
	}
	L = L + 4
	am = an
	goto N
c:
	bo = m.Env.PyErr_GivenExceptionMatches(m, n, i)
	a = m.M
	O = bo
	goto w
M:
	N = n
O:
	if N == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if ao != i {
		N = ao
		goto O
	}
	goto g
P:
	bn = m.G19
	O = base.B2i32(i == bn)
	goto w
K:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
Q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if t != 0 {
		goto R
	}
	R = 0
z:
	u = R
	v = Q
	aC = g
	goto L
R:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		R = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
	R = t
	goto z
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, V, aT, z, W, H, X, I, Y, J, aU, aV, K, Z, L int32
	var aa, A, aW, aX, aY, N, aZ, a0, ab, O, P, ac, a1, ad, ae, Q int32
	var q, r, a2, a3, a4, a5, af, ag, j, c, a6, R, a7, s, ah, ai int32
	var a8, a9, ba, aj, k, ak, al, am, an, ao, ap, S, bb, aq, bc, ar int32
	var bd, be, t, u, bf, as, bg, at, bh, bi, B, au, av, d, bj, aw int32
	var bk, ax, bl, bm, v, ay, bn, az, bo, aA, bp, bq, C, f, e, aB int32
	var aC, aD, aE, aF, w, aG, T, l, n, o, p, aH, U, aI, g, h int32
	var aJ, aK, i, D, aL, aM, x, E, br, bs, bt, F, aN, aO, G, aP int32
	var aQ, aR, y int32
	var bu int64
	_, _ = aY, bt
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bu = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21106
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, A+104387, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aR = m.G1
	Fn8910(m, aR+83433, 608, aR+1306)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, E+104387, b+32)
	a = m.M
	goto d
v:
	x = q + 2
	goto c
w:
	x = q + 3
	goto c
g:
	ag = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[199])))
	R = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[214])))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a6, R, a7)
	a = m.M
	if s == 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
	k = s
l:
	ak = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ak == -1 {
		aG = k
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if ak != 0 {
		goto y
	}
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		S = an
		goto z
	}
	ap = m.G11
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	S = ap
z:
	if c != 0 {
		g = c
		h = S
		goto b
	}
	i = S
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		y = i
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		y = i
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = i
	goto f
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto A
	}
	O = l2
	P = b + 72 + l2<<2
	ac = ab
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a1 == 0 {
		x = O
		goto c
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto B
	}
	Q = ad
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = Q
	r = b + 72 + Q<<2
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a2 == 0 {
		x = q
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a3 != 0 {
		goto D
	}
	x = q + 1
	goto c
s:
	N = 0
	aZ = m.G1
	a0 = Fn9038(m, l3, W, b+56, N, b+72, l2, z, aZ+83556, N)
	a = m.M
	if a0 < N {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	aU = m.G1
	aV = Fn9038(m, l3, W, b+56, J, b+72, l2, z, aU+83556, J)
	a = m.M
	if aV < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if a4 == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a5 == 0 {
		goto w
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto C
	}
	goto g
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		i = h
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto h
a:
	Fn8880(m, n)
	a = m.M
	Fn8880(m, l)
	a = m.M
	Fn8880(m, o)
	a = m.M
	Fn8880(m, p)
	a = m.M
	aH = m.G1
	Fn8910(m, aH+83433, 609, aH+1306)
	a = m.M
	U = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == U {
		i = U
		goto h
	}
	g = aI
	h = U
	goto b
m:
	T = 0
	l = T
	n = aG
	o = T
	p = T
	goto a
p:
	aG = 0
	goto m
x:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto I
	}
	a8 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ai, a9)
	a = m.M
	if ba == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aj = Fn8913(m, R)
	a = m.M
	if aj == 0 {
		goto p
	}
	k = aj
	goto l
y:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[215])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	t = bd
K:
	u = 0
	if t != 0 {
		goto L
	}
	au = 0
M:
	av = 0
	l = av
	n = au
	o = av
	p = u
	goto a
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	t = be
	goto K
N:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto O
	}
	l = B
	n = t
	o = 0
	p = u
	goto a
L:
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[216])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto P
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	B = bh
Q:
	if B != 0 {
		goto N
	}
	au = t
	goto M
P:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	B = bi
	goto Q
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	bj = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[215])))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ax == 0 {
		goto R
	}
	bl = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, j, aw)
	a = m.M
	v = bl
S:
	if v != 0 {
		goto T
	}
	ay = 0
	l = ay
	n = ay
	o = d
	p = u
	goto a
R:
	bm = m.Env.PyObject_GetAttr(m, j, aw)
	a = m.M
	v = bm
	goto S
T:
	bn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[216])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aA == 0 {
		goto U
	}
	bp = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	C = bp
V:
	if C != 0 {
		goto W
	}
	l = v
	n = 0
	o = d
	p = u
	goto a
U:
	bq = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	C = bq
	goto V
W:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		l = v
		n = C
		o = d
		p = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	e = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if e == 0 {
		aB = 0
		l = aB
		n = aB
		o = d
		p = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		g = c
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	h = e
	goto b
}
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a3, b, a4, L, N, ab, a5, a6, i, B, a7, a8, a9, C, ac int32
	var j, ad, D, ae, E, ba, bb, bc, af, ag, ah, bd, be, ai, aj, F int32
	var bf, ak, al, am, d, O, e, f, c, bg, bh, an, bi, P, ao, Q int32
	var ap, R, aq, S, ar, as, bj, bk, bl, at, au, av, aw, n, G, ax int32
	var ay, az, bm, T, bn, v, aA, aB, bo, bp, bq, aC, g, br, bs, U int32
	var V, aD, aE, aF, aG, aH, w, o, aI, p, aJ, aK, aL, aM, aN, H int32
	var aO, aP, aQ, aR, W, X, q, r, s, x, t, aS, aT, aU, aV, y int32
	var u, z, aW, bt, Y, I, Z, J, aX, k, l, aY, aZ, h, K, a0 int32
	var a1, a2, A int32
	var bu int64
	_, _ = a9, bc
	aa = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	a4 = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == aa {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 15536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104795
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, E+104387, b)
	a = m.M
a:
	a2 = m.G1
	Fn9234(m, a2+15517, 416, a2+2736)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		A = h
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		A = h
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		A = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = h
	goto c
z:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = m.G37
	if ah == bd {
		goto A
	}
	be = m.G32
	if ah != be {
		goto B
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		aj = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	aj = 0
C:
	am = 0
	d = j
	O = aj
D:
	e = 0
	f = am
	c = D
f:
	if O != 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G37
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != bh {
		goto F
	}
	if an <= f {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bi+f<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao < 1073741824 {
		R = P
		aq = ao
		goto m
	}
	S = P
n:
	n = S
	G = f + 1
G:
	if e == 0 {
		goto g
	}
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
	az = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[218])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[219])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bm, T, bn)
	a = m.M
	if v == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	g = v
o:
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = m.G22
	if br == bs {
		goto I
	}
	aH = -2147483647
	w = g
	o = 0
	aI = b + 60
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	p = Fn9244(m, w, aI, aH)
	a = m.M
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aN = 424
	if p != 0 {
		goto K
	}
	W = 0
	X = aN
q:
	q = W
	r = n
	s = c
	x = d
	t = X
r:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if q == 0 {
		y = r
		u = s
		z = t
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		y = r
		u = s
		z = t
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		y = r
		u = s
		z = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = r
	u = s
	z = t
e:
	aW = m.G1
	Fn9234(m, aW+15517, z, aW+2736)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = bt
	I = y
	Z = u
	J = 0
L:
	if 1073741823 < Y {
		k = I
		l = J
		goto i
	}
	aX = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	if aX != 0 {
		k = I
		l = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	k = I
	l = J
i:
	if k == 0 {
		h = l
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		h = l
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
M:
	if i == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	ad = 0
	D = m.Env.PySet_New(m, ad)
	a = m.M
	if D != 0 {
		goto z
	}
	ae = m.G1
	Fn9234(m, ae+15517, 422, ae+2736)
	a = m.M
	h = ad
	goto b
k:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	j = C
	goto j
l:
	a5 = m.G1
	a6 = Fn9374(m, l3, l1+l2<<2, b+56, b+52, l2, L, a5+15536)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto M
	}
	if l2 != 0 {
		j = i
		goto j
	}
	if i != 0 {
		j = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 15536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104795
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+104387, b+32)
	a = m.M
	goto a
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto l
B:
	F = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if F == 0 {
		y = 0
		u = D
		z = 423
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if ak != 0 {
		am = -1
		d = F
		O = ak
		goto D
	}
	al = 0
	q = al
	r = al
	s = D
	x = F
	t = 423
	goto r
P:
	W = 0
	X = 424
	goto q
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		k = e
		l = c
		goto i
	}
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	Y = aw
	I = e
	Z = c
	J = c
	goto L
E:
	ar = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		n = ar
		G = f
		goto G
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto d
	}
	bj = m.G27
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn9259(m, as, bk)
	a = m.M
	if bl != 0 {
		goto Q
	}
	q = 0
	r = e
	s = c
	x = d
	t = 423
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
	S = R
	goto n
F:
	if an <= f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		S = Q
		goto n
	}
	R = Q
	aq = ap
	goto m
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
u:
	goto P
H:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto R
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aB, bp)
	a = m.M
	if bq == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aC = Fn9237(m, T)
	a = m.M
	if aC == 0 {
		goto u
	}
	g = aC
	goto o
I:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
S:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aH = 2
	w = U
	o = V
	aI = b + 56
	goto J
K:
	H = Fn9396(m, c, p)
	a = m.M
	if H == 0 {
		W = p
		X = aN
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		e = n
		f = G
		c = H
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = n
		f = G
		c = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = n
	f = G
	c = H
	goto f
}
