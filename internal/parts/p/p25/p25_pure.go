//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p24"
	"unsafe"
)

func Fn486(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	Fn489(m, a+8)
	b = m.M
	if a == -1 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(a)+4))
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + -1
		if c != 1 {
		} else {
			m.Env.Free(m, a)
			b = m.M
		}
	}
	return
}
func Fn489(m *base.Module, l0 int32) {
	a := m.M
	var b5, b6, f, b7, O, P, Q, R, S, g, T, U, V, b8, b9, ca int32
	var cb, cc, cd, h, ce, W, X, cf, cg, ch, ci, Y, Z, x, aa, ab int32
	var ac, cj, i, ck, ad, ae, cl, cm, cn, co, af, ag, cp, cq, cr, y int32
	var ah, cs, j, ct, ai, aj, cu, k, cv, ak, al, am, an, ao, ap, aq int32
	var ar, cw, cx, cy, cz, as, at, cA, cB, cC, cD, au, av, cE, cF, aw int32
	var ax, cG, cH, ay, az, cI, cJ, aA, aB, aC, aD, cK, cL, aE, aF, aG int32
	var aH, cM, cN, aI, aJ, aK, aL, cO, cP, aM, aN, aO, aP, cQ, cR, cS int32
	var l, cT, aQ, aR, aS, aT, cU, cV, cW, n, cX, aU, aV, aW, aX, aY int32
	var aZ, z, a0, cY, o, cZ, a1, a2, a3, c0, c1, c2, c3, p, q, c4 int32
	var a4, a5, c5, c6, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, c7, c8 int32
	var bg, bh, bi, r, bj, bk, bl, c9, da, db, bm, bn, bo, bp, s, bq int32
	var br, bs, dc, bt, bu, dd, b, de, df, dg, A, B, bv, dh, d, C int32
	var bw, D, E, F, bx, G, by, bz, bA, bB, H, bC, bD, di, dj, bE int32
	var bF, dk, e, dl, dm, bG, bH, dn, do, I, bI, dp, t, dq, bJ, bK int32
	var J, bL, bM, bN, dr, u, bO, bP, bQ, ds, dt, bR, du, c, dv, bS int32
	var bT, bU, v, bV, bW, bX, dw, dx, dy, dz, dA, bY, bZ, b0, K, b1 int32
	var dB, dC, L, b2 int32
	var dD, N, dE, b3, b4, w int64
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b5 {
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
	case 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 29, 30, 31, 32, 34, 42, 46:
		goto a
	case 6:
		goto w
	case 18:
		goto x
	case 19:
		goto y
	case 20:
		goto z
	case 21:
		goto A
	case 22:
		goto B
	case 23:
		goto C
	case 24:
		goto D
	case 25:
		goto E
	case 26:
		goto F
	case 27:
		goto G
	case 28:
		goto H
	case 33:
		goto I
	case 35:
		goto J
	case 36:
		goto K
	case 37:
		goto L
	case 38:
		goto M
	case 39:
		goto N
	case 40:
		goto O
	case 41:
		goto P
	case 43:
		goto Q
	case 44:
		goto R
	case 45:
		goto S
	case 47:
		goto T
	default:
	}
	b6 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[0])))
	if 0 < b7 {
		goto U
	}
	Fn224(m, f)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == 0 {
		goto V
	}
	S = R
	g = Q
W:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + -1
	if U != 1 {
		goto X
	}
	Fn486(m, g)
	a = m.M
X:
	V = S + -1
	if V != 0 {
		S = V
		g = g + 4
		goto W
	}
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b8 == 0 {
		goto Y
	}
	m.Env.Free(m, Q)
	a = m.M
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn488(m, b9, ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cb != 0 {
		cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		m.Env.Free(m, cc)
		a = m.M
		return
	}
a:
	return
T:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bZ == 0 {
		goto Z
	}
	b0 = bZ
	K = bY
aa:
	Fn500(m, K)
	a = m.M
	b1 = b0 + -1
	if b1 != 0 {
		b0 = b1
		K = K + 36
		goto aa
	}
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if dB == 0 {
		goto ab
	}
	m.Env.Free(m, bY)
	a = m.M
ab:
	Fn492(m, l0+16)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if dC == -1 {
		goto ac
	}
	Fn501(m, l0+88)
	a = m.M
ac:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if L == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = b2 + -1
	if b2 != 1 {
		goto k
	}
	Fn486(m, l0+80)
	a = m.M
k:
	Fn494(m, l0+8)
	a = m.M
	return
S:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bT == 0 {
		goto ad
	}
	bU = bT
	v = bS
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW + -1
	if bW != 1 {
		goto af
	}
	Fn486(m, v)
	a = m.M
af:
	bX = bU + -1
	if bX != 0 {
		bU = bX
		v = v + 4
		goto ae
	}
ad:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dw == 0 {
		goto ag
	}
	m.Env.Free(m, bS)
	a = m.M
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn488(m, dx, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dz == 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.Env.Free(m, dA)
	a = m.M
	return
R:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN + -1
	if bN != 1 {
		goto ah
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn498(m, dr)
	a = m.M
ah:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == -1 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bO + -1
	if bO != 1 {
		goto l
	}
	m.Env.Free(m, u)
	a = m.M
l:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ + -1
	if bQ != 1 {
		goto ai
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn499(m, ds)
	a = m.M
ai:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dt != 2 {
		goto a
	}
	bR = m.G1
	du = m.G0
	c = du - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR + 474417
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bR + 595332
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dp = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[0])))
	if 0 < dq {
		goto aj
	}
	Fn224(m, t)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bL + -1
	if bL != 1 {
		goto a
	}
	Fn486(m, l0+8)
	a = m.M
	return
P:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + -1
	if bI != 1 {
		goto a
	}
	Fn486(m, l0+4)
	a = m.M
	return
O:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if B == 0 {
		goto m
	}
	bv = B << 3
	if bv+B == -17 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	m.Env.Free(m, dh-bv+-8)
	a = m.M
m:
	m.Env.Free(m, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 0 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bw == 0 {
		goto ak
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int64)(unsafe.Add(a, uint32(D)))
	E = D + 8
	F = D
	bx = bw
	N = (dD ^ -1) & -9187201950435737472
al:
	if N != 0 {
		bB = E
		H = F
		w = N
		goto am
	}
	G = E
	by = F
an:
	bz = G + 8
	bA = by + -96
	dE = *(*int64)(unsafe.Add(a, uint32(G)))
	b3 = -9187201950435737472
	b4 = dE & b3
	if b4 == b3 {
		G = bz
		by = bA
		goto an
	}
	bB = bz
	H = bA
	w = b4 ^ -9187201950435737472
am:
	bC = 0
	bD = H + (bC-int32(uint32(base.I32_wrap_i64(base.I64_ctz(w)))>>3))*12
	di = *(*int32)(unsafe.Add(a, uint32(bD+-12)))
	if di == bC {
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bD+-8)))
	m.Env.Free(m, dj)
	a = m.M
ao:
	bE = bx + -1
	if bE != 0 {
		E = bB
		F = H
		bx = bE
		N = (w + -1) & w
		goto al
	}
ak:
	bF = C * 12 & -8
	if bF+C == -25 {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.Free(m, dk-bF+-16)
	a = m.M
n:
	m.Env.Free(m, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto b
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[0])))
	if 0 < dm {
		goto ap
	}
	Fn224(m, e)
	a = m.M
b:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dn == 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, do)
	a = m.M
	return
N:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn496(m, bm)
	a = m.M
	m.Env.Free(m, bm)
	a = m.M
	Fn497(m, l0+20)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bo == 0 {
		goto aq
	}
	bp = bo
	s = bn
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br + -1
	if br != 1 {
		goto as
	}
	Fn486(m, s)
	a = m.M
as:
	bs = bp + -1
	if bs != 0 {
		bp = bs
		s = s + 4
		goto ar
	}
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dc == 0 {
		goto at
	}
	m.Env.Free(m, bn)
	a = m.M
at:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(bt) < 2 {
		goto a
	}
	switch bt + -2 {
	default:
	case 1:
		goto au
	}
	bu = m.G1
	dd = m.G0
	b = dd - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu + 474417
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu + 595332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2771(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bh == 0 {
		goto av
	}
	bi = bh
	r = bg
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk + -1
	if bk != 1 {
		goto ax
	}
	Fn486(m, r)
	a = m.M
ax:
	bl = bi + -1
	if bl != 0 {
		bi = bl
		r = r + 4
		goto aw
	}
av:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c9 == 0 {
		goto ay
	}
	m.Env.Free(m, bg)
	a = m.M
ay:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if da == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, db)
	a = m.M
	return
L:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd + -1
	if bd != 1 {
		goto az
	}
	Fn486(m, l0+16)
	a = m.M
az:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + -1
	if bf != 1 {
		goto aA
	}
	Fn486(m, l0+20)
	a = m.M
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c7 == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, c8)
	a = m.M
	return
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb + -1
	if bb != 1 {
		goto a
	}
	Fn486(m, l0+4)
	a = m.M
	return
J:
	Fn495(m, l0+4)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 + -1
	if a9 != 1 {
		goto a
	}
	Fn486(m, l0+12)
	a = m.M
	return
I:
	c3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0])))
	if 0 < c4 {
		goto aB
	}
	Fn224(m, q)
	a = m.M
o:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[0])))
	if 0 < c6 {
		goto p
	}
	Fn224(m, p)
	a = m.M
	return
H:
	cW = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[0])))
	if 0 < cX {
		goto aC
	}
	Fn224(m, n)
	a = m.M
e:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + -1
	if aX != 1 {
		goto aD
	}
	Fn486(m, l0+32)
	a = m.M
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aZ == 0 {
		goto aE
	}
	z = aY
	a0 = aZ
aF:
	cY = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[0])))
	if 0 < cZ {
		goto aG
	}
	Fn224(m, o)
	a = m.M
f:
	a3 = a0 + -1
	if a3 != 0 {
		z = z + 4
		a0 = a3
		goto aF
	}
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c0 == 0 {
		goto aH
	}
	m.Env.Free(m, aY)
	a = m.M
aH:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c1 == 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, c2)
	a = m.M
	return
G:
	cS = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[0])))
	if 0 < cT {
		goto aI
	}
	Fn224(m, l)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + -1
	if aT != 1 {
		goto aJ
	}
	Fn486(m, l0+20)
	a = m.M
aJ:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cU == 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cV)
	a = m.M
	return
F:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + -1
	if aN != 1 {
		goto aK
	}
	Fn486(m, l0+16)
	a = m.M
aK:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP + -1
	if aP != 1 {
		goto aL
	}
	Fn486(m, l0+20)
	a = m.M
aL:
	Fn494(m, l0+24)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cQ == 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cR)
	a = m.M
	return
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + -1
	if aJ != 1 {
		goto aM
	}
	Fn486(m, l0+16)
	a = m.M
aM:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL + -1
	if aL != 1 {
		goto aN
	}
	Fn486(m, l0+20)
	a = m.M
aN:
	Fn494(m, l0+24)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cO == 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cP)
	a = m.M
	return
D:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + -1
	if aF != 1 {
		goto aO
	}
	Fn486(m, l0+16)
	a = m.M
aO:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH + -1
	if aH != 1 {
		goto aP
	}
	Fn486(m, l0+20)
	a = m.M
aP:
	Fn494(m, l0+24)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cM == 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cN)
	a = m.M
	return
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + -1
	if aB != 1 {
		goto aQ
	}
	Fn486(m, l0+16)
	a = m.M
aQ:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD + -1
	if aD != 1 {
		goto aR
	}
	Fn486(m, l0+20)
	a = m.M
aR:
	Fn494(m, l0+24)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cK == 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cL)
	a = m.M
	return
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az + -1
	if az != 1 {
		goto aS
	}
	Fn486(m, l0+4)
	a = m.M
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn488(m, cI, cJ)
	a = m.M
	return
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + -1
	if ax != 1 {
		goto aT
	}
	Fn486(m, l0+16)
	a = m.M
aT:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cG == 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cH)
	a = m.M
	return
z:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av + -1
	if av != 1 {
		goto aU
	}
	Fn486(m, l0+16)
	a = m.M
aU:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cE == 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cF)
	a = m.M
	return
y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + -1
	if at != 1 {
		goto aV
	}
	Fn486(m, l0+16)
	a = m.M
aV:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn488(m, cA, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cC == 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cD)
	a = m.M
	return
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + -1
	if ar != 1 {
		goto aW
	}
	Fn486(m, l0+16)
	a = m.M
aW:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn488(m, cw, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cy == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cz)
	a = m.M
	return
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + -1
	if ap != 1 {
		goto a
	}
	Fn486(m, l0+4)
	a = m.M
	return
v:
	cu = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[0])))
	if 0 < cv {
		goto aX
	}
	Fn224(m, k)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + -1
	if an != 1 {
		goto a
	}
	Fn486(m, l0+8)
	a = m.M
	goto a
u:
	cs = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[0])))
	if 0 < ct {
		goto aY
	}
	Fn224(m, j)
	a = m.M
	return
t:
	Fn491(m, l0+64)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if cp == 0 {
		goto aZ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.Env.Free(m, cq)
	a = m.M
aZ:
	Fn492(m, l0+16)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cr == -1 {
		goto a0
	}
	Fn493(m, l0+88)
	a = m.M
a0:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if y == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + -1
	if ah != 1 {
		goto q
	}
	Fn486(m, l0+80)
	a = m.M
q:
	Fn494(m, l0+8)
	a = m.M
	return
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + -1
	if ac != 1 {
		goto a1
	}
	Fn486(m, l0+28)
	a = m.M
a1:
	cj = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[0])))
	if 0 < ck {
		goto a2
	}
	Fn224(m, i)
	a = m.M
i:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cl == 0 {
		goto a3
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cm)
	a = m.M
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cn == 0 {
		goto a4
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, co)
	a = m.M
a4:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + -1
	if ag != 1 {
		goto a
	}
	Fn486(m, l0+36)
	a = m.M
	return
r:
	cd = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[0])))
	if 0 < ce {
		goto a5
	}
	Fn224(m, h)
	a = m.M
j:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cf == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, cg)
	a = m.M
a6:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto a7
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, ci)
	a = m.M
a7:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + -1
	if Z != 1 {
		goto a8
	}
	Fn486(m, l0+32)
	a = m.M
a8:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + -1
	if aa != 1 {
		goto a
	}
	Fn486(m, l0+36)
	a = m.M
	return
U:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
a5:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
aY:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	return
aX:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto h
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto g
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	return
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto o
au:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if df == 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.Env.Free(m, dg)
	a = m.M
	return
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
aj:
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
}
func Fn491(m *base.Module, l0 int32) {
	a := m.M
	var g, r, b, h, s, e, t, i, j, c, u, v, k, l, f, n int32
	var d, w, x, o, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b = r + 12
		h = g
		for {
			s = m.G1
			e = *(*int32)(unsafe.Add(a, uint32(b+8)))
			t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
			if 0 < t {
				i = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = j
					if j != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, e)
						a = m.M
					}
				}
			} else {
				Fn224(m, e)
				a = m.M
			}
			c = *(*int32)(unsafe.Add(a, uint32(b+-12)))
			if c == 0 {
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
				if 0 < v {
					k = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < k {
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = l
						if l != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			}
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if f == 0 {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(f)))
				*(*int32)(unsafe.Add(a, uint32(f))) = n + -1
				if n != 1 {
				} else {
					Fn486(m, b)
					a = m.M
				}
			}
			d = *(*int32)(unsafe.Add(a, uint32(b+4)))
			if d == 0 {
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
				if 0 < x {
					o = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < o {
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = p
						if p != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				} else {
					Fn224(m, d)
					a = m.M
				}
			}
			q = h + -1
			if q != 0 {
				b = b + 36
				h = q
				continue
			}
			break
			break
		}
	}
	return
}
func Fn493(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			Fn505(m, b)
			a = m.M
			f = e + -1
			if f != 0 {
				e = f
				b = b + 36
				continue
			}
			break
			break
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn500(m *base.Module, l0 int32) {
	a := m.M
	var n, d, o, f, g, b, p, q, h, i, e, j, c, r, s, k int32
	var l int32
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if 0 < o {
		goto e
	}
	Fn224(m, d)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	if 0 < q {
		goto f
	}
	Fn224(m, b)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j + -1
	if j != 1 {
		goto d
	}
	Fn486(m, l0+12)
	a = m.M
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		goto g
	}
	Fn224(m, c)
	a = m.M
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
b:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn501(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, t, d, u, i, j, k, l, n, v, e, w, o int32
	var p, c, x, y, q, r, s, z int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
	} else {
		h = g
		b = f
		for {
			t = m.G1
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
			if 0 < u {
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = j
					if j != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
					}
				}
			} else {
				Fn224(m, d)
				a = m.M
			}
			k = b + 12
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = n + -1
			if n != 1 {
			} else {
				Fn486(m, k)
				a = m.M
			}
			v = m.G1
			e = *(*int32)(unsafe.Add(a, uint32(b+16)))
			w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
			if 0 < w {
				o = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = p
					if p != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, e)
						a = m.M
					}
				}
			} else {
				Fn224(m, e)
				a = m.M
			}
			c = *(*int32)(unsafe.Add(a, uint32(b+28)))
			if c == 0 {
			} else {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
				if 0 < y {
					q = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < q {
					} else {
						r = q + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = r
						if r != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			}
			s = h + -1
			if s != 0 {
				h = s
				b = b + 36
				continue
			}
			break
			break
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
	} else {
		m.Env.Free(m, f)
		a = m.M
	}
	return
}
func Fn505(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, e, f, g, h, p, d, q, i, j, b, r, s, k int32
	var l int32
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if 0 < o {
		goto d
	}
	Fn224(m, c)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
	if h != 1 {
		goto e
	}
	Fn486(m, l0+12)
	a = m.M
e:
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	if 0 < q {
		goto f
	}
	Fn224(m, d)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		goto g
	}
	Fn224(m, b)
	a = m.M
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
a:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, c5, b, c6, ar, v, g, j, aK, h, as, c7, c8, w, c9, aL int32
	var A, aM, da, aN, db, aO, aP, aQ, G, aR, aS, aT, aU, aV, dc, dd int32
	var de, H, df, dg, aW, aX, aY, aZ, a0, dh, di, N, a1, dj, a2, dk int32
	var dl, a3, at, dm, a4, au, O, B, av, aw, dn, do, a5, a6, i, c int32
	var I, P, a7, dp, a8, dq, dr, ds, dt, du, a9, dv, ba, Q, dw, dx int32
	var bb, x, ax, ay, az, aA, aB, aC, bc, bd, R, S, T, U, V, W int32
	var dy, dz, C, be, X, e, D, bf, bg, bh, n, o, dA, dB, dC, dD int32
	var dE, f, dF, dG, dH, aD, bi, dI, dJ, bj, dK, bk, dL, bl, bm, bn int32
	var dM, Y, bo, bp, y, z, bq, dN, dO, br, bs, bt, bu, bv, dP, dQ int32
	var dR, dS, dT, dU, bw, bx, by, bz, bA, bB, bC, bD, bE, dV, dW, Z int32
	var aa, bF, bG, bH, bI, ab, bJ, bK, ac, ad, bL, bM, bN, bO, ae, bP int32
	var bQ, dX, dY, bR, p, dZ, d0, k, q, r, s, t, d1, d2, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, E, J, F, K, b2, d3, d4, l int32
	var d5, d6, b3, b4, b5, b6, b7, b8, aE, b9, d7, ca, cb, aF, af, ag int32
	var cc, d8, d9, aG, cd, ce, ah, cf, cg, ea, eb, d, u, ec, ai, ch int32
	var ci, aj, cj, ck, ak, cl, cm, ed, ee, ef, eg, eh, cn, ei, co, al int32
	var ej, ek, cp, cq, aH, el, em, en, eo, ep, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, eq, er, am, es, et, cB, cC, eu, ev, cD, cE, cF int32
	var cG, aI, cH, cI, ew, cJ, cK, cL, cM, cN, cO, cP, cQ, ex, an, cR int32
	var cS, ao, cT, cU, ap, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, aJ, aq, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, c3, fd, fe, ff, fg int64
	var fh, c4, fi, fj, fk, fl, fm int64
	L = 0
	c5 = m.G0
	b = c5 - 512
	m.G0 = b
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn587(m, b+16, c6, ar)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == L {
		goto U
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if j == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= aK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn588(m, b+28, v)
	a = m.M
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 7
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = as + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = as + 55058
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 340
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b + 324
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 511
	if c7 != 2 {
		goto Y
	}
	c8 = m.G1
	H = c8 + 604408
Z:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if df == 0 {
		goto A
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if dg&1 != 0 {
		goto A
	}
	N = l1 + 72
B:
	base.MemoryCopy(m, b+176, b+28, int32(144))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if a1 == dj {
		aE = 0
		b9 = L
		goto C
	}
	a2 = b + 501
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	a4 = 0
	au = a1
	O = a4
	B = a4
	av = L
	aw = L
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au + 1
	dn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if 16 < uint32(do) {
		goto ab
	}
	a5 = b + 180
ac:
	a6 = a5 + au<<3
	i = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i
	if uint32(at) <= uint32(B) {
		goto D
	}
	I = a3 + B*36
	P = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if P != c {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741824 <= a7 {
		a8 = P
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
	dp = *(*int32)(unsafe.Add(a, uint32(I)+20))
	a8 = dp
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(I)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(I)+24))
	e = a8
	D = I
	bf = B
	bg = dq
	bh = dr
	n = av
	o = aw
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+33)))
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn571(m, b+384, dl, dk, b+320, i, D, l3, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if dC == 0 {
		goto af
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	l = e
d:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[0])))
	if 0 < d6 {
		goto ag
	}
	Fn224(m, l)
	a = m.M
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto F
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	Fn589(m, b+176)
	a = m.M
ah:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cJ {
		goto G
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cK
	if cK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if g == 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto H
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		goto b
	}
ai:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b:
	m.G0 = b + 512
	return
e:
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto J
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ex == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if an == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ao == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ap == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto e
C:
	Fn589(m, b+176)
	a = m.M
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if d7 == 0 {
		goto aj
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(aE) < uint32(ca) {
		goto ak
	}
aj:
	cb = b + 461
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 1
	af = aF
	ag = b9
j:
	Fn590(m, b+8, b+392)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cc == 0 {
		goto al
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = cc
	u = d8
am:
	if d != 0 {
		goto an
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ec == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if ai == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aj == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ak == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if ed == -1 {
		goto K
	}
	Fn579(m, b+176, l1+80, b+24, b+172, l1, l3, H)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ee == 0 {
		goto K
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
L:
	l = c
	goto d
X:
	d4 = m.G1
	Fn167(m, d4+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a0 = m.G1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[2]))))
	if dh == 3 {
		N = a0 + 604512
		goto B
	}
	di = m.G1
	Fn402(m)
	a = m.M
	N = di + 604512
	goto B
ao:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto M
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if g == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Fn589(m, b+28)
	a = m.M
	goto a
Y:
	dc = m.G1
	Fn450(m, b+176, dc+604404, b+384)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dd != 0 {
		goto ao
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+180))
	H = de
	goto Z
ap:
	G = m.G1
	eD = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(w)+31)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(w))) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -4294967257
	aR = b + 28
	Fn545(m, b+184, aR)
	a = m.M
	Fn418(m, aR)
	a = m.M
	eI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if g == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV == 0 {
		goto ai
	}
	goto b
U:
	c9 = m.G1
	Fn531(m, b+176, l3, c9+63312, 14, ar)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if ey != 1 {
		goto aq
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
V:
	w = m.Env.Malloc(m, int32(39))
	a = m.M
	if w != 0 {
		goto ap
	}
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	da = Fn314(m, aL, l2, b+176)
	a = m.M
	aN = da & 255
	if aN != 39 {
		aO = aN
		goto as
	}
	db = Fn315(m, aL, l2)
	a = m.M
	aO = db & 255
as:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto N
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	Fn316(m, l0, aO, l2, l3)
	a = m.M
	goto b
ab:
	a5 = dn
	goto ac
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if b2 != d3 {
		au = b2
		O = E
		B = J
		av = F
		aw = K
		goto aa
	}
	aE = E
	b9 = F
	goto C
O:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = bY
	J = bZ
	F = b0
	K = b1
	goto g
c:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[0])))
	if 0 < d2 {
		goto at
	}
	Fn224(m, k)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		E = q
		J = r
		F = s
		K = t
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		E = q
		J = r
		F = s
		K = t
		goto g
	}
	bY = q
	bZ = r
	b0 = s
	b1 = t
	goto O
au:
	dX = m.G1
	dY = m.G0
	bR = 32
	p = dY - bR
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	dZ = m.G2
	c3 = base.I64_extend_i32_u(dZ+bR) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = c3 | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = c3 | base.I64_extend_i32_u(p+12)
	d0 = m.G1
	Fn217(m, d0+1375, p+16, dX+494352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	y = bf + 1
	z = O + dA
	bq = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if bq == 0 {
		goto aw
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+396))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+392))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= br {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = br + 1
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = e
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = dO
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dN
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	dP = *(*int32)(unsafe.Add(a, uint32(D)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+32)))
	dR = *(*int32)(unsafe.Add(a, uint32(bq)))
	Fn449(m, b+384, dR+8, b+336, l3)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if dS != 1 {
		goto ay
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e3
az:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bt
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bu
	if Z == 0 {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if aa == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = bs
	if ab == 0 {
		l = e
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bJ {
		l = e
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bK
	if bK != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	l = e
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c
	if dm&255 == 2 {
		goto aB
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if dD != 1 {
		k = c
		q = O
		r = B
		s = x
		t = C
		goto c
	}
	dE = m.G0
	f = dE - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 324
	dF = m.G2
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(dF+45)<<32 | base.I64_extend_i32_u(f+12)
	dG = m.G1
	Fn214(m, f+52, dG+29878, f+16)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dH)))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bi {
		bj = aD
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bi + 1
	dI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bj = dJ
aC:
	dK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn772(m, f+32, dK)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bj
	eU = *(*int64)(unsafe.Add(a, uint32(f)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = eU
	dL = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dL
	bl = f + 16
	Fn545(m, l0+8, bl)
	a = m.M
	Fn418(m, bl)
	a = m.M
	m.G0 = f + 64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto L
D:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+87)))
	if dt&16 != 0 {
		goto aD
	}
	du = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a9 {
		goto aE
	}
	dv = m.G6
	*(*int32)(unsafe.Add(a, uint32(dv))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aF:
	Q = m.Env.Malloc(m, int32(8))
	a = m.M
	if Q == 0 {
		goto av
	}
	dw = m.G6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	dx = m.G1
	R = 0
	S = 1
	T = Q
	U = dx + 526372
	V = av & -256
	aq = 0
	W = aw
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(dz)
	goto h
aG:
	C = *(*int32)(unsafe.Add(a, uint32(b)+384))
	be = Fn570(m, l1+8, x, C)
	a = m.M
	if be == 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(at) <= uint32(X) {
		goto au
	}
	e = c
	D = a3 + X*36
	bf = X
	bg = C
	bh = x
	n = x
	o = C
	goto ae
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	x = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+384)
	a = m.M
	if x != 0 {
		goto aG
	}
	Fn239(m, b+472)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+500)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+496))
	az = *(*int32)(unsafe.Add(a, uint32(b)+492))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+488))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+476))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+472))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		R = ax
		S = aA
		T = az
		U = ay
		V = aC
		aq = aJ
		W = aB
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		R = ax
		S = aA
		T = az
		U = ay
		V = aC
		aq = aJ
		W = aB
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = ax
	S = aA
	T = az
	U = ay
	V = aC
	aq = aJ
	W = aB
	goto t
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bm {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bn
	dM = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dM + 53
	Fn574(m, b+384, l1, b+324, b+336, l3, H, N, b+172)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if eV == 1 {
		eW = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eY
		eZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eZ
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn575(m, b+340)
		a = m.M
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = bn
	if Y == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	k = c
	q = O
	r = B
	s = x
	t = C
	goto c
aJ:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bu
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bt
	if ad == 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = bs
	if ae == 0 {
		k = e
		q = z
		r = y
		s = n
		t = o
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		k = e
		q = z
		r = y
		s = n
		t = o
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		k = e
		q = z
		r = y
		s = n
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = e
	q = z
	r = y
	s = n
	t = o
	goto c
ay:
	if dP != 0 {
		goto aK
	}
	bC = 20
aL:
	if bv&255 == 2 {
		goto aM
	}
	bD = bv
aN:
	if bD&1 != 0 {
		goto aO
	}
	bE = 20
aP:
	dV = *(*int32)(unsafe.Add(a, uint32(D+bE)))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn576(m, b+384, h, dV, dW)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if e4 != 1 {
		goto aJ
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e8
	goto az
aw:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[0])))
	if 0 < dU {
		goto aQ
	}
	Fn224(m, e)
	a = m.M
x:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		E = z
		J = y
		F = n
		K = o
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB == 0 {
		bY = z
		bZ = y
		b0 = n
		b1 = o
		goto O
	}
	E = z
	J = y
	F = n
	K = o
	goto g
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto x
aK:
	bC = 0
	goto aL
aM:
	bD = dQ
	goto aN
aO:
	bE = bC
	goto aP
at:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto q
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
aR:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto a
ak:
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	Fn578(m, l0+8, ca, aE, j, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto ah
al:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if d9 != 1 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+388))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cd
	if aG == cd {
		goto R
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ah == 0 {
		goto y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		goto y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cg
	if cg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aG
	goto j
R:
	Fn590(m, b, b+408)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(b)))
	d = eb
	u = ea
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+87)))
	if eg&16 != 0 {
		goto aS
	}
	eh = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < cn {
		goto aT
	}
	ei = m.G6
	*(*int32)(unsafe.Add(a, uint32(ei))) = cn + 1
aT:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aU:
	al = m.Env.Malloc(m, int32(8))
	a = m.M
	if al == 0 {
		goto aR
	}
	ej = m.G6
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	ek = m.G1
	cp = 0
	cu = cp
	cv = cp
	cw = al
	cx = ek + 526372
	cy = af
	cz = 1
	cA = ag
	c4 = 0
aV:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(eq)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(er)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy<<8 | cu
	goto f
aW:
	am = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn574(m, b+176, l1, b+340, b+336, l3, H, N, b+172)
	a = m.M
	fi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if fi != 1 {
		goto aX
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[0])))
	if 0 < et {
		goto aY
	}
	Fn224(m, d)
	a = m.M
	goto f
aS:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	aH = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+324)
	a = m.M
	if aH != 0 {
		goto aW
	}
	Fn239(m, b+432)
	a = m.M
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+460)))
	em = *(*int32)(unsafe.Add(a, uint32(b)+456))
	en = *(*int32)(unsafe.Add(a, uint32(b)+452))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+448))
	fh = *(*int64)(unsafe.Add(a, uint32(b)+440))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+436))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto S
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	cu = cr & 255
	cv = el
	cw = en
	cx = em
	cy = int32(uint32(cr) >> 8)
	cz = eo
	cA = ep
	c4 = fh
	goto aV
aX:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[0])))
	if 0 < ev {
		goto a0
	}
	Fn224(m, d)
	a = m.M
z:
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	aI = int32(uint32(aH) >> 8)
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		af = aI
		ag = am
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		af = aI
		ag = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	af = aI
	ag = am
	goto j
aY:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
a0:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto z
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, f, c, d, e, g, q, h, i, r, j int32
	var k, s int64
	l = m.G0
	b = l - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = m.G2
	k = base.I64_extend_i32_u(n+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	o = m.G1
	Fn214(m, b+52, o+688, b+16)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c != 0 {
		goto c
	}
	e = 1
a:
	if l4 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < 1073741824 {
		goto d
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Fn772(m, b+52, q)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741824 <= h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	s = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	j = b + 16
	Fn545(m, l0, j)
	a = m.M
	Fn418(m, j)
	a = m.M
	if p == i {
		goto f
	}
	m.Env.Free(m, f)
	a = m.M
f:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g + 1
	goto b
g:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = m.Env.Malloc(m, c)
	a = m.M
	if d == 0 {
		goto g
	}
	if c == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, f, c)
	e = d
	goto a
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, bA, b, bB, bC, ap, aq, ar, as, bD, bE, bF, p, bG, bH, bI int32
	var at, bJ, au, w, bK, av, aw, bL, x, bM, bN, bO, ax, bP, bQ, N int32
	var ay, bR, bS, bT, bU, az, bV, bW, bX, bY, y, bZ, aA, b0, aB, z int32
	var b1, A, b2, b3, b4, aC, b5, b6, b7, aD, b8, b9, c, ca, O, cb int32
	var P, aE, cc, aF, cd, ce, d, cf, Q, cg, R, aG, ch, aH, ci, cj int32
	var e, ck, S, cl, T, aI, aJ, cm, B, cn, co, cp, cq, cr, C, aK int32
	var cs, aL, f, ct, U, cu, cv, cw, aM, cx, cy, q, V, cz, cA, cB int32
	var aN, cC, cD, h, W, aO, cE, cF, cG, cH, aP, cI, cJ, cK, aQ, cL int32
	var cM, cN, aR, D, cO, cP, cQ, cR, cS, cT, cU, aS, aT, n, X, Y int32
	var aU, aV, o, aW, cV, aX, cW, aY, aZ, a0, cX, j, a1, cY, cZ, c0 int32
	var E, F, c1, k, Z, a2, a3, c2, a4, a5, aa, ab, c3, c4, c5, c6 int32
	var c7, ac, c8, a6, c9, r, ad, da, G, a7, db, l, ae, a8, a9, dc int32
	var ba, bb, af, ag, dd, de, df, dg, dh, di, H, I, ah, ai, bc, bd int32
	var dj, dk, dl, dm, dn, do, dp, dq, J, s, t, be, bf, dr, ds, dt int32
	var du, bg, bh, dv, bi, bj, K, dw, dx, dy, dz, dA, bk, bl, bm, bn int32
	var dB, dC, dD, dE, u, i, bo, bp, bq, aj, ak, al, am, br, bs, bt int32
	var dF, dG, L, dH, dI, dJ, bu, bv, dK, dL, dM, dN, dO, an, dP, g int32
	var bw, bx, dQ, v int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, by int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var bz float64
	ao = l1
	bA = m.G0
	b = bA - 416
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ao)
	switch ao & 255 {
	default:
	case 1, 2:
		goto s
	case 3:
		goto t
	case 4, 5:
		goto u
	case 6, 7:
		goto v
	case 8, 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12, 14, 15, 16, 17, 18, 19, 20, 30:
		goto z
	case 13:
		goto A
	case 21:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 24:
		goto E
	case 25, 26, 31, 35, 36, 37, 38:
		goto F
	case 27, 28:
		goto G
	case 29:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 39:
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cK + 473916
a:
	m.G0 = b + 416
	return
M:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bz
	goto a
N:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
O:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
P:
	v = b + 256
	Fn239(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fE = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	goto a
Q:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn193(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn194(m, 1, 31)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	an = m.G1
	dP = m.G0
	g = dP - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 415
	bw = m.G2
	by = 32
	bx = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(bw+28)<<(uint(by)%64) | base.I64_extend_i32_u(g+bx)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(bw+bx)<<(uint(by)%64) | base.I64_extend_i32_u(g)
	dQ = m.G1
	Fn217(m, dQ+3518, g+16, an+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	if bt == 0 {
		goto W
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn391(m, b+328, dF, bt)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dG == 0 {
		goto X
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = m.Env.PyObject_Str(m, dE)
	a = m.M
	if u == 0 {
		goto P
	}
	Fn423(m, b+328, u)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bp == -1 {
		goto Y
	}
	ak = i
	al = bp
	am = bo
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
d:
	Fn390(m, b+328, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dD
	fs = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fs
	goto a
J:
	Fn388(m, b+48, l2)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dB != 0 {
		goto O
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dC
	fr = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
Z:
	Fn341(m, b+144, h)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dv != 1 {
		goto aa
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ab:
	Fn189(m, b+216)
	a = m.M
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	Fn801(m, l0, b+132, l3)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ds != 0 {
		goto ad
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dt
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ff
	Fn804(m, b+144, b+328)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = du
	fg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
ad:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
f:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ae:
	Fn189(m, b+184)
	a = m.M
	goto f
af:
	s = m.Env.PyObject_Str(m, aJ)
	a = m.M
	if s != 0 {
		goto ag
	}
	t = b + 376
	Fn239(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e6 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = b + 296
	e2 = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	goto a
ah:
	Fn189(m, b+296)
	a = m.M
	goto g
E:
	dm = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn381(m, b+88, dm)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dn != 0 {
		goto N
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+205)))
	Fn793(m, l0, dq, b+88|4)
	a = m.M
	Fn805(m, dp, do)
	a = m.M
	goto a
ai:
	Fn795(m, l0, ch, l2)
	a = m.M
	goto a
aj:
	Fn794(m, l0, cc, l2)
	a = m.M
	goto a
ak:
	Fn792(m, l0, b7, l2)
	a = m.M
	goto a
al:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aS == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	n = 0
	X = z
	Y = A + 16
	aU = aS
am:
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	o = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	cV = Fn314(m, aT, b+132, b+144)
	a = m.M
	aX = cV & 255
	if aX != 39 {
		aY = aX
		goto ao
	}
	cW = Fn315(m, aT, b+132)
	a = m.M
	aY = cW & 255
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	Fn770(m, b+328, aY, b+132, l3)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cX != 0 {
		goto ap
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+340))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cZ != 0 {
		goto aq
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c0 != n {
		ac = X
		goto j
	}
	E = b + 4
	F = 1
	c1 = m.G0
	k = c1 - 16
	m.G0 = k
	Z = F + n
	if uint32(F) <= uint32(Z) {
		goto ar
	}
	a2 = 0
	Fn257(m, a2, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+206)))
	Fn803(m, l0, N, cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cT
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eV
	Fn804(m, b+144, b+328)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cU
	eW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
as:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+206)))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn354(m, l0, cP, x+16, cQ)
	a = m.M
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	aR = m.Env.PyUnicode_AsUTF8AndSize(m, p, b+144)
	a = m.M
	if aR != 0 {
		goto au
	}
	Fn239(m, b+336)
	a = m.M
	D = l0 + 8
	eR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(D))) = eU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn349(m, b+328, aQ)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+336))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cL != 0 {
		goto M
	}
	if uint64(base.I64_reinterpret_f64(bz)<<1) < 18437736874454810624 {
		goto av
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+207)))
	if cM&255 == 0 {
		goto aw
	}
av:
	Fn790(m, l0, aQ)
	a = m.M
	goto a
K:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cE = m.G24
	if aO == cE {
		goto d
	}
	cF = m.G24
	cG = m.Env.PyType_IsSubtype(m, aO, cF)
	a = m.M
	if cG != 0 {
		goto d
	}
	cH = m.G24
	aP = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aP {
		goto ax
	}
	cI = m.G24
	*(*int32)(unsafe.Add(a, uint32(cI))) = aP + 1
ax:
	cJ = m.G24
	Fn274(m, b+328, W, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	goto a
I:
	V = m.G1
	eH = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = eH
	cz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b + 415
	if cz != 2 {
		goto ay
	}
	aN = V + 503372
az:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = m.Env.PyObject_GetAttr(m, cC, cD)
	a = m.M
	if h != 0 {
		goto Z
	}
	Fn286(m, b+328)
	a = m.M
	eI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if eI != 1 {
		goto ab
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eM
	goto e
H:
	U = m.G1
	eB = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = eB
	cu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b + 415
	if cu != 2 {
		goto aA
	}
	aM = U + 503356
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	cy = *(*int32)(unsafe.Add(a, uint32(aM)))
	q = m.Env.PyObject_GetAttr(m, cx, cy)
	a = m.M
	if q != 0 {
		goto ac
	}
	Fn286(m, b+328)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if eC != 1 {
		goto ae
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eG
	goto f
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	cm = m.Env.PyObject_Hash(m, aJ)
	a = m.M
	if cm != -1 {
		goto af
	}
	B = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if B == 0 {
		goto ah
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[12])))
	if cp == 2 {
		goto aC
	}
	Fn187(m, b+415)
	a = m.M
aC:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[13])))
	if co == cr {
		goto S
	}
	C = b + 296
	aK = 0
	cs = m.G0
	aL = 48
	f = cs - aL
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aK)
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ct)
	Fn3039(m, f+36, f+47)
	a = m.M
	ex = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = eA
	m.G0 = f + aL
	goto g
D:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	ci = Fn336(m, aH)
	a = m.M
	if ci != 0 {
		goto ai
	}
	cj = m.G0
	e = cj - 80
	m.G0 = e
	Fn447(m, e+8)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ck != 1 {
		goto aD
	}
	ep = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = er
	es = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = es
	S = m.G1
	Fn223(m, S+205864, 33, e+48, S+525444, S+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = Fn335(m, aF)
	a = m.M
	if cd != 0 {
		goto aj
	}
	ce = m.G0
	d = ce - 80
	m.G0 = d
	Fn447(m, d+8)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cf != 1 {
		goto aE
	}
	eh = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ek
	Q = m.G1
	Fn223(m, Q+205864, 33, d+48, Q+525444, Q+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	b8 = Fn334(m, aD)
	a = m.M
	if b8 != 0 {
		goto ak
	}
	b9 = m.G0
	c = b9 - 80
	m.G0 = c
	Fn447(m, c+8)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca != 1 {
		goto aF
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ec
	O = m.G1
	Fn223(m, O+205864, 33, c+48, O+525444, O+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	z = m.Env.Malloc(m, int32(31))
	a = m.M
	if z == 0 {
		goto T
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 31
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if b3&4 != 0 {
		goto al
	}
	b4 = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aC {
		goto aG
	}
	b5 = m.G16
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC + 1
aG:
	b6 = m.G16
	Fn274(m, b+328, A, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d8
	m.Env.Free(m, z)
	a = m.M
	goto a
z:
	bX = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(bX+69)<<32 | base.I64_extend_i32_u(b+3)
	bY = m.G1
	Fn214(m, b+328, bY+3892, b+144)
	a = m.M
	y = m.Env.Malloc(m, int32(12))
	a = m.M
	if y == 0 {
		goto U
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bZ
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(y))) = d4
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aA)
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b0 + 492944
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	goto a
y:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bR = m.G21
	if ay == bR {
		goto k
	}
	bS = m.G21
	bT = m.Env.PyType_IsSubtype(m, ay, bS)
	a = m.M
	if bT != 0 {
		goto k
	}
	bU = m.G21
	az = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < az {
		goto aH
	}
	bV = m.G21
	*(*int32)(unsafe.Add(a, uint32(bV))) = az + 1
aH:
	bW = m.G21
	Fn274(m, b+328, N, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d3
	goto a
x:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if bN&8 != 0 {
		goto as
	}
	bO = m.G25
	ax = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ax {
		goto aI
	}
	bP = m.G25
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax + 1
aI:
	bQ = m.G25
	Fn274(m, b+328, x, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	goto a
w:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&16 != 0 {
		goto at
	}
	bI = m.G6
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < at {
		goto aJ
	}
	bJ = m.G6
	*(*int32)(unsafe.Add(a, uint32(bJ))) = at + 1
aJ:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
aK:
	w = m.Env.Malloc(m, int32(8))
	a = m.M
	if w == 0 {
		goto R
	}
	bK = m.G6
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bL + 526372
	goto a
v:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = m.Env.PyObject_Str(m, aq)
	a = m.M
	if ar != 0 {
		goto aL
	}
	Fn239(m, b+336)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	as = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	bD = m.G1
	bE = Fn422(m, aq, b+144, b+132, bD+517956)
	a = m.M
	if bE != 0 {
		goto V
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bF
	dV = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
t:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn791(m, l0, bC)
	a = m.M
	goto a
s:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn790(m, l0, bB)
	a = m.M
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	as = ap
	goto aM
l:
	Fn274(m, b+328, aD, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ed = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eg
	goto a
aN:
	P = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
	goto l
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 80
	goto aN
m:
	Fn274(m, b+328, aF, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	el = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	goto a
aO:
	R = *(*int32)(unsafe.Add(a, uint32(cg)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
	goto m
aE:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 80
	goto aO
n:
	Fn274(m, b+328, aH, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	et = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	goto a
aP:
	T = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
	goto n
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 80
	goto aP
aA:
	cv = m.G1
	cw = Fn272(m, cv+503352, b+328)
	a = m.M
	aM = cw
	goto aB
ay:
	cA = m.G1
	cB = Fn272(m, cA+503368, b+328)
	a = m.M
	aN = cB
	goto az
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cN + 473916
	goto a
au:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ap:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dk == 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, dl)
	a = m.M
	goto a
h:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dj
	eX = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
o:
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(j) <= uint32(da-r) {
		goto aQ
	}
	G = b + 4
	a7 = 1
	db = m.G0
	l = db - 16
	m.G0 = l
	ae = j + r
	if uint32(j) <= uint32(ae) {
		goto aR
	}
	a8 = 0
	Fn257(m, a8, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c9)
	r = n
	ad = X
	goto o
j:
	c8 = 44
	*(*uint8)(unsafe.Add(a, uint32(ac+n))) = uint8(c8)
	a6 = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	r = a6
	ad = ac
	goto o
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = c7
	goto j
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a4 = 8
	a5 = a3 << 1
	if uint32(Z) < uint32(a5) {
		goto aT
	}
	aa = Z
aU:
	if uint32(aa) < uint32(a4) {
		goto aV
	}
	ab = aa
aW:
	Fn259(m, k+4, a3, c2, ab, F, F)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c3 != 1 {
		goto aX
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, c4, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	aa = a5
	goto aU
aV:
	ab = a4
	goto aW
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c6
	m.G0 = k + 16
	goto aS
b:
	bc = ah + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	if 4294967293 < uint32(cY+-1) {
		goto aY
	}
	m.Env.Free(m, a1)
	a = m.M
aY:
	bd = aU + -1
	if bd != 0 {
		n = bc
		X = ai
		Y = Y + 4
		aU = bd
		goto am
	}
	goto h
p:
	if j == 0 {
		ah = H
		ai = I
		goto b
	}
	base.MemoryCopy(m, I+H, a1, j)
	ah = H
	ai = I
	goto b
aQ:
	if j == 0 {
		ah = r
		ai = ad
		goto b
	}
	H = r
	I = ad
	goto p
aZ:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = di
	I = dh
	goto p
aR:
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ba = 8
	bb = a9 << 1
	if uint32(ae) < uint32(bb) {
		goto a0
	}
	af = ae
a1:
	if uint32(af) < uint32(ba) {
		goto a2
	}
	ag = af
a3:
	Fn259(m, l+4, a9, dc, ag, a7, a7)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dd != 1 {
		goto a4
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, de, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	af = bb
	goto a1
a2:
	ag = ba
	goto a3
a4:
	dg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dg
	m.G0 = l + 16
	goto aZ
ag:
	Fn350(m, b+20, s)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dr
	fa = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aa:
	K = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn423(m, b+132, K)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dw == -1 {
		goto a5
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	fp = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fp
a6:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dA
	fq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
a5:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn652(m, b+32, dy, dz)
	a = m.M
	goto a6
Y:
	if i == 0 {
		bq = 0
		ak = bq
		al = bq
		am = 1
		goto c
	}
	aj = m.Env.Malloc(m, i)
	a = m.M
	if aj == 0 {
		goto Q
	}
	if i == 0 {
		goto a7
	}
	base.MemoryCopy(m, aj, bo, i)
a7:
	ak = i
	al = i
	am = aj
	goto c
W:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+197)))
	if dK != 0 {
		goto a8
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l2)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	Fn392(m, b+328, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	goto a
X:
	L = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	Fn801(m, l0, b+132, l3)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dH != 0 {
		goto a9
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dI
	fx = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fx
	Fn804(m, b+144, b+328)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dJ
	fy = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a9:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
a8:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn393(m, b+328, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dO
	fD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fD
	goto a
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn314(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn315(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn770(m, l0, g, l1, l2)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, e, aV, aW, aX, D, aY, E, k, aZ, F, G, a0, a1, u int32
	var a2, a3, a4, H, a5, g, c, a6, a7, l, a8, a9, v, ba, bb, bc int32
	var I, bd, be, w, bf, bg, bh, J, bi, x, h, bj, bk, bl, K, bm int32
	var d, y, bn, bo, bp, L, bq, j, br, N, bs, i, z, O, bt, bu int32
	var bv, P, Q, R, S, T, bw, n, A, bx, U, V, o, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, p, af, ag, by, ah, bz, ai, bA, bB, aj int32
	var ak, al, bC, am, bD, bE, bF, bG, bH, an, bI, bJ, ao, bK, bL, bM int32
	var bN, bO, ap, bP, bQ, aq, bR, bS, ar, bT, bU, bV, bW, q, bX, bY int32
	var as, bZ, at, au, b0, b1, av, aw, b2, b3, ax, b4, b5, r, b6, b7 int32
	var ay, b8, az, aA, b9, ca, cb, cc, cd, ce, s, cf, cg, aB, ch, aC int32
	var aD, ci, cj, ck, cl, cm, cn, aE, aF, co, t, cp, cq, aG, cr, aH int32
	var aI, cs, ct, cu, cv, cw, cx, cy, cz, cA, aJ, cB, cC, aK, cD, cE int32
	var cF, B, cG, aL, f, cH, cI, cJ, aM, aN, aO, aP, aQ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var C, aR, aS, aT, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, ev int64
	aU = m.G0
	b = aU - 336
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+87)))
	if aW&32 != 0 {
		goto r
	}
	aX = m.G14
	D = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < D {
		goto s
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(aY))) = D + 1
s:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
t:
	k = m.Env.Malloc(m, int32(8))
	a = m.M
	if k == 0 {
		goto u
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a0 + 526372
e:
	m.G0 = b + 336
	return
l:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
f:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto e
	}
	goto l
c:
	switch l + -3 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	}
b:
	B = 8
	cG = m.G0
	aL = 16
	f = cG - aL
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	cH = m.G2
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(cH+B)<<32 | base.I64_extend_i32_u(f)
	cI = m.G1
	Fn973(m, l0+B, cI+33709, f+B)
	a = m.M
	m.G0 = f + aL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
I:
	p = m.Env.Malloc(m, int32(112))
	a = m.M
	if p == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	af = 8
	base.MemoryCopy(m, p+af, b+af, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto f
h:
	Fn1619(m, b+8)
	a = m.M
	goto c
m:
	w = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = c0
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 335
	if bf != 2 {
		goto K
	}
	J = w + 504124
L:
	Fn967(m, b+288, e, J)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bi == 0 {
		goto M
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -3
	goto h
u:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	u = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cK
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if a2 != 2 {
		goto N
	}
	H = u + 502332
O:
	Fn966(m, b+8, e, H)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 != 1 {
		goto P
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
N:
	a3 = m.G1
	a4 = Fn272(m, a3+502328, b+288)
	a = m.M
	H = a4
	goto O
P:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, g, b+288)
	a = m.M
	if c == 0 {
		Fn239(m, b+16)
		a = m.M
		cP = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cR
		a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if a1&1 == 0 {
		goto c
	}
	switch l + -5 {
	case 0:
		goto Q
	default:
		goto c
	case 4:
	}
	cS = *(*int64)(unsafe.Add(a, uint32(c)))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if base.B2i32(cS^8314045561195225444|(cT^115) == 0) == 0 {
		goto c
	}
	v = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cU
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if ba != 2 {
		goto R
	}
	I = v + 504076
S:
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	be = m.Env.PyDict_Contains(m, e, bd)
	a = m.M
	switch be {
	case 0:
		goto m
	case 1:
		goto c
	default:
	}
	Fn286(m, b+288)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if cV != 1 {
		goto T
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
U:
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+174)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+118)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+126)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+134)) = C
	aT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+142)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -3
	goto h
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if a8^1701080941|(a9^108) != 0 {
		goto c
	}
	goto m
R:
	bb = m.G1
	bc = Fn272(m, bb+504072, b+288)
	a = m.M
	I = bc
	goto S
T:
	Fn189(m, b+192)
	a = m.M
	goto U
K:
	bg = m.G1
	bh = Fn272(m, bg+504120, b+152)
	a = m.M
	J = bh
	goto L
M:
	x = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+292))
	c5 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = c5
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if bj != 2 {
		goto V
	}
	K = x + 504092
W:
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	d = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	if d != 0 {
		goto X
	}
	Fn286(m, b+288)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if c6 != 1 {
		goto Y
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
Z:
	db = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -3
i:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z == 0 {
		goto n
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 2 <= uint32(ae+3) {
		goto I
	}
	if ae != -3 {
		goto c
	}
	goto h
V:
	bk = m.G1
	bl = Fn272(m, bk+504088, b+288)
	a = m.M
	K = bl
	goto W
n:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
aa:
	Fn1618(m, b+8, A)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto g
	}
	goto n
X:
	y = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = df
	bn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if bn != 2 {
		goto ab
	}
	L = y + 504108
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	j = m.Env.PyObject_GetItem(m, d, bq)
	a = m.M
	if j != 0 {
		goto ad
	}
	Fn286(m, b+288)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if dg != 1 {
		goto ae
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
af:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	Fn437(m, b+152)
	a = m.M
	o = -2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
Y:
	Fn189(m, b+224)
	a = m.M
	goto Z
ab:
	bo = m.G1
	bp = Fn272(m, bo+504104, b+288)
	a = m.M
	L = bp
	goto ac
k:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if A != 0 {
		goto aa
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dw
	o = -3
	goto j
ag:
	Fn189(m, b+256)
	a = m.M
	goto k
ae:
	Fn189(m, b+112)
	a = m.M
	goto af
ad:
	Fn310(m, b+288, j)
	a = m.M
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if N != 1 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bs == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+320))
	z = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if z == 0 {
		goto ah
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		goto ai
	}
	m.T0[O].(func(*base.Module, int32))(m, z)
	a = m.M
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bt == 0 {
		goto d
	}
	m.Env.Free(m, z)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	T = -2
	if N != 0 {
		o = T
		goto j
	}
	if br&1 == 0 {
		o = T
		goto j
	}
	bw = m.G1
	n = Fn353(m, bw+43593, 22)
	a = m.M
	A = m.Env.PyObject_GetItem(m, d, n)
	a = m.M
	if A != 0 {
		goto k
	}
	Fn286(m, b+288)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bx == 0 {
		goto ag
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = do
	goto k
ah:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[0])))
	if !(0 < bv) {
		Fn224(m, i)
		a = m.M
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
J:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cJ != 1 {
		goto aj
	}
	es = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	aM = 8
	Fn1680(m, l0+aM, c, l, b+aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto e
	}
	goto l
ak:
	Fn1679(m, l0+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
al:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = c + 3
	cD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cC^1886220131|(cD^2019912816) != 0 {
		goto am
	}
	Fn1677(m, l0, l1, l2)
	a = m.M
	goto a
an:
	eq = *(*int64)(unsafe.Add(a, uint32(c)))
	er = *(*int64)(unsafe.Add(a, uint32(aF)))
	if eq^7598814394216506724|(er^8317708060515200617) != 0 {
		goto b
	}
	Fn1676(m, l0, l1, l2, l3)
	a = m.M
	goto a
ao:
	eo = *(*int64)(unsafe.Add(a, uint32(c)))
	ep = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if eo^7598814394216506724|(ep^7378429103968315764) != 0 {
		goto b
	}
	Fn1675(m, l0, l1, l3)
	a = m.M
	goto a
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB != 1684632949 {
		goto b
	}
	Fn1674(m, l0, l1, l2)
	a = m.M
	goto a
aq:
	em = *(*int64)(unsafe.Add(a, uint32(c)))
	aJ = c + 6
	en = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if em^8027716266735990125|(en^7814437141528932200) != 0 {
		goto ao
	}
	Fn1673(m, l0, l1, l2)
	a = m.M
	goto a
ar:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if (cz^29301|(cA^108))&65535 != 0 {
		goto b
	}
	Fn1672(m, l0, l1, l2)
	a = m.M
	goto a
as:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy != 1852797802 {
		goto ap
	}
	Fn1671(m, l0, l1, l2, l3)
	a = m.M
	goto a
at:
	ek = *(*int64)(unsafe.Add(a, uint32(c)))
	el = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
	if ek^7290603697245222243|(el^1919906418) != 0 {
		goto b
	}
	Fn1670(m, l0, l1, l2, l3)
	a = m.M
	goto a
au:
	ei = *(*int64)(unsafe.Add(a, uint32(c)))
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if ei^8031151179464336743|(ej^114) != 0 {
		goto b
	}
	Fn1669(m, l0, l1, l2, l3)
	a = m.M
	goto a
av:
	eg = *(*int64)(unsafe.Add(a, uint32(c)))
	eh = *(*int64)(unsafe.Add(a, uint32(av)))
	if eg^3274802119968781162|(eh^7957693916049845618) != 0 {
		goto aq
	}
	Fn1668(m, l0, l1, l2, l3)
	a = m.M
	goto a
aw:
	ee = *(*int64)(unsafe.Add(a, uint32(c)))
	ef = *(*int64)(unsafe.Add(a, uint32(aw)))
	if ee^8299415510143492460|(ef^8386662871394889074) != 0 {
		goto b
	}
	Fn1667(m, l0, l1, l2, l3)
	a = m.M
	goto a
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if cw^1767991395|(cx^110) != 0 {
		goto b
	}
	Fn1666(m, l0, l1, l2, l3)
	a = m.M
	goto a
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cu^1634100580|(cv^1953264993) != 0 {
		goto al
	}
	Fn1665(m, l0, l1, l2, l3)
	a = m.M
	goto a
az:
	ec = *(*int64)(unsafe.Add(a, uint32(c)))
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	if ec^8389754676633367137|(ed^863382899) != 0 {
		goto at
	}
	Fn1664(m, l0, l1, l2, l3)
	a = m.M
	goto a
aA:
	ea = *(*int64)(unsafe.Add(a, uint32(c)))
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if ea^8389754676633367137|(eb^115) != 0 {
		goto au
	}
	Fn1663(m, l0, l1, l2, l3)
	a = m.M
	goto a
aB:
	d9 = *(*int64)(unsafe.Add(a, uint32(c)))
	if d9 != 7308324465885864291 {
		goto b
	}
	co = m.G0
	t = co - 16
	m.G0 = t
	cp = m.G1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[24]))))
	if cq == 3 {
		goto aC
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aG + 500104
	Fn1056(m, aG+500108, t+12)
	a = m.M
aC:
	cr = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + 1
	if aI < 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ct
	m.G0 = t + 16
	goto a
aE:
	d5 = *(*int64)(unsafe.Add(a, uint32(c)))
	d6 = *(*int64)(unsafe.Add(a, uint32(al)))
	if d5^7022364637025629033|(d6^7305804385369681513) != 0 {
		goto aF
	}
	Fn1660(m, l0, l1)
	a = m.M
	goto a
aG:
	d1 = *(*int64)(unsafe.Add(a, uint32(c)))
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if d1^7310308002277323366|(d2^116) != 0 {
		goto aH
	}
	Fn1658(m, l0, l1, l2, l3)
	a = m.M
	goto a
aI:
	d0 = *(*int64)(unsafe.Add(a, uint32(c)))
	if d0 != 7308613718931431780 {
		goto aB
	}
	Fn1657(m, l0, l1, l2)
	a = m.M
	goto a
aJ:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm != 1702125924 {
		goto aK
	}
	Fn1655(m, l0, l1, l2)
	a = m.M
	goto a
aL:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ck^1702132066|(cl^115) != 0 {
		goto ax
	}
	Fn1654(m, l0, l1, l2)
	a = m.M
	goto a
aM:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if (cc^28257|(cd^121))&65535 != 0 {
		goto ar
	}
	ce = m.G0
	s = ce - 16
	m.G0 = s
	cf = m.G1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[26]))))
	if cg == 3 {
		goto aN
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aB + 499872
	Fn1056(m, aB+499876, s+12)
	a = m.M
aN:
	ch = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[27])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD + 1
	if aD < 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cj
	m.G0 = s + 16
	goto a
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb != 1836412517 {
		goto aJ
	}
	Fn1652(m, l0, l1, l2)
	a = m.M
	goto a
aQ:
	dZ = *(*int64)(unsafe.Add(a, uint32(c)))
	if dZ != 8316305113558576229 {
		goto aI
	}
	b5 = m.G0
	r = b5 - 16
	m.G0 = r
	b6 = m.G1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[28]))))
	if b7 == 3 {
		goto aR
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ay + 500112
	Fn1056(m, ay+500116, r+12)
	a = m.M
aR:
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[29])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + 1
	if aA < 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ca
	m.G0 = r + 16
	goto a
H:
	dX = *(*int64)(unsafe.Add(a, uint32(c)))
	dY = *(*int64)(unsafe.Add(a, uint32(c+8)))
	if dX^3271705053495519597|(dY^7810770527948006771) != 0 {
		goto b
	}
	Fn1650(m, l0, l1, l2, l3)
	a = m.M
	goto a
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = c + 3
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b3^1702127980|(b4^1818325605) != 0 {
		goto ay
	}
	Fn1649(m, l0, l1)
	a = m.M
	goto a
aU:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 != 1819042147 {
		goto aP
	}
	Fn1648(m, l0, l1, l2, l3)
	a = m.M
	goto a
E:
	dV = *(*int64)(unsafe.Add(a, uint32(c)))
	aw = c + 5
	dW = *(*int64)(unsafe.Add(a, uint32(aw)))
	if dV^7957695015192261990|(dW^8097879461177749353) != 0 {
		goto aw
	}
	Fn1647(m, l0, l1, l2, l3)
	a = m.M
	goto a
aV:
	dT = *(*int64)(unsafe.Add(a, uint32(c)))
	av = c + 6
	dU = *(*int64)(unsafe.Add(a, uint32(av)))
	if dT^7957695015192261990|(dU^7955997335093079663) != 0 {
		goto av
	}
	Fn1646(m, l0, l1, l2)
	a = m.M
	goto a
G:
	dR = *(*int64)(unsafe.Add(a, uint32(c)))
	dS = *(*int64)(unsafe.Add(a, uint32(c+7)))
	if dR^7957695015192261990|(dS^7310027630754016622) != 0 {
		goto b
	}
	Fn1645(m, l0, l1, l2, l3)
	a = m.M
	goto a
aW:
	dP = *(*int64)(unsafe.Add(a, uint32(c)))
	dQ = *(*int64)(unsafe.Add(a, uint32(aj)))
	if dP^7957695015192261990|(dQ^8243122676037414511) != 0 {
		goto aV
	}
	Fn1644(m, l0, l1, l2, l3)
	a = m.M
	goto a
aX:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV != 1701736302 {
		goto aU
	}
	bW = m.G0
	q = bW - 16
	m.G0 = q
	bX = m.G1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[30]))))
	if bY == 3 {
		goto aY
	}
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as + 499992
	Fn1056(m, as+499996, q+12)
	a = m.M
aY:
	bZ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au < 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b1
	m.G0 = q + 16
	goto a
a0:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bT^1853189987|(bU^1919251566) != 0 {
		goto aT
	}
	Fn1642(m, l0, l1, l2, l3)
	a = m.M
	goto a
a1:
	dN = *(*int64)(unsafe.Add(a, uint32(c)))
	ar = c + 8
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	if dN^3270850771379581551|(dO^1952672100) != 0 {
		goto az
	}
	Fn1641(m, l0, l1, l2, l3)
	a = m.M
	goto a
a2:
	dL = *(*int64)(unsafe.Add(a, uint32(c)))
	dM = int64(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if dL^7594316253778375270|(dM^29795) != 0 {
		goto b
	}
	Fn1640(m, l0, l1, l2, l3)
	a = m.M
	goto a
a3:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS != 1952672100 {
		goto aX
	}
	Fn1639(m, l0, l1, l2, l3)
	a = m.M
	goto a
a4:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aq = c + 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if (bQ^25971|(bR^116))&65535 != 0 {
		goto aM
	}
	Fn1638(m, l0, l1, l2, l3)
	a = m.M
	goto a
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = c + 4
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bO^1970365796|(bP^101) != 0 {
		goto aL
	}
	Fn1637(m, l0, l1, l2, l3)
	a = m.M
	goto a
a6:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN != 1953720684 {
		goto a3
	}
	Fn1636(m, l0, l1, l2, l3)
	a = m.M
	goto a
a7:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bL^1819309428|(bM^101) != 0 {
		goto a5
	}
	Fn1635(m, l0, l1, l2, l3)
	a = m.M
	goto a
a8:
	dK = *(*int64)(unsafe.Add(a, uint32(c)))
	if dK != 7957695015191409254 {
		goto aQ
	}
	Fn1634(m, l0, l1, l2)
	a = m.M
	goto a
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = c + 3
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bJ^1768121700|(bK^1818324329) != 0 {
		goto a0
	}
	Fn1633(m, l0, l1, l2)
	a = m.M
	goto a
a9:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	an = c + 4
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bH^1634692198|(bI^116) != 0 {
		goto a7
	}
	Fn1632(m, l0, l1, l2)
	a = m.M
	goto a
w:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG != 1819242338 {
		goto a6
	}
	Fn1631(m, l0, l1, l2)
	a = m.M
	goto a
v:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	am = c + 2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if (bC^29811|(bD^114))&65535 != 0 {
		goto ba
	}
	Fn1629(m, l0, l1, l2)
	a = m.M
	goto a
C:
	dI = *(*int64)(unsafe.Add(a, uint32(c)))
	al = c + 3
	dJ = *(*int64)(unsafe.Add(a, uint32(al)))
	if dI^8463439508957651310|(dJ^7308339945078088805) != 0 {
		goto aE
	}
	Fn1628(m, l0, l1, l2, l3)
	a = m.M
	goto a
A:
	dG = *(*int64)(unsafe.Add(a, uint32(c)))
	ak = c + 8
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dG^8314045561195225444|(dH^115) != 0 {
		goto aG
	}
	Fn1627(m, l0, l1, l3)
	a = m.M
	goto a
F:
	dE = *(*int64)(unsafe.Add(a, uint32(c)))
	aj = c + 6
	dF = *(*int64)(unsafe.Add(a, uint32(aj)))
	if dE^8314045561195225444|(dF^8315740998662845281) != 0 {
		goto aW
	}
	Fn1626(m, l0, l1, l2, l3)
	a = m.M
	goto a
bb:
	dC = *(*int64)(unsafe.Add(a, uint32(c)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	if dC^7594807765187719021|(dD^1935961189) != 0 {
		goto a1
	}
	Fn1625(m, l0, l1, l2, l3)
	a = m.M
	goto a
bc:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bA^1701080941|(bB^108) != 0 {
		goto a9
	}
	Fn1624(m, l0, l1, l3)
	a = m.M
	goto a
z:
	dB = *(*int64)(unsafe.Add(a, uint32(c)))
	if dB != 7308324465885869422 {
		goto a8
	}
	Fn1623(m, l0, l1, l2, l3)
	a = m.M
	goto a
D:
	dz = *(*int64)(unsafe.Add(a, uint32(c)))
	ai = c + 8
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	if dz^8443515263078850932|(dA^1852795246) != 0 {
		goto bb
	}
	Fn1622(m, l0, l1, l2, l3)
	a = m.M
	goto a
x:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = c + 4
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if by^1869180533|(bz^110) != 0 {
		goto bc
	}
	Fn1621(m, l0, l1, l2, l3)
	a = m.M
	goto a
B:
	dx = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = c + 8
	dy = int64(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if dx^7594244780875348340|(dy^29795) != 0 {
		goto a2
	}
	Fn1620(m, l0, l1, l3)
	a = m.M
	goto a
ba:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if (bE^28265|(bF^116))&65535 != 0 {
		goto a4
	}
	Fn1630(m, l0, l1, l2)
	a = m.M
	goto a
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if cn != 1701669236 {
		goto as
	}
	Fn1656(m, l0, l1, l2)
	a = m.M
	goto a
aH:
	d3 = *(*int64)(unsafe.Add(a, uint32(c)))
	aE = c + 8
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if d3^8389191687757195636|(d4^97) != 0 {
		goto aA
	}
	Fn1659(m, l0, l1, l2)
	a = m.M
	goto a
aF:
	d7 = *(*int64)(unsafe.Add(a, uint32(c)))
	aF = c + 3
	d8 = *(*int64)(unsafe.Add(a, uint32(aF)))
	if d7^7810194435373626217|(d8^8319100054835197299) != 0 {
		goto an
	}
	Fn1661(m, l0, l1)
	a = m.M
	goto a
aD:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cE^1635151465|(cF^1684630625) == 0 {
		goto ak
	}
	goto b
	goto b
}
func Fn1843(m *base.Module, l0 int32) {
	h := m.M
	var aR, aA, aS, ay, aT, aU, aV, aB, aW, am, aX, aY, aZ, aC, a0, az int32
	var a1, a2, a3, aD, a4, an, a5, a6, aE, aF int32
	var ao, aG, aH, aI, aJ, t, aK, aL, ap, a, b, c, d, e, f, g int64
	var i, L, j, as, u, N, v, O, k, aM, at, P, au, w, Q, x int64
	var R, l, S, y, T, z, U, n, V, A, W, B, X, o, Y, aq int64
	var ar, Z, av, aN, C, aa, aO, D, ab, p, E, aw, ac, ax, aP, F int64
	var ad, aQ, G, ae, q, af, H, ag, I, ah, r, ai, J, aj, K, ak int64
	var s, al int64
	aR = m.G1
	aA = *(*int32)(unsafe.Add(h, uint32(aR)+uint32(_consts[32])))
	if aA != 0 {
		ay = aA
	} else {
		aS = Fn267(m)
		h = m.M
		ay = aS
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(h, uint32(ay)+4))
	aV = *(*int32)(unsafe.Add(h, uint32(ay)))
	aB = *(*int32)(unsafe.Add(h, uint32(aT)+uint32(_consts[33])))
	if aB != 0 {
		am = aB
	} else {
		aW = Fn268(m)
		h = m.M
		am = aW
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(h, uint32(aU)+12))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, aV)
	h = m.M
	ao = *(*int64)(unsafe.Add(h, uint32(am+8)))
	aG = *(*int64)(unsafe.Add(h, uint32(am)+56))
	aH = *(*int64)(unsafe.Add(h, uint32(am)+40))
	aI = *(*int64)(unsafe.Add(h, uint32(am)+48))
	aJ = *(*int64)(unsafe.Add(h, uint32(am)+32))
	t = *(*int64)(unsafe.Add(h, uint32(am)))
	aC = *(*int32)(unsafe.Add(h, uint32(aX)+uint32(_consts[32])))
	if aC != 0 {
		az = aC
	} else {
		a0 = Fn267(m)
		h = m.M
		az = a0
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(h, uint32(az)+4))
	a3 = *(*int32)(unsafe.Add(h, uint32(az)))
	aD = *(*int32)(unsafe.Add(h, uint32(a1)+uint32(_consts[33])))
	if aD != 0 {
		an = aD
	} else {
		a4 = Fn268(m)
		h = m.M
		an = a4
	}
	a5 = *(*int32)(unsafe.Add(h, uint32(a2)+12))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, a3)
	h = m.M
	aE = 0
	*(*int32)(unsafe.Add(h, uint32(l0)+112)) = aE
	*(*int32)(unsafe.Add(h, uint32(l0)+96)) = aE
	aF = m.G1
	aK = *(*int64)(unsafe.Add(h, uint32(aF)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(h, uint32(l0)+48)) = aK
	aL = *(*int64)(unsafe.Add(h, uint32(aF)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(h, uint32(l0)+56)) = aL
	*(*int64)(unsafe.Add(h, uint32(l0))) = aK
	*(*int64)(unsafe.Add(h, uint32(l0)+8)) = aL
	ap = ao ^ base.I64_extend_i32_u(aZ)
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	i = -6364136223846793006
	L = (ap<<(uint(a)%64) | ap&b<<(uint(c)%64) | (ap&d<<(uint(e)%64) | ap&f<<(uint(g)%64)) | (int64(uint64(ao)>>(uint(g)%64))&f | int64(uint64(ao)>>(uint(e)%64))&d | (int64(uint64(ao)>>(uint(c)%64))&b | int64(uint64(ao)>>(uint(a)%64))))) * i
	j = 3278503208170049880
	as = L<<(uint(a)%64) | L&b<<(uint(c)%64) | (L&d<<(uint(e)%64) | L&f<<(uint(g)%64)) | (int64(uint64(L)>>(uint(g)%64))&f | int64(uint64(L)>>(uint(e)%64))&d | (int64(uint64(L)>>(uint(c)%64))&b | int64(uint64(L)>>(uint(a)%64)))) ^ ap*j
	u = as ^ aG
	N = (u<<(uint(a)%64) | u&b<<(uint(c)%64) | (u&d<<(uint(e)%64) | u&f<<(uint(g)%64)) | (int64(uint64(u)>>(uint(g)%64))&f | int64(uint64(u)>>(uint(e)%64))&d | (int64(uint64(u)>>(uint(c)%64))&b | int64(uint64(u)>>(uint(a)%64))))) * i
	v = u*j ^ (N<<(uint(a)%64) | N&b<<(uint(c)%64) | (N&d<<(uint(e)%64) | N&f<<(uint(g)%64)) | (int64(uint64(N)>>(uint(g)%64))&f | int64(uint64(N)>>(uint(e)%64))&d | (int64(uint64(N)>>(uint(c)%64))&b | int64(uint64(N)>>(uint(a)%64))))) ^ aJ
	O = (v<<(uint(a)%64) | v&b<<(uint(c)%64) | (v&d<<(uint(e)%64) | v&f<<(uint(g)%64)) | (int64(uint64(v)>>(uint(g)%64))&f | int64(uint64(v)>>(uint(e)%64))&d | (int64(uint64(v)>>(uint(c)%64))&b | int64(uint64(v)>>(uint(a)%64))))) * i
	k = O<<(uint(a)%64) | O&b<<(uint(c)%64) | (O&d<<(uint(e)%64) | O&f<<(uint(g)%64)) | (int64(uint64(O)>>(uint(g)%64))&f | int64(uint64(O)>>(uint(e)%64))&d | (int64(uint64(O)>>(uint(c)%64))&b | int64(uint64(O)>>(uint(a)%64)))) ^ v*j
	aM = -1
	at = t ^ aM
	P = (k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))) * at
	au = t<<(uint(a)%64) | t&b<<(uint(c)%64) | (t&d<<(uint(e)%64) | t&f<<(uint(g)%64)) | (int64(uint64(t)>>(uint(g)%64))&f | int64(uint64(t)>>(uint(e)%64))&d | (int64(uint64(t)>>(uint(c)%64))&b | int64(uint64(t)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l0)+40)) = base.I64_rotl(P<<(uint(a)%64)|P&b<<(uint(c)%64)|(P&d<<(uint(e)%64)|P&f<<(uint(g)%64))|(int64(uint64(P)>>(uint(g)%64))&f|int64(uint64(P)>>(uint(e)%64))&d|(int64(uint64(P)>>(uint(c)%64))&b|int64(uint64(P)>>(uint(a)%64))))^k*au, k)
	w = as ^ aI
	Q = (w<<(uint(a)%64) | w&b<<(uint(c)%64) | (w&d<<(uint(e)%64) | w&f<<(uint(g)%64)) | (int64(uint64(w)>>(uint(g)%64))&f | int64(uint64(w)>>(uint(e)%64))&d | (int64(uint64(w)>>(uint(c)%64))&b | int64(uint64(w)>>(uint(a)%64))))) * i
	x = w*j ^ (Q<<(uint(a)%64) | Q&b<<(uint(c)%64) | (Q&d<<(uint(e)%64) | Q&f<<(uint(g)%64)) | (int64(uint64(Q)>>(uint(g)%64))&f | int64(uint64(Q)>>(uint(e)%64))&d | (int64(uint64(Q)>>(uint(c)%64))&b | int64(uint64(Q)>>(uint(a)%64))))) ^ aH
	R = (x<<(uint(a)%64) | x&b<<(uint(c)%64) | (x&d<<(uint(e)%64) | x&f<<(uint(g)%64)) | (int64(uint64(x)>>(uint(g)%64))&f | int64(uint64(x)>>(uint(e)%64))&d | (int64(uint64(x)>>(uint(c)%64))&b | int64(uint64(x)>>(uint(a)%64))))) * i
	l = R<<(uint(a)%64) | R&b<<(uint(c)%64) | (R&d<<(uint(e)%64) | R&f<<(uint(g)%64)) | (int64(uint64(R)>>(uint(g)%64))&f | int64(uint64(R)>>(uint(e)%64))&d | (int64(uint64(R)>>(uint(c)%64))&b | int64(uint64(R)>>(uint(a)%64)))) ^ x*j
	S = (l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))) * at
	*(*int64)(unsafe.Add(h, uint32(l0)+32)) = base.I64_rotl(S<<(uint(a)%64)|S&b<<(uint(c)%64)|(S&d<<(uint(e)%64)|S&f<<(uint(g)%64))|(int64(uint64(S)>>(uint(g)%64))&f|int64(uint64(S)>>(uint(e)%64))&d|(int64(uint64(S)>>(uint(c)%64))&b|int64(uint64(S)>>(uint(a)%64))))^l*au, l)
	y = as ^ aH
	T = (y<<(uint(a)%64) | y&b<<(uint(c)%64) | (y&d<<(uint(e)%64) | y&f<<(uint(g)%64)) | (int64(uint64(y)>>(uint(g)%64))&f | int64(uint64(y)>>(uint(e)%64))&d | (int64(uint64(y)>>(uint(c)%64))&b | int64(uint64(y)>>(uint(a)%64))))) * i
	z = y*j ^ (T<<(uint(a)%64) | T&b<<(uint(c)%64) | (T&d<<(uint(e)%64) | T&f<<(uint(g)%64)) | (int64(uint64(T)>>(uint(g)%64))&f | int64(uint64(T)>>(uint(e)%64))&d | (int64(uint64(T)>>(uint(c)%64))&b | int64(uint64(T)>>(uint(a)%64))))) ^ aG
	U = (z<<(uint(a)%64) | z&b<<(uint(c)%64) | (z&d<<(uint(e)%64) | z&f<<(uint(g)%64)) | (int64(uint64(z)>>(uint(g)%64))&f | int64(uint64(z)>>(uint(e)%64))&d | (int64(uint64(z)>>(uint(c)%64))&b | int64(uint64(z)>>(uint(a)%64))))) * i
	n = U<<(uint(a)%64) | U&b<<(uint(c)%64) | (U&d<<(uint(e)%64) | U&f<<(uint(g)%64)) | (int64(uint64(U)>>(uint(g)%64))&f | int64(uint64(U)>>(uint(e)%64))&d | (int64(uint64(U)>>(uint(c)%64))&b | int64(uint64(U)>>(uint(a)%64)))) ^ z*j
	V = (n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))) * at
	*(*int64)(unsafe.Add(h, uint32(l0)+24)) = base.I64_rotl(V<<(uint(a)%64)|V&b<<(uint(c)%64)|(V&d<<(uint(e)%64)|V&f<<(uint(g)%64))|(int64(uint64(V)>>(uint(g)%64))&f|int64(uint64(V)>>(uint(e)%64))&d|(int64(uint64(V)>>(uint(c)%64))&b|int64(uint64(V)>>(uint(a)%64))))^n*au, n)
	A = as ^ aJ
	W = (A<<(uint(a)%64) | A&b<<(uint(c)%64) | (A&d<<(uint(e)%64) | A&f<<(uint(g)%64)) | (int64(uint64(A)>>(uint(g)%64))&f | int64(uint64(A)>>(uint(e)%64))&d | (int64(uint64(A)>>(uint(c)%64))&b | int64(uint64(A)>>(uint(a)%64))))) * i
	B = A*j ^ (W<<(uint(a)%64) | W&b<<(uint(c)%64) | (W&d<<(uint(e)%64) | W&f<<(uint(g)%64)) | (int64(uint64(W)>>(uint(g)%64))&f | int64(uint64(W)>>(uint(e)%64))&d | (int64(uint64(W)>>(uint(c)%64))&b | int64(uint64(W)>>(uint(a)%64))))) ^ aI
	X = (B<<(uint(a)%64) | B&b<<(uint(c)%64) | (B&d<<(uint(e)%64) | B&f<<(uint(g)%64)) | (int64(uint64(B)>>(uint(g)%64))&f | int64(uint64(B)>>(uint(e)%64))&d | (int64(uint64(B)>>(uint(c)%64))&b | int64(uint64(B)>>(uint(a)%64))))) * i
	o = X<<(uint(a)%64) | X&b<<(uint(c)%64) | (X&d<<(uint(e)%64) | X&f<<(uint(g)%64)) | (int64(uint64(X)>>(uint(g)%64))&f | int64(uint64(X)>>(uint(e)%64))&d | (int64(uint64(X)>>(uint(c)%64))&b | int64(uint64(X)>>(uint(a)%64)))) ^ B*j
	Y = (o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(o)>>(uint(g)%64))&f | int64(uint64(o)>>(uint(e)%64))&d | (int64(uint64(o)>>(uint(c)%64))&b | int64(uint64(o)>>(uint(a)%64))))) * at
	*(*int64)(unsafe.Add(h, uint32(l0)+16)) = base.I64_rotl(Y<<(uint(a)%64)|Y&b<<(uint(c)%64)|(Y&d<<(uint(e)%64)|Y&f<<(uint(g)%64))|(int64(uint64(Y)>>(uint(g)%64))&f|int64(uint64(Y)>>(uint(e)%64))&d|(int64(uint64(Y)>>(uint(c)%64))&b|int64(uint64(Y)>>(uint(a)%64))))^o*au, o)
	aq = *(*int64)(unsafe.Add(h, uint32(an+8)))
	ar = aq ^ base.I64_extend_i32_u(a6)
	Z = (ar<<(uint(a)%64) | ar&b<<(uint(c)%64) | (ar&d<<(uint(e)%64) | ar&f<<(uint(g)%64)) | (int64(uint64(aq)>>(uint(g)%64))&f | int64(uint64(aq)>>(uint(e)%64))&d | (int64(uint64(aq)>>(uint(c)%64))&b | int64(uint64(aq)>>(uint(a)%64))))) * i
	av = Z<<(uint(a)%64) | Z&b<<(uint(c)%64) | (Z&d<<(uint(e)%64) | Z&f<<(uint(g)%64)) | (int64(uint64(Z)>>(uint(g)%64))&f | int64(uint64(Z)>>(uint(e)%64))&d | (int64(uint64(Z)>>(uint(c)%64))&b | int64(uint64(Z)>>(uint(a)%64)))) ^ ar*j
	aN = *(*int64)(unsafe.Add(h, uint32(an)+56))
	C = av ^ aN
	aa = (C<<(uint(a)%64) | C&b<<(uint(c)%64) | (C&d<<(uint(e)%64) | C&f<<(uint(g)%64)) | (int64(uint64(C)>>(uint(g)%64))&f | int64(uint64(C)>>(uint(e)%64))&d | (int64(uint64(C)>>(uint(c)%64))&b | int64(uint64(C)>>(uint(a)%64))))) * i
	aO = *(*int64)(unsafe.Add(h, uint32(an)+32))
	D = C*j ^ (aa<<(uint(a)%64) | aa&b<<(uint(c)%64) | (aa&d<<(uint(e)%64) | aa&f<<(uint(g)%64)) | (int64(uint64(aa)>>(uint(g)%64))&f | int64(uint64(aa)>>(uint(e)%64))&d | (int64(uint64(aa)>>(uint(c)%64))&b | int64(uint64(aa)>>(uint(a)%64))))) ^ aO
	ab = (D<<(uint(a)%64) | D&b<<(uint(c)%64) | (D&d<<(uint(e)%64) | D&f<<(uint(g)%64)) | (int64(uint64(D)>>(uint(g)%64))&f | int64(uint64(D)>>(uint(e)%64))&d | (int64(uint64(D)>>(uint(c)%64))&b | int64(uint64(D)>>(uint(a)%64))))) * i
	p = ab<<(uint(a)%64) | ab&b<<(uint(c)%64) | (ab&d<<(uint(e)%64) | ab&f<<(uint(g)%64)) | (int64(uint64(ab)>>(uint(g)%64))&f | int64(uint64(ab)>>(uint(e)%64))&d | (int64(uint64(ab)>>(uint(c)%64))&b | int64(uint64(ab)>>(uint(a)%64)))) ^ D*j
	E = *(*int64)(unsafe.Add(h, uint32(an)))
	aw = E ^ aM
	ac = (p<<(uint(a)%64) | p&b<<(uint(c)%64) | (p&d<<(uint(e)%64) | p&f<<(uint(g)%64)) | (int64(uint64(p)>>(uint(g)%64))&f | int64(uint64(p)>>(uint(e)%64))&d | (int64(uint64(p)>>(uint(c)%64))&b | int64(uint64(p)>>(uint(a)%64))))) * aw
	ax = E<<(uint(a)%64) | E&b<<(uint(c)%64) | (E&d<<(uint(e)%64) | E&f<<(uint(g)%64)) | (int64(uint64(E)>>(uint(g)%64))&f | int64(uint64(E)>>(uint(e)%64))&d | (int64(uint64(E)>>(uint(c)%64))&b | int64(uint64(E)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l0)+88)) = base.I64_rotl(ac<<(uint(a)%64)|ac&b<<(uint(c)%64)|(ac&d<<(uint(e)%64)|ac&f<<(uint(g)%64))|(int64(uint64(ac)>>(uint(g)%64))&f|int64(uint64(ac)>>(uint(e)%64))&d|(int64(uint64(ac)>>(uint(c)%64))&b|int64(uint64(ac)>>(uint(a)%64))))^p*ax, p)
	aP = *(*int64)(unsafe.Add(h, uint32(an)+48))
	F = av ^ aP
	ad = (F<<(uint(a)%64) | F&b<<(uint(c)%64) | (F&d<<(uint(e)%64) | F&f<<(uint(g)%64)) | (int64(uint64(F)>>(uint(g)%64))&f | int64(uint64(F)>>(uint(e)%64))&d | (int64(uint64(F)>>(uint(c)%64))&b | int64(uint64(F)>>(uint(a)%64))))) * i
	aQ = *(*int64)(unsafe.Add(h, uint32(an)+40))
	G = F*j ^ (ad<<(uint(a)%64) | ad&b<<(uint(c)%64) | (ad&d<<(uint(e)%64) | ad&f<<(uint(g)%64)) | (int64(uint64(ad)>>(uint(g)%64))&f | int64(uint64(ad)>>(uint(e)%64))&d | (int64(uint64(ad)>>(uint(c)%64))&b | int64(uint64(ad)>>(uint(a)%64))))) ^ aQ
	ae = (G<<(uint(a)%64) | G&b<<(uint(c)%64) | (G&d<<(uint(e)%64) | G&f<<(uint(g)%64)) | (int64(uint64(G)>>(uint(g)%64))&f | int64(uint64(G)>>(uint(e)%64))&d | (int64(uint64(G)>>(uint(c)%64))&b | int64(uint64(G)>>(uint(a)%64))))) * i
	q = ae<<(uint(a)%64) | ae&b<<(uint(c)%64) | (ae&d<<(uint(e)%64) | ae&f<<(uint(g)%64)) | (int64(uint64(ae)>>(uint(g)%64))&f | int64(uint64(ae)>>(uint(e)%64))&d | (int64(uint64(ae)>>(uint(c)%64))&b | int64(uint64(ae)>>(uint(a)%64)))) ^ G*j
	af = (q<<(uint(a)%64) | q&b<<(uint(c)%64) | (q&d<<(uint(e)%64) | q&f<<(uint(g)%64)) | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64))&d | (int64(uint64(q)>>(uint(c)%64))&b | int64(uint64(q)>>(uint(a)%64))))) * aw
	*(*int64)(unsafe.Add(h, uint32(l0)+80)) = base.I64_rotl(af<<(uint(a)%64)|af&b<<(uint(c)%64)|(af&d<<(uint(e)%64)|af&f<<(uint(g)%64))|(int64(uint64(af)>>(uint(g)%64))&f|int64(uint64(af)>>(uint(e)%64))&d|(int64(uint64(af)>>(uint(c)%64))&b|int64(uint64(af)>>(uint(a)%64))))^q*ax, q)
	H = av ^ aQ
	ag = (H<<(uint(a)%64) | H&b<<(uint(c)%64) | (H&d<<(uint(e)%64) | H&f<<(uint(g)%64)) | (int64(uint64(H)>>(uint(g)%64))&f | int64(uint64(H)>>(uint(e)%64))&d | (int64(uint64(H)>>(uint(c)%64))&b | int64(uint64(H)>>(uint(a)%64))))) * i
	I = aN ^ (H*j ^ (ag<<(uint(a)%64) | ag&b<<(uint(c)%64) | (ag&d<<(uint(e)%64) | ag&f<<(uint(g)%64)) | (int64(uint64(ag)>>(uint(g)%64))&f | int64(uint64(ag)>>(uint(e)%64))&d | (int64(uint64(ag)>>(uint(c)%64))&b | int64(uint64(ag)>>(uint(a)%64))))))
	ah = (I<<(uint(a)%64) | I&b<<(uint(c)%64) | (I&d<<(uint(e)%64) | I&f<<(uint(g)%64)) | (int64(uint64(I)>>(uint(g)%64))&f | int64(uint64(I)>>(uint(e)%64))&d | (int64(uint64(I)>>(uint(c)%64))&b | int64(uint64(I)>>(uint(a)%64))))) * i
	r = ah<<(uint(a)%64) | ah&b<<(uint(c)%64) | (ah&d<<(uint(e)%64) | ah&f<<(uint(g)%64)) | (int64(uint64(ah)>>(uint(g)%64))&f | int64(uint64(ah)>>(uint(e)%64))&d | (int64(uint64(ah)>>(uint(c)%64))&b | int64(uint64(ah)>>(uint(a)%64)))) ^ I*j
	ai = (r<<(uint(a)%64) | r&b<<(uint(c)%64) | (r&d<<(uint(e)%64) | r&f<<(uint(g)%64)) | (int64(uint64(r)>>(uint(g)%64))&f | int64(uint64(r)>>(uint(e)%64))&d | (int64(uint64(r)>>(uint(c)%64))&b | int64(uint64(r)>>(uint(a)%64))))) * aw
	*(*int64)(unsafe.Add(h, uint32(l0)+72)) = base.I64_rotl(ai<<(uint(a)%64)|ai&b<<(uint(c)%64)|(ai&d<<(uint(e)%64)|ai&f<<(uint(g)%64))|(int64(uint64(ai)>>(uint(g)%64))&f|int64(uint64(ai)>>(uint(e)%64))&d|(int64(uint64(ai)>>(uint(c)%64))&b|int64(uint64(ai)>>(uint(a)%64))))^r*ax, r)
	J = av ^ aO
	aj = (J<<(uint(a)%64) | J&b<<(uint(c)%64) | (J&d<<(uint(e)%64) | J&f<<(uint(g)%64)) | (int64(uint64(J)>>(uint(g)%64))&f | int64(uint64(J)>>(uint(e)%64))&d | (int64(uint64(J)>>(uint(c)%64))&b | int64(uint64(J)>>(uint(a)%64))))) * i
	K = aP ^ (J*j ^ (aj<<(uint(a)%64) | aj&b<<(uint(c)%64) | (aj&d<<(uint(e)%64) | aj&f<<(uint(g)%64)) | (int64(uint64(aj)>>(uint(g)%64))&f | int64(uint64(aj)>>(uint(e)%64))&d | (int64(uint64(aj)>>(uint(c)%64))&b | int64(uint64(aj)>>(uint(a)%64))))))
	ak = (K<<(uint(a)%64) | K&b<<(uint(c)%64) | (K&d<<(uint(e)%64) | K&f<<(uint(g)%64)) | (int64(uint64(K)>>(uint(g)%64))&f | int64(uint64(K)>>(uint(e)%64))&d | (int64(uint64(K)>>(uint(c)%64))&b | int64(uint64(K)>>(uint(a)%64))))) * i
	s = ak<<(uint(a)%64) | ak&b<<(uint(c)%64) | (ak&d<<(uint(e)%64) | ak&f<<(uint(g)%64)) | (int64(uint64(ak)>>(uint(g)%64))&f | int64(uint64(ak)>>(uint(e)%64))&d | (int64(uint64(ak)>>(uint(c)%64))&b | int64(uint64(ak)>>(uint(a)%64)))) ^ K*j
	al = (s<<(uint(a)%64) | s&b<<(uint(c)%64) | (s&d<<(uint(e)%64) | s&f<<(uint(g)%64)) | (int64(uint64(s)>>(uint(g)%64))&f | int64(uint64(s)>>(uint(e)%64))&d | (int64(uint64(s)>>(uint(c)%64))&b | int64(uint64(s)>>(uint(a)%64))))) * aw
	*(*int64)(unsafe.Add(h, uint32(l0)+64)) = base.I64_rotl(al<<(uint(a)%64)|al&b<<(uint(c)%64)|(al&d<<(uint(e)%64)|al&f<<(uint(g)%64))|(int64(uint64(al)>>(uint(g)%64))&f|int64(uint64(al)>>(uint(e)%64))&d|(int64(uint64(al)>>(uint(c)%64))&b|int64(uint64(al)>>(uint(a)%64))))^s*ax, s)
	return
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bG, b, v, bH, n, o, p, ah, V, bI, bJ, bK, w, W, ai, bL int32
	var aj, bM, bN, bO, t, ak, bP, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, bQ, bR, bS, j, q, C, bT, bU, bV, bW, bX, D, ax int32
	var bY, ay, d, bZ, b0, b1, az, aA, E, b2, b3, b4, b5, b6, F, aB int32
	var b7, aC, e, b8, b9, X, ca, cb, cc, aD, Y, cd, ce, G, cf, cg int32
	var ch, ci, cj, aE, aF, aG, aH, aI, aJ, x, u, ck, cl, H, y, cm int32
	var cn, z, A, Z, aK, k, aa, co, cp, cq, aL, cr, cs, r, I, ct int32
	var cu, cv, cw, cx, J, aM, cy, aN, f, cz, K, cA, cB, ab, cC, cD int32
	var cE, aO, cF, cG, g, L, cH, cI, cJ, cK, cL, N, aP, cM, aQ, h int32
	var cN, ac, cO, cP, cQ, aR, cR, cS, B, O, cT, cU, cV, cW, cX, P int32
	var aS, cY, aT, i, cZ, Q, c0, ad, c1, c2, c3, aU, c4, c5, l, c6 int32
	var c7, c8, c9, da, aV, db, dc, aW, aX, dd, aY, de, aZ, df, dg, dh int32
	var s, R, a0, di, c, a1, dj, ae, dk, dl, dm, dn, do, a2, af, a3 int32
	var ag, a4, a5, dp, dq, a6, a7, a8, a9, ba, bb, S, dr, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, ds, dt, du, dv, bo, bp, dw int32
	var dx, bq, T, dy, br, bs, U, bt, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, bu, bv, bw, bx, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, by, bz, bA, bB, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, bC, bD, bE, bF, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM int64
	bG = m.G0
	b = bG - 400
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if v == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if bH != 0 {
		goto F
	}
	Fn1979(m, b+272, l1, l2, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+280))
	o = *(*int32)(unsafe.Add(a, uint32(b)+284))
	p = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ah == -1 {
		goto G
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = v
a:
	m.G0 = b + 400
	return
l:
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741824 <= bt {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bt + 1
H:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Fn1984(m, l0, dz, U, dA, dB)
	a = m.M
	goto c
e:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = m.T0[dx].(func(*base.Module, int32) int32)(m, dw)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(bq)))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bq))) = dy
	if T == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
f:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[0])))
	if 0 < dv {
		goto I
	}
	Fn224(m, t)
	a = m.M
	goto e
m:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ds != 2 {
		goto J
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dt)
J:
	Fn1983(m, l0, l1, l2, 0, l3)
	a = m.M
	goto a
d:
	aa = m.G1
	eJ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eJ
	co = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if co != 2 {
		goto K
	}
	aL = aa + 508260
L:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = *(*int32)(unsafe.Add(a, uint32(aL)))
	r = m.Env.PyObject_GetAttr(m, cr, cs)
	a = m.M
	if r != 0 {
		goto M
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto N
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[12])))
	if cv == 2 {
		goto O
	}
	Fn187(m, b+399)
	a = m.M
O:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[13])))
	if cu == cx {
		goto P
	}
	J = b + 64
	aM = 0
	cy = m.G0
	aN = 48
	f = cy - aN
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aM)
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cz)
	Fn3039(m, f+36, f+47)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = eN
	m.G0 = f + aN
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K = b + 64
	eO = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eV
	cA = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	goto a
R:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn193(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = Fn1981(m, l2, aJ)
	a = m.M
	if aI == 0 {
		goto T
	}
	if x != 0 {
		goto n
	}
	u = Fn1981(m, l2, aI)
	a = m.M
	if u == 0 {
		goto m
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if ck != 2 {
		k = u
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < y {
		k = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = y + 1
	if y == 1073741823 {
		k = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	if y != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = u
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = m.Env.PySet_New(m, int32(0))
	a = m.M
	if bS == bR {
		goto V
	}
	q = b + 320
	if j != 0 {
		goto W
	}
	C = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if C == 0 {
		goto X
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[12])))
	if bV == 2 {
		goto Y
	}
	Fn187(m, b+399)
	a = m.M
Y:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[13])))
	if bU == bX {
		goto S
	}
	D = b + 320
	ax = 0
	bY = m.G0
	ay = 48
	d = bY - ay
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ax)
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bZ)
	Fn3039(m, d+36, d+47)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = dS
	m.G0 = d + ay
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d2 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d9
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b9
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn1980(m, b+272, v, b+12, b+16, b+20)
	a = m.M
	dK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if dK != 1 {
		goto Z
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = bx
	dL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = bw
	dM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = bv
	dN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = bu
	dO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bP
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
F:
	V = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dF
	bI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if bI != 2 {
		goto aa
	}
	w = V + 503068
ab:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= ai {
		aj = W
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = bL
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN + 296
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1889(m, b+272, bO+8, l2, l3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ak == -1 {
		goto U
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	goto e
aa:
	bJ = m.G1
	bK = Fn272(m, bJ+503064, b+272)
	a = m.M
	w = bK
	goto ab
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	U = bQ
	goto l
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	Fn398(m, b+20)
	a = m.M
	Fn1962(m, b+24)
	a = m.M
	U = Y
	goto l
u:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
ae:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = m.Env.PyObject_GenericSetAttr(m, Y, ch, t)
	a = m.M
	if ci != -1 {
		goto ad
	}
	Fn286(m, b+272)
	a = m.M
	ew = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if ew != 1 {
		goto af
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eA
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eI
	cj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cj
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eo = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ev
	cg = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cg
	goto u
ah:
	Fn189(m, b+240)
	a = m.M
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	G = b + 360
	eg = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = el
	em = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = en
	cf = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
	goto f
ai:
	Fn189(m, b+360)
	a = m.M
	goto w
x:
	X = m.G1
	ea = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = ea
	ca = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if ca != 2 {
		goto aj
	}
	aD = X + 501484
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(aD)))
	ce = m.Env.PyObject_GenericSetAttr(m, Y, cd, j)
	a = m.M
	if ce != -1 {
		goto ae
	}
	Fn286(m, b+272)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if eb != 1 {
		goto ah
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ef
	goto v
X:
	Fn189(m, b+320)
	a = m.M
	goto i
V:
	if j != 0 {
		goto x
	}
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto ai
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[12])))
	if b4 == 2 {
		goto al
	}
	Fn187(m, b+399)
	a = m.M
al:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[13])))
	if b3 == b6 {
		goto R
	}
	F = b + 360
	aB = 0
	b7 = m.G0
	aC = 48
	e = b7 - aC
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aB)
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b8)
	Fn3039(m, e+36, e+47)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = d1
	m.G0 = e + aC
	goto w
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	b1 = m.Env.PySet_Add(m, j, b0)
	a = m.M
	if -1 < b1 {
		goto x
	}
	Fn286(m, b+272)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if dT != 1 {
		goto am
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(q))) = dX
an:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
am:
	Fn189(m, b+320)
	a = m.M
	goto an
aj:
	cb = m.G1
	cc = Fn272(m, cb+501480, b+272)
	a = m.M
	aD = cc
	goto ak
af:
	Fn189(m, b+208)
	a = m.M
	goto ag
n:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	switch cm {
	default:
		k = x
		goto d
	case 1:
		goto y
	case 2:
		goto ao
	}
T:
	if x == 0 {
		goto m
	}
	goto n
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto a
ao:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if z != aJ {
		k = x
		goto d
	}
	goto y
K:
	cp = m.G1
	cq = Fn272(m, cp+508256, b+272)
	a = m.M
	aL = cq
	goto L
g:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
j:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto g
h:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
z:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto h
b:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
aq:
	Fn193(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn193(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn193(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if cB != 0 {
		goto as
	}
	ab = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eW
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if cC != 2 {
		goto at
	}
	aO = ab + 508292
au:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	cG = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = m.Env.PyObject_GetAttr(m, cF, cG)
	a = m.M
	if g != 0 {
		goto av
	}
	L = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if L == 0 {
		goto aw
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[12])))
	if cJ == 2 {
		goto ax
	}
	Fn187(m, b+399)
	a = m.M
ax:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[13])))
	if cI == cL {
		goto ar
	}
	N = b + 104
	aP = 0
	cM = m.G0
	aQ = 48
	h = cM - aQ
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aP)
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cN)
	Fn3039(m, h+36, h+47)
	a = m.M
	eX = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = e0
	m.G0 = h + aQ
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = b + 104
	e6 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fd
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c0
	goto g
N:
	Fn189(m, b+64)
	a = m.M
	goto Q
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1983(m, l0, l1, b+24, b+12, l3)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	S = b + 144
	fF = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fM
	dr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dr
	goto g
aA:
	Fn189(m, b+144)
	a = m.M
	goto A
av:
	ad = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = fe
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if c1 != 2 {
		goto aB
	}
	aU = ad + 508276
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = m.Env.PyObject_GetAttr(m, c4, c5)
	a = m.M
	if l != 0 {
		goto aD
	}
	Fn286(m, b+272)
	a = m.M
	ff = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if ff != 1 {
		goto aE
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fj
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fr
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c6
	goto j
aw:
	Fn189(m, b+104)
	a = m.M
	goto ay
as:
	ac = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = e1
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if cO != 2 {
		goto aG
	}
	aR = ac + 503068
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	B = m.Env.PyObject_GetAttr(m, cR, cS)
	a = m.M
	if B != 0 {
		goto az
	}
	O = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if O == 0 {
		goto aA
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[12])))
	if cV == 2 {
		goto aI
	}
	Fn187(m, b+399)
	a = m.M
aI:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[13])))
	if cU == cX {
		goto aq
	}
	P = b + 144
	aS = 0
	cY = m.G0
	aT = 48
	i = cY - aT
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(aS)
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(cZ)
	Fn3039(m, i+36, i+47)
	a = m.M
	e2 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = e5
	m.G0 = i + aT
	goto A
at:
	cD = m.G1
	cE = Fn272(m, cD+508288, b+272)
	a = m.M
	aO = cE
	goto au
aG:
	cP = m.G1
	cQ = Fn272(m, cP+503064, b+272)
	a = m.M
	aR = cQ
	goto aH
aB:
	c2 = m.G1
	c3 = Fn272(m, c2+508272, b+272)
	a = m.M
	aU = c3
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	c7 = m.G15
	if l == c7 {
		goto aJ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+87)))
	if c9&32 != 0 {
		goto aK
	}
	da = m.G14
	aV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aV {
		goto aL
	}
	db = m.G14
	*(*int32)(unsafe.Add(a, uint32(db))) = aV + 1
aL:
	dc = m.G14
	Fn1982(m, l0, g, dc)
	a = m.M
	goto h
aE:
	Fn189(m, b+176)
	a = m.M
	goto aF
aK:
	Fn817(m, b+272, g)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dg != 1 {
		goto aM
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = bB
	fs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = bA
	ft = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = bz
	fu = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = by
	fv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fv
	dh = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dh
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1983(m, l0, l1, b+20, b+12, l3)
	a = m.M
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
	dd = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aY {
		goto b
	}
	de = m.G15
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = aZ
	if aZ != 0 {
		goto b
	}
	df = m.G15
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	goto b
aM:
	s = *(*int32)(unsafe.Add(a, uint32(b)+276))
	R = b + 24
	a0 = b + 16
	di = m.G0
	c = di - 96
	m.G0 = c
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	dj = Fn445(m, a1)
	a = m.M
	if dj != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 15
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae + 202308
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae + 59405
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 95
	if dk != 2 {
		goto aO
	}
	dl = m.G1
	a2 = dl + 604712
aP:
	af = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(R))) = a1
aR:
	m.G0 = c + 96
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 == 0 {
		goto aS
	}
	Fn1982(m, l0, a5, a4)
	a = m.M
	goto z
aT:
	fw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = fz
	ag = m.G1
	Fn223(m, ag+475794, 43, c, ag+492608, ag+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a0
	goto aR
aO:
	dm = m.G1
	Fn446(m, c+48, dm+604708, c)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dn != 0 {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a2 = do
	goto aP
aS:
	dp = *(*int32)(unsafe.Add(a, uint32(a4)))
	Fn1035(m, b+272, s, dp)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if fA == 1 {
		bC = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
		bD = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
		bE = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
		bF = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+276)) = bF
		fB = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fB
		*(*int64)(unsafe.Add(a, uint32(b)+284)) = bE
		fC = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fC
		*(*int64)(unsafe.Add(a, uint32(b)+292)) = bD
		fD = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fD
		*(*int64)(unsafe.Add(a, uint32(b)+300)) = bC
		fE = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fE
		dq = *(*int32)(unsafe.Add(a, uint32(b)+304))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dq
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Fn1983(m, l0, l1, b+20, b+12, l3)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bJ, b, x, bK, n, o, p, U, N, bL, bM, bN, y, O, V, bO int32
	var W, bP, bQ, bR, s, X, bS, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, bT, q, g, A, bU, bV, bW, bX, bY, B, ak, bZ, al int32
	var d, b0, b1, b2, C, b3, b4, b5, b6, b7, D, am, b8, an, e, b9 int32
	var ao, ap, ca, P, cb, cc, cd, aq, Q, ce, cf, cg, ch, ci, cj, ar int32
	var as, ck, cl, at, au, av, aw, cm, cn, ax, E, co, ay, az, cp, cq int32
	var cr, cs, t, aA, ct, cu, cv, aB, aC, cw, h, i, j, aD, R, cx int32
	var cy, cz, z, S, aE, cA, aF, T, cB, cC, k, aG, cD, cE, cF, aH int32
	var aI, aJ, aK, aL, aM, u, cG, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, cH, cI, cJ, cK, cL, aZ, a0, r, v, c, F, cM, cN int32
	var cO, cP, cQ, G, a1, cR, a2, f, cS, cT, cU, a3, a4, cV, H, cW int32
	var w, cX, cY, a5, cZ, c0, a6, a7, c1, c2, c3, c4, a8, a9, ba, bb int32
	var bc, bd, I, be, bf, J, c5, c6, c7, l, bg, bh, K, bi, bj, L int32
	var bk, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, bl, bm, bn, bo, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, bp, bq, br, bs int64
	var el, em, en, eo, ep, bt, bu, bv, bw, eq, er, es, et, bx, by, bz int64
	var bA, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, bB, bC, bD, bE, eR, eS, eT, eU int64
	var eV, bF, bG, bH, bI, eW, eX, eY, eZ int64
	bJ = m.G0
	b = bJ - 256
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if bK != 0 {
		goto B
	}
	Fn2523(m, b+128, l1, l2, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if U == -1 {
		goto C
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = x
a:
	m.G0 = b + 256
	return
l:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= bk {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Fn1984(m, l0, c8, L, c9, da)
	a = m.M
	goto b
m:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if cw != 0 {
		goto E
	}
	Fn2523(m, b+128, l1, l2, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = *(*int32)(unsafe.Add(a, uint32(b)+140))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aD == -1 {
		goto F
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	goto a
G:
	Fn193(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn193(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cp != 2 {
		goto I
	}
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cq)
I:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if cr == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cs != 1 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
J:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn754(m, b+128, ct, t)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cu != 1 {
		goto K
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	Fn2039(m, l0, b+32, t)
	a = m.M
L:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
e:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = m.T0[cn].(func(*base.Module, int32) int32)(m, cm)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ax))) = co
	if E == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
M:
	q = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = m.Env.PySet_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto N
	}
	A = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if A == 0 {
		goto O
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[12])))
	if bW == 2 {
		goto P
	}
	Fn187(m, b+255)
	a = m.M
P:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[13])))
	if bV == bY {
		goto H
	}
	B = b + 176
	ak = 0
	bZ = m.G0
	al = 48
	d = bZ - al
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b0)
	Fn3039(m, d+36, d+47)
	a = m.M
	do = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = dr
	m.G0 = d + al
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dA = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dH
	ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ca
j:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[0])))
	if 0 < cl {
		goto Q
	}
	Fn224(m, s)
	a = m.M
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	Fn1980(m, b+128, x, b+24, b+28, b+12)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dj != 1 {
		goto R
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bo
	dk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bn
	dl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bm
	dm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bl
	dn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dn
	bS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bS
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
B:
	N = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = de
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if bL != 2 {
		goto S
	}
	y = N + 503068
T:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	V = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= V {
		W = O
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = V + 1
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	W = bO
U:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bP
	bQ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ + 296
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1874(m, b+128, bR+8, l2, l3)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if X == -1 {
		goto M
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto e
S:
	bM = m.G1
	bN = Fn272(m, bM+503064, b+128)
	a = m.M
	y = bN
	goto T
R:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	L = bT
	goto l
Q:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
V:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	Fn398(m, b+12)
	a = m.M
	Fn1962(m, b+32)
	a = m.M
	L = Q
	goto l
W:
	P = m.G1
	dI = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dI
	cb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if cb != 2 {
		goto X
	}
	aq = P + 501484
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	cf = m.Env.PyObject_GenericSetAttr(m, Q, ce, g)
	a = m.M
	if cf != -1 {
		goto Z
	}
	Fn286(m, b+128)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dJ != 1 {
		goto aa
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dV
	cg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cg
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto j
N:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	b2 = m.Env.PySet_Add(m, g, b1)
	a = m.M
	if -1 < b2 {
		goto W
	}
	C = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if C == 0 {
		goto ad
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[12])))
	if b5 == 2 {
		goto ae
	}
	Fn187(m, b+255)
	a = m.M
ae:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[13])))
	if b4 == b7 {
		goto G
	}
	D = b + 136
	am = 0
	b8 = m.G0
	an = 48
	e = b8 - an
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(am)
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b9)
	Fn3039(m, e+36, e+47)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = dv
	m.G0 = e + an
	dw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(q))) = dz
af:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto g
O:
	Fn189(m, b+176)
	a = m.M
	goto g
ad:
	Fn189(m, b+176)
	a = m.M
	goto af
X:
	cc = m.G1
	cd = Fn272(m, cc+501480, b+128)
	a = m.M
	aq = cd
	goto Y
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	ci = m.Env.PyObject_GenericSetAttr(m, Q, ch, s)
	a = m.M
	if ci != -1 {
		goto V
	}
	Fn286(m, b+128)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dW != 1 {
		goto ag
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d8
	cj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cj
	goto ac
aa:
	Fn189(m, b+96)
	a = m.M
	goto ab
ag:
	Fn189(m, b+64)
	a = m.M
	goto ah
K:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cv
	goto L
f:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = T
	if K == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Fn1984(m, l0, c5, J, c6, c7)
	a = m.M
	goto a
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1992(m, b+128, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cI != 1 {
		goto aj
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bA
	eu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bz
	ev = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = by
	ew = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bx
	ex = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ex
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cJ
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[0])))
	if 0 < cL {
		goto ak
	}
	Fn224(m, k)
	a = m.M
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1992(m, b+128, cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cE != 1 {
		goto al
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bs
	el = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = br
	em = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bq
	en = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bp
	eo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eo
	cF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cF
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
E:
	R = m.G1
	eg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eg
	cx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if cx != 2 {
		goto am
	}
	z = R + 503068
an:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aE {
		aF = S
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = cA
ao:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	cB = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB + 296
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1874(m, b+128, cC+8, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aG == -1 {
		goto ai
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	goto f
am:
	cy = m.G1
	cz = Fn272(m, cy+503064, b+128)
	a = m.M
	z = cz
	goto an
al:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1980(m, b+128, b+8, b+24, b+28, b+12)
	a = m.M
	ep = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if ep != 1 {
		goto ap
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bw
	eq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bv
	er = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bu
	es = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bt
	et = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = et
	cG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cG
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		l = u
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		l = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = u
	goto c
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		J = u
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		J = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = u
	goto h
aj:
	r = b + 216
	v = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = m.Env.PySet_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto aq
	}
	F = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if F == 0 {
		goto ar
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[12])))
	if cO == 2 {
		goto as
	}
	Fn187(m, b+255)
	a = m.M
as:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[13])))
	if cN == cQ {
		goto at
	}
	G = b + 216
	a1 = 0
	cR = m.G0
	a2 = 48
	f = cR - a2
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a1)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cS)
	Fn3039(m, f+36, f+47)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = eB
	m.G0 = f + a2
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eH = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eO
	cV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cV
k:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[0])))
	if 0 < c2 {
		goto au
	}
	Fn224(m, k)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = T
	if I == 0 {
		l = v
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		l = v
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		l = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	l = v
	goto c
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
at:
	Fn193(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
av:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn2194(m, b+128, v, c3, k)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eV != 1 {
		goto aw
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bI
	eW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bH
	eX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bG
	eY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bF
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eZ
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c4
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
ax:
	H = m.G1
	cW = m.G0
	w = cW - 16
	m.G0 = w
	eP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = eP
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(w))) = w + 15
	if cX != 2 {
		goto ay
	}
	a5 = H + 501500
az:
	m.G0 = w + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn2193(m, b+128, v, cZ, c)
	a = m.M
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eQ != 1 {
		goto av
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bE
	eR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bD
	eS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bC
	eT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bB
	eU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eU
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto k
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	cU = m.Env.PySet_Add(m, c, cT)
	a = m.M
	if -1 < cU {
		goto ax
	}
	Fn286(m, b+128)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eC != 1 {
		goto aA
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(r))) = eG
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto i
ar:
	Fn189(m, b+216)
	a = m.M
	goto i
aA:
	Fn189(m, b+216)
	a = m.M
	goto aB
ay:
	cY = Fn272(m, H+501496, w)
	a = m.M
	a5 = cY
	goto az
aw:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	Fn1962(m, b+12)
	a = m.M
	J = v
	goto h
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dN, b, d, bR, dO, bS, bT, a9, w, bU, bV, am, ba, x, bW, bX int32
	var an, bY, bZ, b0, aE, dP, dQ, dR, b1, b2, b3, dS, b4, dT, b5, j int32
	var bb, bc, b6, ao, b7, b8, bd, I, y, p, k, l, n, dU, f, J int32
	var be, aa, c, dV, dW, dX, dY, dZ, d0, b9, ca, aF, d1, cb, cc, aG int32
	var bf, cd, aH, z, ap, d2, aq, ce, d3, d4, bg, aI, d5, N, bh, cf int32
	var d6, cg, bi, d7, d8, d9, ea, eb, bj, ar, ch, ci, bk, bl, ec, O int32
	var bm, cj, ed, ck, bn, ee, ef, eg, eh, ei, bo, aJ, cl, cm, ej, aK int32
	var ek, P, bp, cn, el, co, bq, em, en, eo, ep, eq, aL, cp, as, cq int32
	var er, es, et, eu, ev, ew, br, bs, bt, bu, bv, h, i, e, bw, g int32
	var cr, q, cs, ct, ex, ey, cu, cv, aM, cw, cx, aN, cy, cz, cA, cB int32
	var Q, at, ez, eA, eB, eC, eD, cC, eE, eF, bx, aO, eG, aP, cD, eH int32
	var G, cE, cF, cG, A, aQ, cH, cI, aR, cJ, cK, R, by, cL, eI, au int32
	var eJ, aS, eK, S, bz, cM, bA, cN, eL, cO, bB, bC, eM, eN, eO, eP int32
	var eQ, eR, bD, bE, cP, bF, bG, cQ, cR, cS, cT, bH, eS, T, bI, cU int32
	var eT, cV, bJ, eU, eV, eW, eX, eY, cW, aT, cX, aU, cY, cZ, c0, bK int32
	var c1, c2, c3, aV, eZ, av, aw, ax, ay, e0, e1, c4, c5, U, V, W int32
	var X, Y, e2, e3, c6, c7, B, C, D, E, F, aW, c8, c9, aX, da int32
	var db, r, s, t, u, v, aY, dc, dd, aZ, de, df, a0, a1, a2, a3 int32
	var a4, e4, ab, K, Z, L, bL, dg, dh, e5, di, dj, dk, dl, bM, e6 int32
	var e7, e8, e9, fa, dm, fb, a5, a6, dn, fc, H, do, dp, dq, a7, fd int32
	var fe, ff, fg, fh, a8, dr, fi, ds, o, fj, fk, fl, fm, fn, fo, fp int32
	var fq, bN, bO, bP, dt, du, fr, ac, ad, ae, af, ag, bQ, dv, dw, az int32
	var aA, aB, aC, aD, dx, dy, ah, ai, aj, ak, al, fs, dz, dA int32
	var ft, dB, dC, dD, dE, dF, fu, dG, dH, dI, dJ, dK, dL, dM, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj int64
	dN = m.G0
	b = dN - 528
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bS == 2 {
		goto M
	}
	bT = bS
N:
	if bT&1 != 0 {
		goto O
	}
	if bR != 1 {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a9 {
		aE = a9
		goto q
	}
	bZ = a9
Q:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	aE = b0
q:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if dP != 2 {
		goto R
	}
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dQ)
R:
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
S:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		goto T
	}
	bb = b + 356
	bc = 8
	b6 = dR + bc
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	Fn2529(m, b+40, b+448)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	dL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	fv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	fw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fA
	b8 = b + 324
	bd = b + 124
	I = b + 504
	y = b1
	p = b2
	k = bc
	l = ao
	n = ao
a:
	Fn2529(m, b+448, b+144)
	a = m.M
	fB = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	fC = *(*int64)(unsafe.Add(a, uint32(bd)))
	fD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fD
	dU = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fE
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dU
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fH
	if be == -2 {
		ab = y
		K = p
		Z = k
		L = l
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dV
	fI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fJ
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX + 1
	if be == -1 {
		goto U
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY
	fK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fL
	ac = be
	ad = J
	ae = f
	af = c
	ag = aa
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dv {
		goto r
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dw
	if dw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
r:
	Fn2530(m, b+104)
	a = m.M
	az = ac
	aA = ad
	aB = ae
	aC = af
	aD = ag
s:
	Fn1266(m, b+28)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		ah = az
		ai = aA
		aj = aB
		ak = aC
		al = aD
		goto g
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		ah = az
		ai = aA
		aj = aB
		ak = aC
		al = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ah = az
	ai = aA
	aj = aB
	ak = aC
	al = aD
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	gi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gj
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fs
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	m.G0 = b + 528
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto n
V:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if bR != 1 {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba < 1073741824 {
		bZ = ba
		goto Q
	}
	aE = ba
	goto q
M:
	bT = dO
	goto N
P:
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto W
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	bV = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	ft = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ft
	am = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dB
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = bV
	bY = w
	goto t
X:
	x = m.Env.Malloc(m, int32(72))
	a = m.M
	if x == 0 {
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	bX = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	fu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fu
	an = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = bX
	bY = x
	goto t
c:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
u:
	Fn2530(m, b+104)
	a = m.M
	if L == 0 {
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto v
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ah = 0
	ai = e5
	aj = K
	ak = Z
	al = L
	goto g
T:
	e4 = m.G1
	Fn167(m, e4+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn1874(m, b+208, b1+bc, b+192, l3)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	switch b9 + 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	case 3:
		goto ad
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fZ
	es = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = es
	et = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+212))
	r = b9
	s = ew
	t = et
	u = ev
	v = eu
b:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto ae
	}
	if 1073741823 < aY {
		goto h
	}
	dc = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc == 0 {
		goto w
	}
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto af
	}
	if 1073741823 < aZ {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
	de = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
ag:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = r
	ad = s
	ae = t
	af = u
	ag = v
	goto f
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = a0
	p = a1
	k = a2
	l = a3
	n = a4
	goto a
d:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto ah
	}
	if 1073741823 < aW {
		goto j
	}
	c8 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 == 0 {
		goto x
	}
j:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto ai
	}
	if 1073741823 < aX {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	da = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	if da != 0 {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	goto i
y:
	cr = 0
	q = base.B2i32(dZ != cr) & base.B2i32(d0 == -2)
	if q != 0 {
		goto aj
	}
	cs = cr
ak:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cs)
	if b2&1 != 0 {
		goto al
	}
	Fn1874(m, b+264, b6, b+200, l3)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ct == -1 {
		Q = bw
		goto z
	}
	R = ct
	by = bw
am:
	switch R {
	case 0:
		goto an
	default:
	case 2:
		goto ao
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f8
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eZ
	av = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == 0 {
		r = R
		s = ay
		t = av
		u = ax
		v = aw
		goto b
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[0])))
	if 0 < e1 {
		goto ap
	}
	Fn224(m, g)
	a = m.M
	r = R
	s = ay
	t = av
	u = ax
	v = aw
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bv
	Fn1885(m, b+248)
	a = m.M
	h = br
	i = bs
	e = bt
	bw = bu
	g = 0
	goto y
aq:
	br = ap
	bs = bf
	bt = cd
	bu = aH
	bv = z + 72
	goto o
ar:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn1259(m, b+208)
	a = m.M
	B = y
	C = p
	D = k
	E = l
	F = n
	goto d
ab:
	er = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h = p
	i = k
	e = l
	bw = n
	g = er
	goto y
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	cb = ca * 72
	cc = aF + cb
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cc
	if ca == 0 {
		br = p
		bs = k
		bt = l
		bu = n
		bv = aF
		goto o
	}
	aG = 0
	bf = k
	cd = l
	aH = n
au:
	z = aF + aG
	ap = *(*int32)(unsafe.Add(a, uint32(z+56)))
	if ap == -2 {
		goto aq
	}
	fM = *(*int64)(unsafe.Add(a, uint32(z+60)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = fM
	d2 = *(*int32)(unsafe.Add(a, uint32(z+68)))
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ap
	fN = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fT
	aq = m.Env.Malloc(m, int32(5))
	a = m.M
	if aq == 0 {
		goto at
	}
	ce = m.G1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(aq)+4)) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d4
	if ap == -1 {
		goto av
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bg != ap {
		goto A
	}
	aI = b + 320
	d5 = m.G0
	N = d5 - 16
	m.G0 = N
	bh = 4
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cg = cf << 1
	if uint32(bh) < uint32(cg) {
		goto aw
	}
	bi = bh
ax:
	Fn259(m, N+bh, cf, d6, bi, 8, 16)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if d7 != 1 {
		goto ay
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, d8, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	br = cm
	bs = aL
	bt = as
	bu = as
	bv = cc
	goto o
B:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	base.MemoryCopy(m, b+448, b+264, int32(72))
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aA:
	Fn2520(m, b+376, J, c)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bk == -1 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bl != bk {
		goto C
	}
	ec = m.G0
	O = ec - 16
	m.G0 = O
	bm = 4
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	ed = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ck = cj << 1
	if uint32(bm) < uint32(ck) {
		goto aC
	}
	bn = bm
aD:
	Fn259(m, O+bm, cj, ed, bn, 8, 16)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ee != 1 {
		goto aE
	}
	ef = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, ef, eg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ar = m.Env.Malloc(m, int32(48))
	a = m.M
	if ar == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(ar))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 3
	ch = 1
	goto B
A:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bj = eb + bg<<4
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(bj))) = 21474836480
	ch = bg + 1
	goto B
aw:
	bi = cg
	goto ax
ay:
	ea = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ea
	m.G0 = N + 16
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cl
	base.MemoryCopy(m, b+376, b+448, int32(72))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aH != ej {
		aL = bf
		goto E
	}
	aK = b + 28
	ek = m.G0
	P = ek - 16
	m.G0 = P
	bp = 4
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	el = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	co = cn << 1
	if uint32(bp) < uint32(co) {
		goto aF
	}
	bq = bp
aG:
	Fn259(m, P+bp, cn, el, bq, 8, 72)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if em != 1 {
		goto aH
	}
	en = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, en, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aJ = m.Env.Malloc(m, int32(48))
	a = m.M
	if aJ == 0 {
		goto ar
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	cl = 1
	cm = bk
	goto D
C:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+508))
	bo = ei + bl<<4
	fU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(bo))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = fV
	cl = bl + 1
	cm = bo
	goto D
aC:
	bn = ck
	goto aD
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = eh
	m.G0 = O + 16
	goto C
E:
	cp = 72
	base.MemoryCopy(m, aL+n*72+aG, b+376, cp)
	as = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	cq = aG + cp
	if cb != cq {
		aG = cq
		bf = aL
		cd = as
		aH = as
		goto au
	}
	goto az
aI:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = eq
	goto E
aF:
	bq = co
	goto aG
aH:
	ep = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ep
	m.G0 = P + 16
	goto aI
aj:
	cs = b7
	goto ak
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == 0 {
		goto aJ
	}
	Fn544(m, b+448, j, g, at)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if ez == 0 {
		goto aK
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f1
	eA = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(b)+464))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cC = 1
	r = cC
	s = cC
	t = eB
	u = eD
	v = eC
	goto b
al:
	if e == 0 {
		goto aL
	}
	if g == 0 {
		goto k
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[0])))
	if 0 < ey {
		goto aM
	}
	Fn224(m, g)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto aN
	}
	if 1073741823 < aM {
		goto l
	}
	cw = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw == 0 {
		goto F
	}
l:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto aO
	}
	if 1073741823 < aN {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
	cy = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
aP:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = q
	K = h
	Z = i
	L = e
	goto c
aL:
	Fn1874(m, b+264, b6, b+200, l3)
	a = m.M
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cB != -1 {
		R = cB
		by = cA
		goto am
	}
	Q = cA
	goto z
aM:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
F:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto l
aN:
	if 1073741823 < aM {
		goto l
	}
	cx = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto l
	}
	goto F
aO:
	if 1073741823 < aN {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
	cz = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
	goto aP
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto aQ
	}
	if 1073741823 < aQ {
		goto m
	}
	cH = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH == 0 {
		goto G
	}
m:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto aR
	}
	if 1073741823 < aR {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	cJ = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	a0 = A
	a1 = h
	a2 = i
	a3 = e
	a4 = Q
	goto i
aK:
	if dS == 0 {
		A = q
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(eG) <= uint32(b3) {
		A = q
		goto e
	}
	aP = m.Env.Malloc(m, int32(11))
	a = m.M
	if aP == 0 {
		goto aS
	}
	cD = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(aP)+7)) = eH
	f2 = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(aP))) = f2
	G = m.Env.Malloc(m, int32(72))
	a = m.M
	if G == 0 {
		goto aT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
aU:
	cF = -1
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = cF
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = b3
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = 11
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 11
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	cG = 1
	r = 0
	s = cG
	t = h
	u = G
	v = cG
	goto b
aJ:
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[0])))
	if !(0 < eF) {
		Fn224(m, at)
		a = m.M
		A = q
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		A = bx
		goto e
	}
	aO = bx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = aO
	if aO != 0 {
		A = aO
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	A = aO
	goto e
aT:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto m
aQ:
	if 1073741823 < aQ {
		goto m
	}
	cI = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto m
	}
	goto G
aR:
	if 1073741823 < aR {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	cK = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	a0 = A
	a1 = h
	a2 = i
	a3 = e
	a4 = Q
	goto i
p:
	if g == 0 {
		B = U
		C = V
		D = W
		E = X
		F = Y
		goto d
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[0])))
	if 0 < e3 {
		goto aV
	}
	Fn224(m, g)
	a = m.M
	B = U
	C = V
	D = W
	E = X
	F = Y
	goto d
ao:
	Fn1259(m, b+264)
	a = m.M
	U = q
	V = h
	W = i
	X = e
	Y = by
	goto p
aW:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if q != 0 {
		goto aX
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+268))
	au = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(au) <= uint32(eJ-e) {
		goto aY
	}
	aS = b + 28
	eK = m.G0
	S = eK - 16
	m.G0 = S
	bz = au + e
	if uint32(au) <= uint32(bz) {
		goto aZ
	}
	cM = 0
	Fn257(m, cM, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn1266(m, b+264|4)
	a = m.M
	U = q
	V = h
	W = i
	X = e
	Y = by
	goto p
H:
	if eI == 0 {
		goto a0
	}
	m.Env.Free(m, cL)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	U = c1
	V = c2
	W = c3
	X = aV
	Y = aV
	goto p
I:
	cP = 72
	bF = cL
	bG = bD + bE*cP
	cQ = au * cP
	cR = bE
a1:
	base.MemoryCopy(m, b+448, bF, int32(72))
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
a2:
	Fn2520(m, b+376, J, c)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if cT == -1 {
		goto a3
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bH != cT {
		goto J
	}
	eS = m.G0
	T = eS - 16
	m.G0 = T
	bI = 4
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	eT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cV = cU << 1
	if uint32(bI) < uint32(cV) {
		goto a4
	}
	bJ = bI
a5:
	Fn259(m, T+bI, cU, eT, bJ, 8, 16)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eU != 1 {
		goto a6
	}
	eV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if au == 0 {
		c1 = q
		c2 = h
		c3 = i
		aV = e
		goto H
	}
	bD = i
	bE = e
	goto I
a7:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = eQ
	bE = eR
	goto I
aZ:
	bA = 4
	cN = *(*int32)(unsafe.Add(a, uint32(aS)))
	eL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cO = cN << 1
	if uint32(bz) < uint32(cO) {
		goto a8
	}
	bB = bz
a9:
	if uint32(bB) < uint32(bA) {
		goto ba
	}
	bC = bB
bb:
	Fn259(m, S+bA, cN, eL, bC, 8, 72)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if eM != 1 {
		goto bc
	}
	eN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, eN, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bB = cO
	goto a9
ba:
	bC = bA
	goto bb
bc:
	eP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bC
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = eP
	m.G0 = S + 16
	goto a7
bd:
	c1 = cZ
	c2 = bK
	c3 = bD
	aV = c0
	goto H
K:
	aU = 72
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cX
	cY = b + 376
	base.MemoryCopy(m, cY, b+448, aU)
	base.MemoryCopy(m, bG, cY, aU)
	cZ = bG + aU
	c0 = cR + 1
	bK = cQ + -72
	if bK != 0 {
		bF = bF + aU
		bG = cZ
		cQ = bK
		cR = c0
		goto a1
	}
	goto bd
a3:
	aT = m.Env.Malloc(m, int32(48))
	a = m.M
	if aT == 0 {
		goto aW
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(aT))) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	cX = 1
	goto K
J:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+508))
	cW = eY + bH<<4
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(cW))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = f4
	cX = bH + 1
	goto K
a4:
	bJ = cV
	goto a5
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = eX
	m.G0 = T + 16
	goto J
ap:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		r = R
		s = ay
		t = av
		u = ax
		v = aw
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		r = R
		s = ay
		t = av
		u = ax
		v = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = R
	s = ay
	t = av
	u = ax
	v = aw
	goto b
aV:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		B = U
		C = V
		D = W
		E = X
		F = Y
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		B = U
		C = V
		D = W
		E = X
		F = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = U
	C = V
	D = W
	E = X
	F = Y
	goto d
x:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
ah:
	if 1073741823 < aW {
		goto j
	}
	c9 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	if c9 != 0 {
		goto j
	}
	goto x
ai:
	if 1073741823 < aX {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	db = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	goto i
w:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
ae:
	if 1073741823 < aY {
		goto h
	}
	dd = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto h
	}
	goto w
af:
	if 1073741823 < aZ {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
	df = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
	goto ag
aa:
	if dT == 0 {
		goto be
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(dk) < uint32(b4) {
		goto bf
	}
be:
	dl = 11
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM + 42012
	e6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 527
	if e6 != 2 {
		goto bg
	}
	e7 = m.G1
	dm = e7 + 604400
bh:
	fb = *(*int32)(unsafe.Add(a, uint32(dm)))
	a5 = m.Env.PyObject_CallOneArg(m, fb, j)
	a = m.M
	if a5 == 0 {
		goto bi
	}
	bN = K
	bO = Z
	bP = L
bj:
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dt {
		goto L
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = du
	if du != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if a5 != 0 {
		goto bk
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fr
	gg = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gh
	Fn1266(m, b+28)
	a = m.M
	ah = 1
	ai = a5
	aj = bN
	ak = bO
	al = bP
	goto g
bl:
	Fn193(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gf
	fn = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(b)+464))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+460))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+456))
	az = 1
	aA = ab
	aB = fo
	aC = fq
	aD = fp
	goto s
bi:
	a7 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if a7 == 0 {
		goto bp
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[12])))
	if ff == 2 {
		goto bq
	}
	Fn187(m, b+527)
	a = m.M
bq:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[13])))
	if fe == fh {
		goto bl
	}
	a8 = b + 344
	dr = 0
	fi = m.G0
	ds = 48
	o = fi - ds
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(dr)
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(fj)
	Fn3039(m, o+36, o+47)
	a = m.M
	ga = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(a8))) = gd
	m.G0 = o + ds
br:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+348))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+344))
	bN = fk
	bO = fm
	bP = fl
	goto bj
bf:
	a6 = m.Env.Malloc(m, int32(11))
	a = m.M
	if a6 == 0 {
		goto bn
	}
	dn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(a6)+7)) = fc
	f9 = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(a6))) = f9
	H = m.Env.Malloc(m, int32(72))
	a = m.M
	if H == 0 {
		goto bm
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = do + 1
bs:
	dp = -1
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = dp
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = dk
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = b4
	*(*int64)(unsafe.Add(a, uint32(H)+28)) = 11
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 49392123929
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = dp
	dq = 1
	az = 0
	aA = dq
	aB = K
	aC = H
	aD = dq
	goto s
bg:
	e8 = m.G1
	Fn446(m, b+448, e8+604396, b+376)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if e9 != 0 {
		goto bo
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+452))
	dm = fa
	goto bh
bp:
	Fn189(m, b+344)
	a = m.M
	goto br
bk:
	Fn1266(m, b+28)
	a = m.M
	ah = -1
	ai = a5
	aj = bN
	ak = bO
	al = bP
	goto g
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dM, b, d, bR, dN, bS, bT, a9, w, bU, bV, am, ba, x, bW, bX int32
	var an, bY, bZ, b0, aE, dO, dP, dQ, b1, b2, b3, dR, b4, dS, b5, j int32
	var bb, bc, b6, ao, b7, b8, bd, I, y, p, k, l, n, dT, f, J int32
	var be, aa, c, dU, dV, dW, dX, dY, dZ, b9, ca, aF, d0, cb, cc, aG int32
	var bf, cd, aH, z, ap, d1, aq, ce, d2, d3, bg, aI, d4, N, bh, cf int32
	var d5, cg, bi, d6, d7, d8, d9, ea, bj, ar, ch, ci, bk, bl, eb, O int32
	var bm, cj, ec, ck, bn, ed, ee, ef, eg, eh, bo, aJ, cl, cm, ei, aK int32
	var ej, P, bp, cn, ek, co, bq, el, em, en, eo, ep, aL, cp, as, cq int32
	var eq, er, es, et, eu, ev, br, bs, bt, bu, bv, h, i, e, bw, g int32
	var cr, q, cs, ct, ew, ex, cu, cv, aM, cw, cx, aN, cy, cz, cA, cB int32
	var Q, at, ey, ez, eA, eB, eC, cC, eD, eE, bx, aO, eF, aP, cD, eG int32
	var eH, G, cE, cF, cG, A, aQ, cH, cI, aR, cJ, cK, R, by, cL, eI int32
	var au, eJ, aS, eK, S, bz, cM, bA, cN, eL, cO, bB, bC, eM, eN, eO int32
	var eP, eQ, eR, bD, bE, cP, bF, bG, cQ, cR, cS, cT, bH, eS, T, bI int32
	var cU, eT, cV, bJ, eU, eV, eW, eX, eY, cW, aT, cX, aU, cY, cZ, c0 int32
	var bK, c1, c2, c3, aV, eZ, av, aw, ax, ay, e0, e1, c4, c5, U, V int32
	var W, X, Y, e2, e3, c6, c7, B, C, D, E, F, aW, c8, c9, aX int32
	var da, db, r, s, t, u, v, aY, dc, dd, aZ, de, df, a0, a1, a2 int32
	var a3, a4, e4, ab, K, Z, L, bL, dg, dh, e5, di, dj, dk, bM, e6 int32
	var e7, e8, e9, fa, dl, fb, a5, a6, dm, fc, fd, H, dn, do, dp, a7 int32
	var fe, ff, fg, fh, fi, a8, dq, fj, dr, o, fk, fl, fm, fn, fo, fp int32
	var fq, fr, bN, bO, bP, ds, dt, fs, ac, ad, ae, af, ag, bQ, du, dv int32
	var az, aA, aB, aC, aD, dw, dx, ah, ai, aj, ak, al, ft, dy, dz int32
	var fu, dA, dB, dC, dD, dE, fv, dF, dG, dH, dI, dJ, dK, dL, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	dM = m.G0
	b = dM - 528
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bS == 2 {
		goto M
	}
	bT = bS
N:
	if bT&1 != 0 {
		goto O
	}
	if bR != 1 {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a9 {
		aE = a9
		goto q
	}
	bZ = a9
Q:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	aE = b0
q:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if dO != 2 {
		goto R
	}
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dP)
R:
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
S:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		goto T
	}
	bb = b + 356
	bc = 8
	b6 = dQ + bc
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d
	Fn2529(m, b+40, b+448)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	dK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	fw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dL
	fx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fB
	b8 = b + 324
	bd = b + 124
	I = b + 504
	y = b1
	p = b2
	k = bc
	l = ao
	n = ao
a:
	Fn2529(m, b+448, b+144)
	a = m.M
	fC = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	fD = *(*int64)(unsafe.Add(a, uint32(bd)))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fE
	dT = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	fF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fF
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dT
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fH
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fI
	if be == -2 {
		ab = y
		K = p
		Z = k
		L = l
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dU
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fK
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW + 1
	if be == -1 {
		goto U
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dX
	fL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fM
	ac = be
	ad = J
	ae = f
	af = c
	ag = aa
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	du = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < du {
		goto r
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dv
	if dv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
r:
	Fn2530(m, b+104)
	a = m.M
	az = ac
	aA = ad
	aB = ae
	aC = af
	aD = ag
s:
	Fn1266(m, b+28)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		ah = az
		ai = aA
		aj = aB
		ak = aC
		al = aD
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		ah = az
		ai = aA
		aj = aB
		ak = aC
		al = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ah = az
	ai = aA
	aj = aB
	ak = aC
	al = aD
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	gh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gi
	ft = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ft
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	m.G0 = b + 528
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto n
V:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if bR != 1 {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba < 1073741824 {
		bZ = ba
		goto Q
	}
	aE = ba
	goto q
M:
	bT = dN
	goto N
P:
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto W
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	bV = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	fu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fu
	am = m.G1
	dA = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dA
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = bV
	bY = w
	goto t
X:
	x = m.Env.Malloc(m, int32(72))
	a = m.M
	if x == 0 {
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	bX = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	fv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fv
	an = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dF
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = bX
	bY = x
	goto t
c:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
u:
	Fn2530(m, b+104)
	a = m.M
	if L == 0 {
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto v
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ah = 0
	ai = e5
	aj = K
	ak = Z
	al = L
	goto g
T:
	e4 = m.G1
	Fn167(m, e4+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn1874(m, b+208, b1+bc, b+192, l3)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	switch b9 + 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	case 3:
		goto ad
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f0
	er = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er
	es = *(*int32)(unsafe.Add(a, uint32(b)+224))
	et = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+212))
	r = b9
	s = ev
	t = es
	u = eu
	v = et
b:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto ae
	}
	if 1073741823 < aY {
		goto h
	}
	dc = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc == 0 {
		goto w
	}
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto af
	}
	if 1073741823 < aZ {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
	de = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
ag:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = r
	ad = s
	ae = t
	af = u
	ag = v
	goto f
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = a0
	p = a1
	k = a2
	l = a3
	n = a4
	goto a
d:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto ah
	}
	if 1073741823 < aW {
		goto j
	}
	c8 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 == 0 {
		goto x
	}
j:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto ai
	}
	if 1073741823 < aX {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	da = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	if da != 0 {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	goto i
y:
	cr = 0
	q = base.B2i32(dY != cr) & base.B2i32(dZ == -2)
	if q != 0 {
		goto aj
	}
	cs = cr
ak:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cs)
	if b2&1 != 0 {
		goto al
	}
	Fn1874(m, b+264, b6, b+200, l3)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ct == -1 {
		Q = bw
		goto z
	}
	R = ct
	by = bw
am:
	switch R {
	case 0:
		goto an
	default:
	case 2:
		goto ao
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f8
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eZ
	av = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == 0 {
		r = R
		s = ay
		t = av
		u = ax
		v = aw
		goto b
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[0])))
	if 0 < e1 {
		goto ap
	}
	Fn224(m, g)
	a = m.M
	r = R
	s = ay
	t = av
	u = ax
	v = aw
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bv
	Fn1885(m, b+248)
	a = m.M
	h = br
	i = bs
	e = bt
	bw = bu
	g = 0
	goto y
aq:
	br = ap
	bs = bf
	bt = cd
	bu = aH
	bv = z + 72
	goto o
ar:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn1259(m, b+208)
	a = m.M
	B = y
	C = p
	D = k
	E = l
	F = n
	goto d
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h = p
	i = k
	e = l
	bw = n
	g = eq
	goto y
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	cb = ca * 72
	cc = aF + cb
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cc
	if ca == 0 {
		br = p
		bs = k
		bt = l
		bu = n
		bv = aF
		goto o
	}
	aG = 0
	bf = k
	cd = l
	aH = n
au:
	z = aF + aG
	ap = *(*int32)(unsafe.Add(a, uint32(z+56)))
	if ap == -2 {
		goto aq
	}
	fN = *(*int64)(unsafe.Add(a, uint32(z+60)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = fN
	d1 = *(*int32)(unsafe.Add(a, uint32(z+68)))
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ap
	fO = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fU
	aq = m.Env.Malloc(m, int32(5))
	a = m.M
	if aq == 0 {
		goto at
	}
	ce = m.G1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(aq)+4)) = uint8(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d3
	if ap == -1 {
		goto av
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bg != ap {
		goto A
	}
	aI = b + 320
	d4 = m.G0
	N = d4 - 16
	m.G0 = N
	bh = 4
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cg = cf << 1
	if uint32(bh) < uint32(cg) {
		goto aw
	}
	bi = bh
ax:
	Fn259(m, N+bh, cf, d5, bi, 8, 16)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if d6 != 1 {
		goto ay
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, d7, d8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	br = cm
	bs = aL
	bt = as
	bu = as
	bv = cc
	goto o
B:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	base.MemoryCopy(m, b+448, b+264, int32(72))
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aA:
	Fn2520(m, b+376, J, c)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bk == -1 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bl != bk {
		goto C
	}
	eb = m.G0
	O = eb - 16
	m.G0 = O
	bm = 4
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	ec = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ck = cj << 1
	if uint32(bm) < uint32(ck) {
		goto aC
	}
	bn = bm
aD:
	Fn259(m, O+bm, cj, ec, bn, 8, 16)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ed != 1 {
		goto aE
	}
	ee = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ar = m.Env.Malloc(m, int32(48))
	a = m.M
	if ar == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(ar))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 3
	ch = 1
	goto B
A:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bj = ea + bg<<4
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(bj))) = 21474836480
	ch = bg + 1
	goto B
aw:
	bi = cg
	goto ax
ay:
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = d9
	m.G0 = N + 16
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cl
	base.MemoryCopy(m, b+376, b+448, int32(72))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aH != ei {
		aL = bf
		goto E
	}
	aK = b + 28
	ej = m.G0
	P = ej - 16
	m.G0 = P
	bp = 4
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	ek = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	co = cn << 1
	if uint32(bp) < uint32(co) {
		goto aF
	}
	bq = bp
aG:
	Fn259(m, P+bp, cn, ek, bq, 8, 72)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if el != 1 {
		goto aH
	}
	em = *(*int32)(unsafe.Add(a, uint32(P)+8))
	en = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aJ = m.Env.Malloc(m, int32(48))
	a = m.M
	if aJ == 0 {
		goto ar
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	cl = 1
	cm = bk
	goto D
C:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+508))
	bo = eh + bl<<4
	fV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(bo))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = fW
	cl = bl + 1
	cm = bo
	goto D
aC:
	bn = ck
	goto aD
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = eg
	m.G0 = O + 16
	goto C
E:
	cp = 72
	base.MemoryCopy(m, aL+n*72+aG, b+376, cp)
	as = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	cq = aG + cp
	if cb != cq {
		aG = cq
		bf = aL
		cd = as
		aH = as
		goto au
	}
	goto az
aI:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = ep
	goto E
aF:
	bq = co
	goto aG
aH:
	eo = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = eo
	m.G0 = P + 16
	goto aI
aj:
	cs = b7
	goto ak
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == 0 {
		goto aJ
	}
	Fn544(m, b+448, j, g, at)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if ey == 0 {
		goto aK
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f2
	ez = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(b)+464))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cC = 1
	r = cC
	s = cC
	t = eA
	u = eC
	v = eB
	goto b
al:
	if e == 0 {
		goto aL
	}
	if g == 0 {
		goto k
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[0])))
	if 0 < ex {
		goto aM
	}
	Fn224(m, g)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto aN
	}
	if 1073741823 < aM {
		goto l
	}
	cw = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw == 0 {
		goto F
	}
l:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto aO
	}
	if 1073741823 < aN {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
	cy = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
aP:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = q
	K = h
	Z = i
	L = e
	goto c
aL:
	Fn1874(m, b+264, b6, b+200, l3)
	a = m.M
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cB != -1 {
		R = cB
		by = cA
		goto am
	}
	Q = cA
	goto z
aM:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
F:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto l
aN:
	if 1073741823 < aM {
		goto l
	}
	cx = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto l
	}
	goto F
aO:
	if 1073741823 < aN {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
	cz = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		ab = q
		K = h
		Z = i
		L = e
		goto c
	}
	goto aP
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != 0 {
		goto aQ
	}
	if 1073741823 < aQ {
		goto m
	}
	cH = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH == 0 {
		goto G
	}
m:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto aR
	}
	if 1073741823 < aR {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	cJ = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	a0 = A
	a1 = h
	a2 = i
	a3 = e
	a4 = Q
	goto i
aK:
	if dR == 0 {
		A = q
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(eF) <= uint32(b3) {
		A = q
		goto e
	}
	aP = m.Env.Malloc(m, int32(7))
	a = m.M
	if aP == 0 {
		goto aS
	}
	cD = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(aP)+3)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(aP))) = eH
	G = m.Env.Malloc(m, int32(72))
	a = m.M
	if G == 0 {
		goto aT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
aU:
	cF = -1
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = cF
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = b3
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 7
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	cG = 1
	r = 0
	s = cG
	t = h
	u = G
	v = cG
	goto b
aJ:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[0])))
	if !(0 < eE) {
		Fn224(m, at)
		a = m.M
		A = q
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		A = bx
		goto e
	}
	aO = bx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = aO
	if aO != 0 {
		A = aO
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	A = aO
	goto e
aT:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto m
aQ:
	if 1073741823 < aQ {
		goto m
	}
	cI = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto m
	}
	goto G
aR:
	if 1073741823 < aR {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	cK = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		y = A
		p = h
		k = i
		l = e
		n = Q
		goto a
	}
	a0 = A
	a1 = h
	a2 = i
	a3 = e
	a4 = Q
	goto i
p:
	if g == 0 {
		B = U
		C = V
		D = W
		E = X
		F = Y
		goto d
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[0])))
	if 0 < e3 {
		goto aV
	}
	Fn224(m, g)
	a = m.M
	B = U
	C = V
	D = W
	E = X
	F = Y
	goto d
ao:
	Fn1259(m, b+264)
	a = m.M
	U = q
	V = h
	W = i
	X = e
	Y = by
	goto p
aW:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if q != 0 {
		goto aX
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+268))
	au = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(au) <= uint32(eJ-e) {
		goto aY
	}
	aS = b + 28
	eK = m.G0
	S = eK - 16
	m.G0 = S
	bz = au + e
	if uint32(au) <= uint32(bz) {
		goto aZ
	}
	cM = 0
	Fn257(m, cM, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn1266(m, b+264|4)
	a = m.M
	U = q
	V = h
	W = i
	X = e
	Y = by
	goto p
H:
	if eI == 0 {
		goto a0
	}
	m.Env.Free(m, cL)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	U = c1
	V = c2
	W = c3
	X = aV
	Y = aV
	goto p
I:
	cP = 72
	bF = cL
	bG = bD + bE*cP
	cQ = au * cP
	cR = bE
a1:
	base.MemoryCopy(m, b+448, bF, int32(72))
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
a2:
	Fn2520(m, b+376, J, c)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if cT == -1 {
		goto a3
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bH != cT {
		goto J
	}
	eS = m.G0
	T = eS - 16
	m.G0 = T
	bI = 4
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	eT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cV = cU << 1
	if uint32(bI) < uint32(cV) {
		goto a4
	}
	bJ = bI
a5:
	Fn259(m, T+bI, cU, eT, bJ, 8, 16)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eU != 1 {
		goto a6
	}
	eV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if au == 0 {
		c1 = q
		c2 = h
		c3 = i
		aV = e
		goto H
	}
	bD = i
	bE = e
	goto I
a7:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = eQ
	bE = eR
	goto I
aZ:
	bA = 4
	cN = *(*int32)(unsafe.Add(a, uint32(aS)))
	eL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cO = cN << 1
	if uint32(bz) < uint32(cO) {
		goto a8
	}
	bB = bz
a9:
	if uint32(bB) < uint32(bA) {
		goto ba
	}
	bC = bB
bb:
	Fn259(m, S+bA, cN, eL, bC, 8, 72)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if eM != 1 {
		goto bc
	}
	eN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, eN, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bB = cO
	goto a9
ba:
	bC = bA
	goto bb
bc:
	eP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bC
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = eP
	m.G0 = S + 16
	goto a7
bd:
	c1 = cZ
	c2 = bK
	c3 = bD
	aV = c0
	goto H
K:
	aU = 72
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cX
	cY = b + 376
	base.MemoryCopy(m, cY, b+448, aU)
	base.MemoryCopy(m, bG, cY, aU)
	cZ = bG + aU
	c0 = cR + 1
	bK = cQ + -72
	if bK != 0 {
		bF = bF + aU
		bG = cZ
		cQ = bK
		cR = c0
		goto a1
	}
	goto bd
a3:
	aT = m.Env.Malloc(m, int32(48))
	a = m.M
	if aT == 0 {
		goto aW
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(aT))) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	cX = 1
	goto K
J:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+508))
	cW = eY + bH<<4
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(cW))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = f4
	cX = bH + 1
	goto K
a4:
	bJ = cV
	goto a5
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = eX
	m.G0 = T + 16
	goto J
ap:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		r = R
		s = ay
		t = av
		u = ax
		v = aw
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		r = R
		s = ay
		t = av
		u = ax
		v = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = R
	s = ay
	t = av
	u = ax
	v = aw
	goto b
aV:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		B = U
		C = V
		D = W
		E = X
		F = Y
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		B = U
		C = V
		D = W
		E = X
		F = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = U
	C = V
	D = W
	E = X
	F = Y
	goto d
x:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
ah:
	if 1073741823 < aW {
		goto j
	}
	c9 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	if c9 != 0 {
		goto j
	}
	goto x
ai:
	if 1073741823 < aX {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	db = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		y = B
		p = C
		k = D
		l = E
		n = F
		goto a
	}
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	goto i
w:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
ae:
	if 1073741823 < aY {
		goto h
	}
	dd = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto h
	}
	goto w
af:
	if 1073741823 < aZ {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
	df = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		ac = r
		ad = s
		ae = t
		af = u
		ag = v
		goto f
	}
	goto ag
aa:
	if dS == 0 {
		goto be
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(dk) < uint32(b4) {
		goto bf
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 11
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM + 42036
	e6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 527
	if e6 != 2 {
		goto bg
	}
	e7 = m.G1
	dl = e7 + 604424
bh:
	fb = *(*int32)(unsafe.Add(a, uint32(dl)))
	a5 = m.Env.PyObject_CallOneArg(m, fb, j)
	a = m.M
	if a5 == 0 {
		goto bi
	}
	bN = K
	bO = Z
	bP = L
bj:
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if a5 != 0 {
		goto bk
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs
	gf = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gg
	Fn1266(m, b+28)
	a = m.M
	ah = 1
	ai = a5
	aj = bN
	ak = bO
	al = bP
	goto g
bl:
	Fn193(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	fo = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(b)+464))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+460))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+456))
	az = 1
	aA = ab
	aB = fp
	aC = fr
	aD = fq
	goto s
bi:
	a7 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if a7 == 0 {
		goto bp
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[12])))
	if fg == 2 {
		goto bq
	}
	Fn187(m, b+527)
	a = m.M
bq:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[13])))
	if ff == fi {
		goto bl
	}
	a8 = b + 344
	dq = 0
	fj = m.G0
	dr = 48
	o = fj - dr
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(dq)
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(fk)
	Fn3039(m, o+36, o+47)
	a = m.M
	f9 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(a8))) = gc
	m.G0 = o + dr
br:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+348))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+344))
	bN = fl
	bO = fn
	bP = fm
	goto bj
bf:
	a6 = m.Env.Malloc(m, int32(7))
	a = m.M
	if a6 == 0 {
		goto bn
	}
	dm = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(a6)+3)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = fd
	H = m.Env.Malloc(m, int32(72))
	a = m.M
	if H == 0 {
		goto bm
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
bs:
	do = -1
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = do
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = dk
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = b4
	*(*int64)(unsafe.Add(a, uint32(H)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 32212254745
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	dp = 1
	az = 0
	aA = dp
	aB = K
	aC = H
	aD = dp
	goto s
bg:
	e8 = m.G1
	Fn446(m, b+448, e8+604420, b+376)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if e9 != 0 {
		goto bo
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+452))
	dl = fa
	goto bh
bp:
	Fn189(m, b+344)
	a = m.M
	goto br
bk:
	Fn1266(m, b+28)
	a = m.M
	ah = -1
	ai = a5
	aj = bN
	ak = bO
	al = bP
	goto g
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b2, u, C, aG, aH, aI, aJ, aK, y, aL, aM, aN, D, b, E, aO int32
	var aP, aQ, t, c, z, b3, aR, d, Z, v, aS, aT, aU, b4, aV, aW int32
	var aa, F, ab, G, aX, b5, b6, aY, aZ, ac, H, ad, I, a0, b7, b8 int32
	var a1, f, J, a2, ae, K, A, af, b9, ca, a3, a4, cb, a5, cc, ag int32
	var cd, ce, a6, h, cf, cg, ch, ci, a7, i, cj, ck, cl, cm, a8, j int32
	var cn, co, cp, cq, a9, k, cr, cs, ct, cu, ba, l, cv, cw, cx, cy int32
	var bb, n, cz, cA, ah, L, ai, bc, bd, cB, be, cC, w, bf, bg, bh int32
	var aj, bi, bj, N, bk, ak, al, bl, B, am, O, cD, an, bm, e, g int32
	var P, x, bn, bo, ao, cE, cF, bp, ap, aq, bq, Q, br, o, R, ar int32
	var as, at, S, T, bs, au, av, cG, bt, aw, U, bu, bv, bw, ax, bx int32
	var V, by, W, bz, ay, az, cH, bA, bB, aA, aB, cI, cJ, bC, p, cK int32
	var cL, cM, cN, bD, q, cO, cP, cQ, cR, bE, r, cS, cT, cU, cV, bF int32
	var s, cW, cX, aC, aD, X, bG, bH, aE, bI, bJ, bK, aF, Y, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	_ = cF
	b2 = m.G0
	u = b2 - 336
	m.G0 = u
	bN = 4611686018427387904
	bO = base.I64_extend_i32_u(l1)
	bP = base.I64_div_u_s(bN, bO)
	if uint32(l1) < 4097 {
		goto k
	}
	C = 1
	aG = base.I32_clz(l1|C) ^ 31
	aH = aG - int32(uint32(aG)>>(uint(C)%32))
	y = int32(uint32(int32(int64(C<<(uint(aH)%32))+int64(int32(uint32(l1)>>(uint(aH)%32))))) >> (uint(C) % 32))
l:
	bQ = bP + base.I64_extend_i32_u(base.B2i32(bP*bO != bN))
	aL = l0 + -4
	aM = l0 + 8
	aN = 0
	D = 1
	b = aN
	E = aN
m:
	aO = 0
	aP = base.B2i32(uint32(b) < uint32(l1))
	if aP == aO {
		ak = aO
		al = 1
		goto n
	}
	aQ = b << 2
	t = l0 + aQ
	c = l1 - b
	if uint32(c) < uint32(y) {
		goto c
	}
	if 2 <= uint32(c) {
		goto o
	}
	w = c
a:
	bf = 1
	N = w<<(uint(bf)%32) | bf
d:
	bk = 1
	bX = base.I64_extend_i32_u(b)
	ak = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(N)>>(uint(bk)%32))+b)+bX)*bQ ^ (base.I64_extend_i32_u(b-int32(uint32(D)>>(uint(bk)%32)))+bX)*bQ))
	al = N
n:
	if uint32(E) < 2 {
		bJ = D
		bK = E
		goto e
	}
	bl = b << 2
	B = D
	am = E
p:
	O = am + -1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(u+270+O))))
	if uint32(cD) < uint32(ak) {
		bJ = B
		bK = am
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(u+4+O<<2)))
	bm = 1
	e = int32(uint32(an) >> (uint(bm) % 32))
	g = int32(uint32(B) >> (uint(bm) % 32))
	P = e + g
	if uint32(l3) < uint32(P) {
		goto q
	}
	if (an|B)&1 == 0 {
		goto r
	}
q:
	x = l0 + (b-P)<<2
	if an&1 == 0 {
		goto s
	}
t:
	if B&1 != 0 {
		goto u
	}
	bo = 1
	Fn2640(m, x+e<<2, g, l2, l3, base.I32_clz(g|bo)<<(uint(bo)%32)^62, 0, l5)
	a = m.M
u:
	if g == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if uint32(e) < uint32(g) {
		goto v
	}
	ao = g
w:
	if uint32(l3) < uint32(ao) {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l5)))
	cF = base.B2i32(uint32(g) < uint32(e))
	bp = 2
	ap = x + e<<(uint(bp)%32)
	aq = ao << (uint(bp) % 32)
	if aq == 0 {
		goto x
	}
	if uint32(g) < uint32(e) {
		goto y
	}
	bq = x
z:
	base.MemoryCopy(m, l2, bq, aq)
x:
	Q = l2 + aq
	br = *(*int32)(unsafe.Add(a, uint32(cE)))
	o = *(*int32)(unsafe.Add(a, uint32(br)+8))
	R = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if uint32(g) < uint32(e) {
		goto A
	}
	ar = ap
	as = x
	at = l2
B:
	S = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(o) <= uint32(S) {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(o) <= uint32(T) {
		goto D
	}
	bs = 12
	au = *(*int32)(unsafe.Add(a, uint32(R+T*bs)+8))
	av = *(*int32)(unsafe.Add(a, uint32(R+S*bs)+8))
	cG = base.B2i32(uint32(au) < uint32(av))
	if uint32(au) < uint32(av) {
		goto E
	}
	bt = T
F:
	*(*int32)(unsafe.Add(a, uint32(as))) = bt
	aw = as + 4
	U = at + base.B2i32(uint32(av) <= uint32(au))<<2
	if U == Q {
		aC = aw
		aD = Q
		X = U
		goto f
	}
	bu = ar + cG<<2
	if bu != l0+bl {
		ar = bu
		as = aw
		at = U
		goto B
	}
	aC = aw
	aD = Q
	X = U
f:
	bG = aD - X
	if bG == 0 {
		goto b
	}
	base.MemoryCopy(m, aC, X, bG)
b:
	bH = 1
	aE = P<<(uint(bH)%32) | bH
G:
	bI = 1
	if uint32(bI) < uint32(O) {
		B = aE
		am = O
		goto p
	}
	aF = aE
	Y = bI
H:
	*(*uint8)(unsafe.Add(a, uint32(u+270+Y))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(u+4+Y<<2))) = aF
	if aP == 0 {
		goto g
	}
	bL = 1
	D = al
	b = int32(uint32(al)>>(uint(bL)%32)) + b
	E = Y + bL
	goto m
k:
	aI = l1 - int32(uint32(l1)>>1)
	aJ = 64
	if uint32(aI) < uint32(aJ) {
		goto I
	}
	aK = aJ
J:
	y = aK
	goto l
I:
	aK = aI
	goto J
g:
	if aF&1 != 0 {
		goto K
	}
	bM = 1
	Fn2640(m, l0, l1, l2, l3, base.I32_clz(l1|bM)<<(uint(bM)%32)^62, 0, l5)
	a = m.M
K:
	m.G0 = u + 336
	return
c:
	if l4 != 0 {
		goto L
	}
	if uint32(y) < uint32(c) {
		goto M
	}
	bg = c
N:
	N = bg << 1
	goto d
o:
	z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	aR = *(*int32)(unsafe.Add(a, uint32(b3)))
	d = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(d) <= uint32(z) {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(d) <= uint32(Z) {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = 12
	aT = *(*int32)(unsafe.Add(a, uint32(v+Z*aS)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(v+z*aS)+8))
	b4 = base.B2i32(uint32(aT) < uint32(aU))
	if uint32(aT) < uint32(aU) {
		goto Q
	}
	aV = 2
	if c == aV {
		w = aV
		goto a
	}
	aW = 2
	aa = aW
	F = z
	ab = aM + b<<(uint(aW)%32)
R:
	G = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d) <= uint32(G) {
		goto S
	}
	if uint32(d) <= uint32(F) {
		goto T
	}
	aX = 12
	b5 = *(*int32)(unsafe.Add(a, uint32(v+F*aX)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v+G*aX)+8))
	if uint32(b5) < uint32(b6) {
		f = aa
		goto h
	}
	aY = aa + 1
	if c != aY {
		aa = aY
		F = G
		ab = ab + 4
		goto R
	}
U:
	f = c
h:
	if uint32(f) < uint32(y) {
		goto c
	}
	if b4 == 0 {
		w = f
		goto a
	}
	J = int32(uint32(f) >> 1)
	if J == 0 {
		w = f
		goto a
	}
	a2 = f << 2
	ae = t + a2
	if J == 1 {
		ah = f
		L = 0
		ai = ae
		goto i
	}
	K = aL + (a2 + aQ)
	A = t
	af = 0
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ca
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	a3 = 2
	a4 = ae + (af^1073741822)<<(uint(a3)%32)
	cb = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = A + 4
	cc = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cc
	*(*int32)(unsafe.Add(a, uint32(a5))) = cb
	ag = af + a3
	if J&2147483646 != ag {
		K = K + -8
		A = A + 8
		af = ag
		goto V
	}
	if J&1 == 0 {
		w = f
		goto a
	}
	ah = f
	L = ag
	ai = ae
i:
	bc = 2
	bd = t + L<<(uint(bc)%32)
	cB = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = ai + (L^-1)<<(uint(bc)%32)
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cC
	*(*int32)(unsafe.Add(a, uint32(be))) = cB
	w = ah
	goto a
W:
	ah = 2
	L = 0
	ai = t + 8
	goto i
X:
	cx = m.G1
	cy = m.G0
	bb = 32
	n = cy - bb
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	cz = m.G2
	bW = base.I64_extend_i32_u(cz+bb) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bW | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bW | base.I64_extend_i32_u(n+12)
	cA = m.G1
	Fn217(m, cA+1375, n+16, cx+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ct = m.G1
	cu = m.G0
	ba = 32
	l = cu - ba
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	cv = m.G2
	bV = base.I64_extend_i32_u(cv+ba) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bV | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bV | base.I64_extend_i32_u(l+12)
	cw = m.G1
	Fn217(m, cw+1375, l+16, ct+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cp = m.G1
	cq = m.G0
	a9 = 32
	k = cq - a9
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	cr = m.G2
	bU = base.I64_extend_i32_u(cr+a9) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bU | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bU | base.I64_extend_i32_u(k+12)
	cs = m.G1
	Fn217(m, cs+1375, k+16, cp+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cl = m.G1
	cm = m.G0
	a8 = 32
	j = cm - a8
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	cn = m.G2
	bT = base.I64_extend_i32_u(cn+a8) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bT | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bT | base.I64_extend_i32_u(j+12)
	co = m.G1
	Fn217(m, co+1375, j+16, cl+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ch = m.G1
	ci = m.G0
	a7 = 32
	i = ci - a7
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	cj = m.G2
	bS = base.I64_extend_i32_u(cj+a7) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bS | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bS | base.I64_extend_i32_u(i+12)
	ck = m.G1
	Fn217(m, ck+1375, i+16, ch+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cd = m.G1
	ce = m.G0
	a6 = 32
	h = ce - a6
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	cf = m.G2
	bR = base.I64_extend_i32_u(cf+a6) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bR | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bR | base.I64_extend_i32_u(h+12)
	cg = m.G1
	Fn217(m, cg+1375, h+16, cd+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if c == 2 {
		goto W
	}
	aZ = 2
	ac = aZ
	H = z
	ad = aM + b<<(uint(aZ)%32)
Z:
	I = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(d) <= uint32(I) {
		goto Y
	}
	if uint32(d) <= uint32(H) {
		goto X
	}
	a0 = 12
	b7 = *(*int32)(unsafe.Add(a, uint32(v+H*a0)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(v+I*a0)+8))
	if uint32(b8) <= uint32(b7) {
		f = ac
		goto h
	}
	a1 = ac + 1
	if c != a1 {
		ac = a1
		H = I
		ad = ad + 4
		goto Z
	}
	goto U
L:
	bh = 32
	if uint32(c) < uint32(bh) {
		goto aa
	}
	aj = bh
ab:
	bi = 0
	Fn2640(m, t, aj, l2, l3, bi, bi, l5)
	a = m.M
	bj = 1
	N = aj<<(uint(bj)%32) | bj
	goto d
M:
	bg = y
	goto N
aa:
	aj = c
	goto ab
e:
	aF = bJ
	Y = bK
	goto H
s:
	bn = 1
	Fn2640(m, x, e, l2, l3, base.I32_clz(e|bn)<<(uint(bn)%32)^62, 0, l5)
	a = m.M
	goto t
r:
	aE = P << 1
	goto G
v:
	ao = e
	goto w
y:
	bq = ap
	goto z
j:
	aC = aB
	aD = aA
	X = l2
	goto f
D:
	cU = m.G1
	cV = m.G0
	bF = 32
	s = cV - bF
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = T
	cW = m.G2
	b1 = base.I64_extend_i32_u(cW+bF) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = b1 | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = b1 | base.I64_extend_i32_u(s+12)
	cX = m.G1
	Fn217(m, cX+1375, s+16, cU+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cQ = m.G1
	cR = m.G0
	bE = 32
	r = cR - bE
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	cS = m.G2
	b0 = base.I64_extend_i32_u(cS+bE) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = b0 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b0 | base.I64_extend_i32_u(r+12)
	cT = m.G1
	Fn217(m, cT+1375, r+16, cQ+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bv = ap
	bw = Q
	ax = aL + bl
ac:
	bx = bw + -4
	V = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(o) <= uint32(V) {
		goto ad
	}
	by = bv + -4
	W = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(o) <= uint32(W) {
		goto ae
	}
	bz = 12
	ay = *(*int32)(unsafe.Add(a, uint32(R+W*bz)+8))
	az = *(*int32)(unsafe.Add(a, uint32(R+V*bz)+8))
	cH = base.B2i32(uint32(ay) < uint32(az))
	if uint32(ay) < uint32(az) {
		goto af
	}
	bA = V
ag:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bA
	bB = 2
	aA = bx + cH<<(uint(bB)%32)
	aB = by + base.B2i32(uint32(az) <= uint32(ay))<<(uint(bB)%32)
	if aB == x {
		goto j
	}
	if aA != l2 {
		bv = aB
		bw = aA
		ax = ax + -4
		goto ac
	}
	goto j
E:
	bt = S
	goto F
ae:
	cM = m.G1
	cN = m.G0
	bD = 32
	q = cN - bD
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = W
	cO = m.G2
	bZ = base.I64_extend_i32_u(cO+bD) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bZ | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bZ | base.I64_extend_i32_u(q+12)
	cP = m.G1
	Fn217(m, cP+1375, q+16, cM+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cI = m.G1
	cJ = m.G0
	bC = 32
	p = cJ - bC
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	cK = m.G2
	bY = base.I64_extend_i32_u(cK+bC) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bY | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bY | base.I64_extend_i32_u(p+12)
	cL = m.G1
	Fn217(m, cL+1375, p+16, cI+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bA = W
	goto ag
	goto g
}
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var gC, as, at, d, b, au, bn, av, Q, R, ab, bo, bp, gD, gE, gF int32
	var bq, br, bs, bt, gG, cN, S, bu, bv, bw, bx, cO, cP, cQ, cR, cS int32
	var cT, gH, gI, gJ, gK, by, cU, cV, T, bz, bA, bB, bC, cW, cX, cY int32
	var cZ, c0, c1, ac, aw, bD, k, c2, bE, c3, ax, c4, c5, gL, gM, bF int32
	var ay, ad, bG, ae, bH, c6, c7, c8, c9, i, af, bI, U, ag, az, o int32
	var da, gN, db, aA, dc, gO, dd, de, aB, df, gP, dg, dh, aC, bJ, di int32
	var gQ, dj, dk, dl, bK, bL, ah, bM, dm, dn, ai, do, bN, bO, dp, aD int32
	var bP, dq, dr, gR, ds, dt, bQ, f, bR, du, dv, gS, dw, dx, gT, gU int32
	var dy, p, gV, gW, gX, gY, dz, q, gZ, g0, g1, g2, dA, r, g3, g4 int32
	var g5, g6, dB, s, g7, g8, dC, dD, g9, ha, dE, t, hb, hc, aj, bS int32
	var dF, V, ak, bT, hd, dG, bU, he, hf, hg, bV, dH, dI, bW, bX, dJ int32
	var hh, dK, dL, bY, aE, aF, bZ, b0, al, dM, dN, dO, b1, dP, l, am int32
	var u, W, an, b2, aG, dQ, hi, dR, aH, dS, hj, dT, dU, aI, dV, hk int32
	var dW, dX, aJ, b3, dY, hl, dZ, d0, d1, b4, aK, b5, b6, d2, b7, d3 int32
	var aL, d4, d5, b8, d6, b9, aM, ca, d7, hm, d8, d9, cb, cc, ea, g int32
	var hn, aN, ao, eb, cd, X, ap, ce, ho, ec, cf, hp, hq, hr, cg, ed int32
	var ee, ch, ci, ef, hs, eg, ht, aO, hu, c, hv, hw, hx, hy, hz, hA int32
	var hB, hC, hD, eh, v, hE, hF, hG, hH, ei, w, hI, hJ, hK, hL, ej int32
	var x, hM, hN, hO, hP, ek, y, hQ, hR, hS, hT, el, z, hU, hV, hW int32
	var hX, em, A, hY, hZ, h0, h1, en, B, h2, h3, eo, h4, C, h5, h6 int32
	var h7, ep, D, h8, h9, ia, ib, eq, E, ic, id, ie, ig, er, F, ih int32
	var ii, ij, ik, es, G, il, im, in, io, et, H, ip, iq, ir, is, eu int32
	var I, it, iu, iv, iw, ev, J, ix, iy, h, j, e, Y, ew, ex, ey int32
	var iz, iA, iB, iC, n, iD, ez, eA, iE, eB, cj, ck, cl, cm, cn, eC int32
	var co, aP, eD, aQ, aR, eE, eF, cp, cq, iF, eG, aS, eH, aT, aU, eI int32
	var eJ, eK, eL, eM, aV, aW, iG, eN, eO, eP, eQ, eR, eS, eT, iH, iI int32
	var iJ, iK, eU, eV, eW, iL, eX, iM, eY, cr, cs, ct, cu, cv, eZ, cw int32
	var aX, e0, aY, aZ, e1, e2, cx, cy, iN, e3, a0, e4, a1, a2, e5, e6 int32
	var e7, e8, e9, a3, a4, iO, fa, fb, fc, fd, fe, ff, fg, iP, iQ, iR int32
	var iS, K, fh, Z, cz, cA, cB, fi, fj, aq, a5, fk, iT, fl, fm, a6 int32
	var fn, a7, fo, iU, fp, fq, fr, fs, ft, a8, fu, aa, cC, cD, cE, fv int32
	var fw, ar, a9, fx, iV, fy, fz, ba, fA, bb, fB, iW, fC, fD, fE, fF int32
	var fG, fH, fI, cF, cG, cH, cI, cJ, fJ, cK, bc, fK, bd, be, fL, fM int32
	var cL, cM, iX, fN, bf, fO, bg, bh, fP, fQ, P, bi, fR, fS, bj, bk int32
	var iY, fT, fU, fV, fW, fX, fY, fZ, bl, iZ, f0, i0, f1, f2, f3, i1 int32
	var i2, i3, i4, f4, f5, i5, i6, f6, L, i7, i8, f7, f8, i9, ja, f9 int32
	var N, jb, jc, ga, gb, jd, je, gc, O, jf, jg int32
	var gd, ge, gf, gg, gh, bm, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, gw, gx, gy, gz, gA, gB int64
	_, _, _ = iG, iO, iY
	gC = m.G0
	as = gC - 16
	m.G0 = as
	if 33 <= uint32(l1) {
		goto p
	}
	h = l0
	j = l1
b:
	if uint32(j) < 2 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l6)))
	Y = int32(uint32(j) >> 1)
	if 15 < uint32(j) {
		goto q
	}
	ew = Y << 2
	ex = l2 + ew
	ey = h + ew
	if uint32(j) <= 7 {
		goto r
	}
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2642(m, h, l2, iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2642(m, ey, ex, iA)
	a = m.M
	K = 4
c:
	if uint32(Y) <= uint32(K) {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	cA = K << 2
	cB = K
t:
	fi = cB << 2
	fj = l2 + fi
	aq = *(*int32)(unsafe.Add(a, uint32(h+fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aq
	if uint32(Z) <= uint32(aq) {
		f4 = Z
		f5 = aq
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(fj+-4)))
	if uint32(Z) <= uint32(a5) {
		f7 = a5
		f8 = Z
		goto e
	}
	fk = 12
	iT = *(*int32)(unsafe.Add(a, uint32(cz+a5*fk)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(cz+aq*fk)+8))
	if uint32(fl) <= uint32(iT) {
		goto u
	}
	fm = a5
	a6 = cA
v:
	fn = l2 + a6
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm
	if a6 != 4 {
		goto w
	}
	fp = l2
x:
	*(*int32)(unsafe.Add(a, uint32(fp))) = aq
u:
	fq = cB + 1
	if fq != Y {
		cA = cA + 4
		cB = fq
		goto t
	}
s:
	fr = j - Y
	if uint32(fr) <= uint32(K) {
		goto y
	}
	fs = 2
	ft = Y << (uint(fs) % 32)
	a8 = l2 + ft
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	cD = K
	cE = K << (uint(fs) % 32)
z:
	fv = cD << 2
	fw = a8 + fv
	ar = *(*int32)(unsafe.Add(a, uint32(h+ft+fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = ar
	if uint32(aa) <= uint32(ar) {
		f4 = aa
		f5 = ar
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(fw+-4)))
	if uint32(aa) <= uint32(a9) {
		f7 = a9
		f8 = aa
		goto e
	}
	fx = 12
	iV = *(*int32)(unsafe.Add(a, uint32(cC+a9*fx)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(cC+ar*fx)+8))
	if uint32(fy) <= uint32(iV) {
		goto A
	}
	fz = a9
	ba = cE
B:
	fA = a8 + ba
	*(*int32)(unsafe.Add(a, uint32(fA))) = fz
	if ba != 4 {
		goto C
	}
	fC = a8
D:
	*(*int32)(unsafe.Add(a, uint32(fC))) = ar
A:
	fD = cD + 1
	if fD != fr {
		cD = fD
		cE = cE + 4
		goto z
	}
y:
	fE = 2
	fF = -4
	fG = j<<(uint(fE)%32) + fF
	fH = int32(uint32(j) >> 1)
	fI = l2 + fH<<(uint(fE)%32)
	cF = l2
	cG = h
	cH = fI
	cI = h + fG
	cJ = l2 + fG
	fJ = fH
	cK = fI + fF
E:
	bc = *(*int32)(unsafe.Add(a, uint32(cH)))
	fK = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	if uint32(bd) <= uint32(bc) {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(bd) <= uint32(be) {
		goto G
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fM = 12
	cL = *(*int32)(unsafe.Add(a, uint32(fL+be*fM)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(fL+bc*fM)+8))
	iX = base.B2i32(uint32(cL) < uint32(cM))
	if uint32(cL) < uint32(cM) {
		goto H
	}
	fN = be
I:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fN
	bf = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if uint32(bg) <= uint32(bf) {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(bg) <= uint32(bh) {
		goto K
	}
	fP = cG + 4
	fQ = 2
	P = cF + base.B2i32(uint32(cM) <= uint32(cL))<<(uint(fQ)%32)
	bi = cH + iX<<(uint(fQ)%32)
	fR = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	fS = 12
	bj = *(*int32)(unsafe.Add(a, uint32(fR+bh*fS)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(fR+bf*fS)+8))
	iY = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto L
	}
	fT = bf
M:
	*(*int32)(unsafe.Add(a, uint32(cI))) = fT
	fU = -4
	if uint32(bj) < uint32(bk) {
		goto N
	}
	fV = 0
O:
	fW = cK + fV
	if uint32(bk) <= uint32(bj) {
		goto P
	}
	fX = 0
Q:
	fY = cJ + fX
	fZ = fJ + -1
	if fZ != 0 {
		cF = P
		cG = fP
		cH = bi
		cI = cI + fU
		cJ = fY
		fJ = fZ
		cK = fW
		goto E
	}
	bl = fW + 4
	if j&1 == 0 {
		f2 = P
		f3 = bi
		goto R
	}
	iZ = base.B2i32(uint32(P) < uint32(bl))
	if uint32(P) < uint32(bl) {
		goto S
	}
	f0 = bi
T:
	i0 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = i0
	f1 = 2
	f2 = P + iZ<<(uint(f1)%32)
	f3 = bi + base.B2i32(uint32(bl) <= uint32(P))<<(uint(f1)%32)
R:
	if f2 != bl {
		goto f
	}
	if f3 != fY+4 {
		goto f
	}
a:
	m.G0 = as + 16
	return
p:
	at = l2 + -4
	d = l0
	b = l1
	au = l4
	bn = l5
g:
	if au != 0 {
		goto U
	}
	Fn2639(m, d, b, l2, l3, 1, l6)
	a = m.M
	goto a
V:
	iv = m.G1
	iw = m.G0
	ev = 32
	J = iw - ev
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aM
	ix = m.G2
	gy = base.I64_extend_i32_u(ix+ev) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = gy | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gy | base.I64_extend_i32_u(J+12)
	iy = m.G1
	Fn217(m, iy+1375, J+16, iv+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ir = m.G1
	is = m.G0
	eu = 32
	I = is - eu
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b7
	it = m.G2
	gx = base.I64_extend_i32_u(it+eu) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = gx | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = gx | base.I64_extend_i32_u(I+12)
	iu = m.G1
	Fn217(m, iu+1375, I+16, ir+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	in = m.G1
	io = m.G0
	et = 32
	H = io - et
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aJ
	ip = m.G2
	gw = base.I64_extend_i32_u(ip+et) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = gw | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = gw | base.I64_extend_i32_u(H+12)
	iq = m.G1
	Fn217(m, iq+1375, H+16, in+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ij = m.G1
	ik = m.G0
	es = 32
	G = ik - es
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aI
	il = m.G2
	gv = base.I64_extend_i32_u(il+es) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = gv | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = gv | base.I64_extend_i32_u(G+12)
	im = m.G1
	Fn217(m, im+1375, G+16, ij+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ie = m.G1
	ig = m.G0
	er = 32
	F = ig - er
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aH
	ih = m.G2
	gu = base.I64_extend_i32_u(ih+er) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = gu | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = gu | base.I64_extend_i32_u(F+12)
	ii = m.G1
	Fn217(m, ii+1375, F+16, ie+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ia = m.G1
	ib = m.G0
	eq = 32
	E = ib - eq
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aG
	ic = m.G2
	gt = base.I64_extend_i32_u(ic+eq) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = gt | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = gt | base.I64_extend_i32_u(E+12)
	id = m.G1
	Fn217(m, id+1375, E+16, ia+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	h6 = m.G1
	h7 = m.G0
	ep = 32
	D = h7 - ep
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b1
	h8 = m.G2
	gs = base.I64_extend_i32_u(h8+ep) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = gs | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = gs | base.I64_extend_i32_u(D+12)
	h9 = m.G1
	Fn217(m, h9+1375, D+16, h6+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eo = m.G1
	h4 = m.G0
	C = h4 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = eo + 210882
	h5 = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+28)) = uint16(h5)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = eo + 534332
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = C + 12
	Fn2771(m, C+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	h0 = m.G1
	h1 = m.G0
	en = 32
	B = h1 - en
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	h2 = m.G2
	gr = base.I64_extend_i32_u(h2+en) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = gr | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = gr | base.I64_extend_i32_u(B+12)
	h3 = m.G1
	Fn217(m, h3+1375, B+16, h0+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	hW = m.G1
	hX = m.G0
	em = 32
	A = hX - em
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	hY = m.G2
	gq = base.I64_extend_i32_u(hY+em) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = gq | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = gq | base.I64_extend_i32_u(A+12)
	hZ = m.G1
	Fn217(m, hZ+1375, A+16, hW+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hS = m.G1
	hT = m.G0
	el = 32
	z = hT - el
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	hU = m.G2
	gp = base.I64_extend_i32_u(hU+el) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = gp | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = gp | base.I64_extend_i32_u(z+12)
	hV = m.G1
	Fn217(m, hV+1375, z+16, hS+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	hO = m.G1
	hP = m.G0
	ek = 32
	y = hP - ek
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bE
	hQ = m.G2
	gn = base.I64_extend_i32_u(hQ+ek) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = gn | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = gn | base.I64_extend_i32_u(y+12)
	hR = m.G1
	Fn217(m, hR+1375, y+16, hO+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	hK = m.G1
	hL = m.G0
	ej = 32
	x = hL - ej
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bA
	hM = m.G2
	gm = base.I64_extend_i32_u(hM+ej) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = gm | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = gm | base.I64_extend_i32_u(x+12)
	hN = m.G1
	Fn217(m, hN+1375, x+16, hK+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	hG = m.G1
	hH = m.G0
	ei = 32
	w = hH - ei
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	hI = m.G2
	gl = base.I64_extend_i32_u(hI+ei) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = gl | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = gl | base.I64_extend_i32_u(w+12)
	hJ = m.G1
	Fn217(m, hJ+1375, w+16, hG+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	hC = m.G1
	hD = m.G0
	eh = 32
	v = hD - eh
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = by
	hE = m.G2
	gk = base.I64_extend_i32_u(hE+eh) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gk | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gk | base.I64_extend_i32_u(v+12)
	hF = m.G1
	Fn217(m, hF+1375, v+16, hC+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ht = m.G1
	aO = ht + 534348
	hu = m.G0
	c = hu - 32
	m.G0 = c
	if uint32(b) < uint32(g) {
		goto al
	}
	if uint32(b) < uint32(b) {
		goto am
	}
	hv = m.G2
	bm = base.I64_extend_i32_u(hv+32) << 32
	if uint32(g) <= uint32(b) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm | base.I64_extend_i32_u(c+8)
	hw = m.G1
	Fn217(m, hw+1206, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	av = int32(uint32(b) >> 3)
	Q = d + av*28
	R = d + av<<4
	if uint32(b) < 64 {
		goto ao
	}
	if uint32(av) < 8 {
		bq = d
		br = R
		bs = Q
		goto ap
	}
	ab = int32(uint32(av) >> 3)
	bo = ab << 4
	bp = ab * 28
	gD = Fn2641(m, d, d+bo, d+bp, ab, l6)
	a = m.M
	gE = Fn2641(m, R, R+bo, R+bp, ab, l6)
	a = m.M
	gF = Fn2641(m, Q, Q+bo, Q+bp, ab, l6)
	a = m.M
	bq = gD
	br = gE
	bs = gF
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(bq)))
	gG = *(*int32)(unsafe.Add(a, uint32(l6)))
	cN = *(*int32)(unsafe.Add(a, uint32(gG)))
	S = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if uint32(S) <= uint32(bt) {
		goto aq
	}
	bu = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(S) <= uint32(bu) {
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(S) <= uint32(bv) {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	bx = 12
	cO = *(*int32)(unsafe.Add(a, uint32(bw+bu*bx)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bw+bt*bx)+8))
	cQ = base.B2i32(uint32(cO) < uint32(cP))
	cR = *(*int32)(unsafe.Add(a, uint32(bw+bv*bx)+8))
	if cQ^base.B2i32(uint32(cR) < uint32(cO)) != 0 {
		goto at
	}
	cS = br
au:
	if cQ^base.B2i32(uint32(cR) < uint32(cP)) != 0 {
		goto av
	}
	cT = cS
aw:
	gK = *(*int32)(unsafe.Add(a, uint32(l6)))
	ac = cT
	aw = gK
ax:
	bD = au + -1
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = k
	c2 = int32(uint32(ac-d) >> 2)
	if bn == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bn)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if uint32(ax) <= uint32(bE) {
		goto ag
	}
	if uint32(ax) <= uint32(k) {
		goto af
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	c5 = 12
	gL = *(*int32)(unsafe.Add(a, uint32(c4+k*c5)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(c4+bE*c5)+8))
	if uint32(gM) <= uint32(gL) {
		goto i
	}
ay:
	if uint32(l3) < uint32(b) {
		goto h
	}
	bF = b << 2
	ay = l2 + bF
	ad = c2
	bG = 0
	ae = d
	bH = ay
az:
	c6 = ad + -3
	if uint32(ad) < uint32(c6) {
		goto aA
	}
	c7 = c6
aB:
	c8 = d + c7<<2
	if uint32(c8) <= uint32(ae) {
		bL = bG
		ah = ae
		bM = bH
		goto aC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if uint32(i) <= uint32(k) {
		goto aD
	}
	af = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	bI = bG
	U = ae
	ag = bH
aE:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(i) <= uint32(az) {
		dx = az
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(af+k*12)+8))
	da = *(*int32)(unsafe.Add(a, uint32(af+az*12)+8))
	gN = base.B2i32(uint32(o) < uint32(da))
	if uint32(o) < uint32(da) {
		goto aF
	}
	db = ag + -4
aG:
	*(*int32)(unsafe.Add(a, uint32(db+bI<<2))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(i) <= uint32(aA) {
		goto aH
	}
	dc = *(*int32)(unsafe.Add(a, uint32(af+aA*12)+8))
	gO = base.B2i32(uint32(o) < uint32(dc))
	if uint32(o) < uint32(dc) {
		goto aI
	}
	dd = ag + -8
aJ:
	de = bI + gN
	*(*int32)(unsafe.Add(a, uint32(dd+de<<2))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if uint32(i) <= uint32(aB) {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, uint32(af+aB*12)+8))
	gP = base.B2i32(uint32(o) < uint32(df))
	if uint32(o) < uint32(df) {
		goto aL
	}
	dg = ag + -12
aM:
	dh = de + gO
	*(*int32)(unsafe.Add(a, uint32(dg+dh<<2))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if uint32(i) <= uint32(aC) {
		goto aN
	}
	bJ = ag + -16
	di = *(*int32)(unsafe.Add(a, uint32(af+aC*12)+8))
	gQ = base.B2i32(uint32(o) < uint32(di))
	if uint32(o) < uint32(di) {
		goto aO
	}
	dj = bJ
aP:
	dk = dh + gP
	*(*int32)(unsafe.Add(a, uint32(dj+dk<<2))) = aC
	dl = dk + gQ
	bK = U + 16
	if uint32(bK) < uint32(c8) {
		bI = dl
		U = bK
		ag = bJ
		goto aE
	}
	bL = dl
	ah = bK
	bM = bJ
aC:
	dm = d + ad<<2
	if uint32(dm) <= uint32(ah) {
		f = bL
		bR = ah
		du = bM
		goto aQ
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	ai = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if uint32(ai) <= uint32(k) {
		goto aR
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bN = bL
	bO = ah
	dp = bM
aS:
	aD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(ai) <= uint32(aD) {
		dD = aD
		goto k
	}
	bP = dp + -4
	dq = *(*int32)(unsafe.Add(a, uint32(do+k*12)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(do+aD*12)+8))
	gR = base.B2i32(uint32(dq) < uint32(dr))
	if uint32(dq) < uint32(dr) {
		goto aT
	}
	ds = bP
aU:
	*(*int32)(unsafe.Add(a, uint32(ds+bN<<2))) = aD
	dt = bN + gR
	bQ = bO + 4
	if uint32(bQ) < uint32(dm) {
		bN = dt
		bO = bQ
		dp = bP
		goto aS
	}
	f = dt
	bR = bQ
	du = bP
aQ:
	if ad == b {
		goto aV
	}
	dv = du + -4
	gS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(dv+f<<2))) = gS
	ad = b
	bG = f
	ae = bR + 4
	bH = dv
	goto az
ao:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = *(*int32)(unsafe.Add(a, uint32(l6)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	T = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if uint32(T) <= uint32(by) {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(T) <= uint32(bz) {
		goto ai
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(T) <= uint32(bA) {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	bC = 12
	cW = *(*int32)(unsafe.Add(a, uint32(bB+bz*bC)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bB+by*bC)+8))
	cY = base.B2i32(uint32(cW) < uint32(cX))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB+bA*bC)+8))
	if cY^base.B2i32(uint32(cZ) < uint32(cW)) != 0 {
		goto aW
	}
	c0 = R
aX:
	if cY^base.B2i32(uint32(cZ) < uint32(cX)) != 0 {
		goto aY
	}
	c1 = c0
aZ:
	ac = c1
	aw = cU
	goto ax
as:
	gJ = m.G1
	Fn234(m, bv, S, gJ+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	gI = m.G1
	Fn234(m, bu, S, gI+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	gH = m.G1
	Fn234(m, bt, S, gH+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cS = bs
	goto au
av:
	cT = bq
	goto aw
aW:
	c0 = Q
	goto aX
aY:
	c1 = d
	goto aZ
i:
	if uint32(l3) < uint32(b) {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l6)))
	bY = b << 2
	aE = l2 + bY
	aF = d
	bZ = aE
	b0 = 0
	al = c2
a0:
	dM = al + -3
	if uint32(al) < uint32(dM) {
		goto a1
	}
	dN = dM
a2:
	dO = d + dN<<2
	if uint32(dO) <= uint32(aF) {
		aK = aF
		b5 = bZ
		b6 = b0
		goto a3
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dP = *(*int32)(unsafe.Add(a, uint32(dL)))
	l = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if uint32(l) <= uint32(b1) {
		goto ab
	}
	am = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	u = *(*int32)(unsafe.Add(a, uint32(am+b1*12)+8))
	W = aF
	an = bZ
	b2 = b0
a4:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(l) <= uint32(aG) {
		goto aa
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(am+aG*12)+8))
	hi = base.B2i32(uint32(u) <= uint32(dQ))
	if uint32(u) <= uint32(dQ) {
		goto a5
	}
	dR = an + -4
a6:
	*(*int32)(unsafe.Add(a, uint32(dR+b2<<2))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if uint32(l) <= uint32(aH) {
		goto Z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(am+aH*12)+8))
	hj = base.B2i32(uint32(u) <= uint32(dS))
	if uint32(u) <= uint32(dS) {
		goto a7
	}
	dT = an + -8
a8:
	dU = b2 + hi
	*(*int32)(unsafe.Add(a, uint32(dT+dU<<2))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if uint32(l) <= uint32(aI) {
		goto Y
	}
	dV = *(*int32)(unsafe.Add(a, uint32(am+aI*12)+8))
	hk = base.B2i32(uint32(u) <= uint32(dV))
	if uint32(u) <= uint32(dV) {
		goto a9
	}
	dW = an + -12
ba:
	dX = dU + hj
	*(*int32)(unsafe.Add(a, uint32(dW+dX<<2))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if uint32(l) <= uint32(aJ) {
		goto X
	}
	b3 = an + -16
	dY = *(*int32)(unsafe.Add(a, uint32(am+aJ*12)+8))
	hl = base.B2i32(uint32(u) <= uint32(dY))
	if uint32(u) <= uint32(dY) {
		goto bb
	}
	dZ = b3
bc:
	d0 = dX + hk
	*(*int32)(unsafe.Add(a, uint32(dZ+d0<<2))) = aJ
	d1 = d0 + hl
	b4 = W + 16
	if uint32(b4) < uint32(dO) {
		W = b4
		an = b3
		b2 = d1
		goto a4
	}
	aK = b4
	b5 = b3
	b6 = d1
a3:
	d2 = d + al<<2
	if uint32(d2) <= uint32(aK) {
		cc = aK
		ea = b5
		g = b6
		goto bd
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	d3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	aL = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if uint32(aL) <= uint32(b7) {
		goto W
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+b7*12)+8))
	b8 = aK
	d6 = b5
	b9 = b6
be:
	aM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(aL) <= uint32(aM) {
		goto V
	}
	ca = d6 + -4
	d7 = *(*int32)(unsafe.Add(a, uint32(d4+aM*12)+8))
	hm = base.B2i32(uint32(d5) <= uint32(d7))
	if uint32(d5) <= uint32(d7) {
		goto bf
	}
	d8 = ca
bg:
	*(*int32)(unsafe.Add(a, uint32(d8+b9<<2))) = aM
	d9 = b9 + hm
	cb = b8 + 4
	if uint32(cb) < uint32(d2) {
		b8 = cb
		d6 = ca
		b9 = d9
		goto be
	}
	cc = cb
	ea = ca
	g = d9
bd:
	if al == b {
		goto bh
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(l2+g<<2))) = hn
	aF = cc + 4
	bZ = ea + -4
	b0 = g + 1
	al = b
	goto a0
aV:
	aj = f << 2
	if aj == 0 {
		goto bi
	}
	base.MemoryCopy(m, d, l2, aj)
bi:
	bS = b - f
	if b == f {
		goto l
	}
	dF = bS & 3
	if 4294967292 < uint32(f-b) {
		dH = 0
		goto bj
	}
	V = d + aj
	ak = 0
	bT = at + bF
bk:
	hd = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(V))) = hd
	dG = 4
	bU = 2
	he = *(*int32)(unsafe.Add(a, uint32(ay+(ak^1073741822)<<(uint(bU)%32))))
	*(*int32)(unsafe.Add(a, uint32(V+dG))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ay+(ak^1073741821)<<(uint(bU)%32))))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ay+(ak^1073741820)<<(uint(bU)%32))))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = hg
	bV = ak + dG
	if bS&-4 != bV {
		V = V + 16
		ak = bV
		bT = bT + -16
		goto bk
	}
	if dF == 0 {
		goto l
	}
	dH = bV
bj:
	dI = dH << 2
	bW = at + (bF - dI)
	bX = d + dI + aj
	dJ = dF
bl:
	hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = hh
	dK = dJ + -1
	if dK != 0 {
		bW = bW + -4
		bX = bX + 4
		dJ = dK
		goto bl
	}
l:
	if f == 0 {
		goto i
	}
	if uint32(b) < uint32(f) {
		goto ac
	}
	Fn2640(m, d+aj, bS, l2, l3, bD, as+12, l6)
	a = m.M
	if 33 <= uint32(f) {
		b = f
		au = bD
		goto g
	}
	h = d
	j = f
	goto b
k:
	g9 = m.G1
	ha = m.G0
	dE = 32
	t = ha - dE
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dD
	hb = m.G2
	gh = base.I64_extend_i32_u(hb+dE) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gh | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gh | base.I64_extend_i32_u(t+12)
	hc = m.G1
	Fn217(m, hc+1375, t+16, g9+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dC) < uint32(ai) {
		goto ad
	}
	dD = dC
	goto k
aN:
	g5 = m.G1
	g6 = m.G0
	dB = 32
	s = g6 - dB
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aC
	g7 = m.G2
	gg = base.I64_extend_i32_u(g7+dB) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gg | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = gg | base.I64_extend_i32_u(s+12)
	g8 = m.G1
	Fn217(m, g8+1375, s+16, g5+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	g1 = m.G1
	g2 = m.G0
	dA = 32
	r = g2 - dA
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aB
	g3 = m.G2
	gf = base.I64_extend_i32_u(g3+dA) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gf | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gf | base.I64_extend_i32_u(r+12)
	g4 = m.G1
	Fn217(m, g4+1375, r+16, g1+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gX = m.G1
	gY = m.G0
	dz = 32
	q = gY - dz
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aA
	gZ = m.G2
	ge = base.I64_extend_i32_u(gZ+dz) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ge | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ge | base.I64_extend_i32_u(q+12)
	g0 = m.G1
	Fn217(m, g0+1375, q+16, gX+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gT = m.G1
	gU = m.G0
	dy = 32
	p = gU - dy
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dx
	gV = m.G2
	gd = base.I64_extend_i32_u(gV+dy) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gd | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gd | base.I64_extend_i32_u(p+12)
	gW = m.G1
	Fn217(m, gW+1375, p+16, gT+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(dw) < uint32(i) {
		goto ae
	}
	dx = dw
	goto j
aA:
	c7 = 0
	goto aB
aF:
	db = l2
	goto aG
aI:
	dd = l2
	goto aJ
aL:
	dg = l2
	goto aM
aO:
	dj = l2
	goto aP
aT:
	ds = l2
	goto aU
bh:
	aN = g << 2
	if aN == 0 {
		goto bm
	}
	base.MemoryCopy(m, d, l2, aN)
bm:
	if b == g {
		goto a
	}
	ao = b - g
	eb = ao & 3
	cd = d + aN
	if 4294967292 < uint32(g-b) {
		ed = 0
		goto bn
	}
	X = cd
	ap = 0
	ce = at + bY
bo:
	ho = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ho
	ec = 4
	cf = 2
	hp = *(*int32)(unsafe.Add(a, uint32(aE+(ap^1073741822)<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(X+ec))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aE+(ap^1073741821)<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(aE+(ap^1073741820)<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = hr
	cg = ap + ec
	if ao&-4 != cg {
		X = X + 16
		ap = cg
		ce = ce + -16
		goto bo
	}
	if eb == 0 {
		goto bp
	}
	ed = cg
bn:
	ee = ed << 2
	ch = at - ee + bY
	ci = d + ee + aN
	ef = eb
bq:
	hs = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = hs
	eg = ef + -1
	if eg != 0 {
		ch = ch + -4
		ci = ci + 4
		ef = eg
		goto bq
	}
bp:
	if uint32(b) < uint32(g) {
		goto ak
	}
	if uint32(ao) < 33 {
		h = cd
		j = ao
		goto b
	}
	d = cd
	b = ao
	au = bD
	bn = 0
	goto g
a1:
	dN = 0
	goto a2
a5:
	dR = l2
	goto a6
a7:
	dT = l2
	goto a8
a9:
	dW = l2
	goto ba
bb:
	dZ = l2
	goto bc
bf:
	d8 = l2
	goto bg
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm | base.I64_extend_i32_u(c+8)
	hB = m.G1
	Fn217(m, hB+1881, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	hz = m.G2
	gj = base.I64_extend_i32_u(hz+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gj | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gj | base.I64_extend_i32_u(c+8)
	hA = m.G1
	Fn217(m, hA+1881, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	hx = m.G2
	gi = base.I64_extend_i32_u(hx+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gi | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gi | base.I64_extend_i32_u(c+8)
	hy = m.G1
	Fn217(m, hy+1824, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	n = l2 + j<<2
	iD = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2642(m, h, n, iD)
	a = m.M
	ez = 16
	eA = n + ez
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2642(m, h+ez, eA, iE)
	a = m.M
	eB = 28
	cj = n
	ck = l2
	cl = eA
	cm = l2 + eB
	cn = n + eB
	eC = 4
	co = n + 12
br:
	aP = *(*int32)(unsafe.Add(a, uint32(cl)))
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	if uint32(aQ) <= uint32(aP) {
		goto bs
	}
	aR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uint32(aQ) <= uint32(aR) {
		goto bt
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eF = 12
	cp = *(*int32)(unsafe.Add(a, uint32(eE+aR*eF)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(eE+aP*eF)+8))
	iF = base.B2i32(uint32(cp) < uint32(cq))
	if uint32(cp) < uint32(cq) {
		goto bu
	}
	eG = aR
bv:
	*(*int32)(unsafe.Add(a, uint32(ck))) = eG
	aS = *(*int32)(unsafe.Add(a, uint32(cn)))
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if uint32(aT) <= uint32(aS) {
		goto bw
	}
	aU = *(*int32)(unsafe.Add(a, uint32(co)))
	if uint32(aT) <= uint32(aU) {
		goto bx
	}
	eI = 2
	eJ = cj + base.B2i32(uint32(cq) <= uint32(cp))<<(uint(eI)%32)
	eK = cl + iF<<(uint(eI)%32)
	eL = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eM = 12
	aV = *(*int32)(unsafe.Add(a, uint32(eL+aU*eM)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(eL+aS*eM)+8))
	iG = base.B2i32(uint32(aV) < uint32(aW))
	if uint32(aV) < uint32(aW) {
		goto by
	}
	eN = aS
bz:
	*(*int32)(unsafe.Add(a, uint32(cm))) = eN
	eO = -4
	if uint32(aV) < uint32(aW) {
		goto bA
	}
	eP = 0
bB:
	eQ = co + eP
	if uint32(aW) <= uint32(aV) {
		goto bC
	}
	eR = 0
bD:
	eS = cn + eR
	eT = eC + -1
	if eT != 0 {
		cj = eJ
		ck = ck + 4
		cl = eK
		cm = cm + eO
		cn = eS
		eC = eT
		co = eQ
		goto br
	}
	if eJ != eQ+4 {
		goto m
	}
	if eK != eS+4 {
		goto m
	}
	eU = Y << 2
	eV = h + eU
	eW = n + 32
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2642(m, eV, eW, iL)
	a = m.M
	eX = n + 48
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2642(m, eV+16, eX, iM)
	a = m.M
	eY = l2 + eU
	cr = eW
	cs = eY
	ct = eX
	cu = eY + 28
	cv = n + 60
	eZ = 4
	cw = n + 44
bE:
	aX = *(*int32)(unsafe.Add(a, uint32(ct)))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	if uint32(aY) <= uint32(aX) {
		goto bF
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(aY) <= uint32(aZ) {
		goto bG
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	e2 = 12
	cx = *(*int32)(unsafe.Add(a, uint32(e1+aZ*e2)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(e1+aX*e2)+8))
	iN = base.B2i32(uint32(cx) < uint32(cy))
	if uint32(cx) < uint32(cy) {
		goto bH
	}
	e3 = aZ
bI:
	*(*int32)(unsafe.Add(a, uint32(cs))) = e3
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if uint32(a1) <= uint32(a0) {
		goto bJ
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if uint32(a1) <= uint32(a2) {
		goto bK
	}
	e5 = 2
	e6 = cr + base.B2i32(uint32(cy) <= uint32(cx))<<(uint(e5)%32)
	e7 = ct + iN<<(uint(e5)%32)
	e8 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e9 = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(e8+a2*e9)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e8+a0*e9)+8))
	iO = base.B2i32(uint32(a3) < uint32(a4))
	if uint32(a3) < uint32(a4) {
		goto bL
	}
	fa = a0
bM:
	*(*int32)(unsafe.Add(a, uint32(cu))) = fa
	fb = -4
	if uint32(a3) < uint32(a4) {
		goto bN
	}
	fc = 0
bO:
	fd = cw + fc
	if uint32(a4) <= uint32(a3) {
		goto bP
	}
	fe = 0
bQ:
	ff = cv + fe
	fg = eZ + -1
	if fg != 0 {
		cr = e6
		cs = cs + 4
		ct = e7
		cu = cu + fb
		cv = ff
		eZ = fg
		cw = fd
		goto bE
	}
	if e6 != fd+4 {
		goto n
	}
	if e7 != ff+4 {
		goto n
	}
	K = 8
	goto c
r:
	iB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = iC
	K = 1
	goto c
m:
	Fn2644(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	iK = m.G1
	Fn234(m, aU, aT, iK+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	iJ = m.G1
	Fn234(m, aS, aT, iJ+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	iI = m.G1
	Fn234(m, aR, aQ, iI+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	iH = m.G1
	Fn234(m, aP, aQ, iH+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	eG = aP
	goto bv
by:
	eN = aU
	goto bz
bA:
	eP = eO
	goto bB
bC:
	eR = -4
	goto bD
n:
	Fn2644(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	iS = m.G1
	Fn234(m, a2, a1, iS+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	iR = m.G1
	Fn234(m, a0, a1, iR+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	iQ = m.G1
	Fn234(m, aZ, aY, iQ+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	iP = m.G1
	Fn234(m, aX, aY, iP+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	e3 = aX
	goto bI
bL:
	fa = a2
	goto bM
bN:
	fc = fb
	goto bO
bP:
	fe = -4
	goto bQ
o:
	jd = m.G1
	je = m.G0
	gc = 32
	O = je - gc
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ga
	jf = m.G2
	gB = base.I64_extend_i32_u(jf+gc) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = gB | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = gB | base.I64_extend_i32_u(O+12)
	jg = m.G1
	Fn217(m, jg+1375, O+16, jd+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i9 = m.G1
	ja = m.G0
	f9 = 32
	N = ja - f9
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f7
	jb = m.G2
	gA = base.I64_extend_i32_u(jb+f9) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = gA | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gA | base.I64_extend_i32_u(N+12)
	jc = m.G1
	Fn217(m, jc+1375, N+16, i9+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i5 = m.G1
	i6 = m.G0
	f6 = 32
	L = i6 - f6
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f5
	i7 = m.G2
	gz = base.I64_extend_i32_u(i7+f6) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gz | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gz | base.I64_extend_i32_u(L+12)
	i8 = m.G1
	Fn217(m, i8+1375, L+16, i5+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fp = l2 + fo
	goto x
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(fn+-8)))
	if uint32(Z) <= uint32(a7) {
		ga = a7
		gb = Z
		goto o
	}
	fo = a6 + -4
	iU = *(*int32)(unsafe.Add(a, uint32(cz+a7*12)+8))
	if uint32(iU) < uint32(fl) {
		fm = a7
		a6 = fo
		goto v
	}
	goto bR
bS:
	fC = a8 + fB
	goto D
C:
	bb = *(*int32)(unsafe.Add(a, uint32(fA+-8)))
	if uint32(aa) <= uint32(bb) {
		ga = bb
		gb = aa
		goto o
	}
	fB = ba + -4
	iW = *(*int32)(unsafe.Add(a, uint32(cC+bb*12)+8))
	if uint32(iW) < uint32(fy) {
		fz = bb
		ba = fB
		goto B
	}
	goto bS
f:
	Fn2644(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	i4 = m.G1
	Fn234(m, bh, bg, i4+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	i3 = m.G1
	Fn234(m, bf, bg, i3+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	i2 = m.G1
	Fn234(m, be, bd, i2+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	i1 = m.G1
	Fn234(m, bc, bd, i1+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fN = bc
	goto I
L:
	fT = bh
	goto M
N:
	fV = fU
	goto O
P:
	fX = -4
	goto Q
S:
	f0 = P
	goto T
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bI, h, w, ax, ay, az, aA, aB, l, aC, aD, aE, x, d, y, aF int32
	var aG, z, f, b, Q, bJ, n, R, aH, aI, S, T, bK, U, aJ, V int32
	var aK, A, o, aL, aM, B, aN, aO, W, aP, aQ, aR, aS, X, aT, C int32
	var p, aU, aV, D, aW, aX, Y, aY, aZ, a0, g, a1, Z, a2, q, r int32
	var a3, a4, a5, a6, a7, s, a8, a9, ba, aa, bb, bc, E, bd, ab, ac int32
	var be, t, ad, F, bL, ae, bf, c, e, G, i, bg, bh, af, bM, bi int32
	var ag, ah, bj, H, j, k, I, bN, bO, ai, aj, bk, bl, ak, bP, bQ int32
	var J, al, am, K, bm, u, v, L, bn, bo, bp, bq, bR, bS, br, an int32
	var ao, bs, bt, ap, bu, bT, bU, N, aq, bv, ar, as, at, O, au, bw int32
	var bx, av, by, bz, bA, aw, P, bB, bC int32
	var bD, bE, bF, bG, bV, bW, bX, bY, bH, bZ, b0, b1, b2 int64
	_ = bM
	bI = m.G0
	h = bI - 336
	m.G0 = h
	bD = 4611686018427387904
	bE = base.I64_extend_i32_u(l1)
	bF = base.I64_div_u_s(bD, bE)
	if uint32(l1) < 4097 {
		goto i
	}
	w = 1
	ax = base.I32_clz(l1|w) ^ 31
	ay = ax - int32(uint32(ax)>>(uint(w)%32))
	l = int32(uint32(int32(int64(w<<(uint(ay)%32))+int64(int32(uint32(l1)>>(uint(ay)%32))))) >> (uint(w) % 32))
j:
	bG = bF + base.I64_extend_i32_u(base.B2i32(bF*bE != bD))
	aC = l0 + -16
	aD = l0 + 44
	aE = 0
	x = 1
	d = aE
	y = aE
k:
	aF = 0
	aG = base.B2i32(uint32(d) < uint32(l1))
	if aG == aF {
		ab = aF
		ac = 1
		goto l
	}
	z = d << 4
	f = l0 + z
	b = l1 - d
	if uint32(b) < uint32(l) {
		goto c
	}
	if 2 <= uint32(b) {
		goto m
	}
	s = b
a:
	a8 = 1
	E = s<<(uint(a8)%32) | a8
d:
	bd = 1
	bH = base.I64_extend_i32_u(d)
	ab = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(E)>>(uint(bd)%32))+d)+bH)*bG ^ (base.I64_extend_i32_u(d-int32(uint32(x)>>(uint(bd)%32)))+bH)*bG))
	ac = E
l:
	if uint32(y) < 2 {
		bz = x
		bA = y
		goto e
	}
	be = d << 4
	t = x
	ad = y
n:
	F = ad + -1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+F))))
	if uint32(bL) < uint32(ab) {
		bz = t
		bA = ad
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+4+F<<2)))
	bf = 1
	c = int32(uint32(ae) >> (uint(bf) % 32))
	e = int32(uint32(t) >> (uint(bf) % 32))
	G = c + e
	if uint32(l3) < uint32(G) {
		goto o
	}
	if (ae|t)&1 == 0 {
		goto p
	}
o:
	i = l0 + (d-G)<<4
	if ae&1 == 0 {
		goto q
	}
r:
	if t&1 != 0 {
		goto s
	}
	bh = 1
	Fn3191(m, i+c<<4, e, l2, l3, base.I32_clz(e|bh)<<(uint(bh)%32)^62, 0)
	a = m.M
s:
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(e) {
		goto t
	}
	af = e
u:
	if uint32(l3) < uint32(af) {
		goto b
	}
	bM = base.B2i32(uint32(e) < uint32(c))
	bi = 4
	ag = i + c<<(uint(bi)%32)
	ah = af << (uint(bi) % 32)
	if ah == 0 {
		goto v
	}
	if uint32(e) < uint32(c) {
		goto w
	}
	bj = i
x:
	base.MemoryCopy(m, l2, bj, ah)
v:
	H = l2 + ah
	if uint32(e) < uint32(c) {
		goto y
	}
	j = ag
	k = l2
	I = i
z:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ai) < uint32(aj) {
		goto A
	}
	bk = aj
B:
	bl = m.Env.Memcmp(m, bN, bO, bk)
	a = m.M
	if bl != 0 {
		goto C
	}
	ak = ai - aj
D:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if ak != 0 {
		goto E
	}
	J = base.B2i32(uint32(bP) < uint32(bQ))
F:
	if J != 0 {
		goto G
	}
	al = k
H:
	bZ = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(I))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = b0
	am = I + 16
	K = k + (J^1)<<4
	if K == H {
		at = H
		O = K
		au = am
		goto f
	}
	bm = j + J<<4
	if bm != l0+be {
		j = bm
		k = K
		I = am
		goto z
	}
	at = H
	O = K
	au = am
f:
	bw = at - O
	if bw == 0 {
		goto b
	}
	base.MemoryCopy(m, au, O, bw)
b:
	bx = 1
	av = G<<(uint(bx)%32) | bx
I:
	by = 1
	if uint32(by) < uint32(F) {
		t = av
		ad = F
		goto n
	}
	aw = av
	P = by
J:
	*(*uint8)(unsafe.Add(a, uint32(h+270+P))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(h+4+P<<2))) = aw
	if aG == 0 {
		goto g
	}
	bB = 1
	x = ac
	d = int32(uint32(ac)>>(uint(bB)%32)) + d
	y = P + bB
	goto k
i:
	az = l1 - int32(uint32(l1)>>1)
	aA = 64
	if uint32(az) < uint32(aA) {
		goto K
	}
	aB = aA
L:
	l = aB
	goto j
K:
	aB = az
	goto L
g:
	if aw&1 != 0 {
		goto M
	}
	bC = 1
	Fn3191(m, l0, l1, l2, l3, base.I32_clz(l1|bC)<<(uint(bC)%32)^62, 0)
	a = m.M
M:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto N
	}
	if uint32(l) < uint32(b) {
		goto O
	}
	a9 = b
P:
	E = a9 << 1
	goto d
m:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(n) < uint32(R) {
		goto Q
	}
	aH = R
R:
	aI = m.Env.Memcmp(m, Q, bJ, aH)
	a = m.M
	if aI != 0 {
		goto S
	}
	S = n - R
T:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if S != 0 {
		goto U
	}
	U = base.B2i32(uint32(T) < uint32(bK))
V:
	if U != 0 {
		goto W
	}
	aJ = 2
	if b == aJ {
		s = aJ
		goto a
	}
	V = 2
	aK = Q
	A = n
	o = aD + z
	aL = T
X:
	aM = *(*int32)(unsafe.Add(a, uint32(o+-8)))
	B = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	if uint32(B) < uint32(A) {
		goto Y
	}
	aN = A
Z:
	aO = m.Env.Memcmp(m, aM, aK, aN)
	a = m.M
	if aO != 0 {
		goto aa
	}
	W = B - A
ab:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W != 0 {
		goto ac
	}
	aQ = base.B2i32(uint32(aP) < uint32(aL&255))
ad:
	if aQ != 0 {
		g = V
		goto h
	}
	aR = V + 1
	if b != aR {
		V = aR
		aK = aM
		A = B
		o = o + 16
		aL = aP
		goto X
	}
ae:
	g = b
h:
	if uint32(g) < uint32(l) {
		goto c
	}
	if U == 0 {
		s = g
		goto a
	}
	a1 = int32(uint32(g) >> 1)
	if a1 == 0 {
		s = g
		goto a
	}
	Z = g
	a2 = a1
af:
	q = f
	r = aC + (Z<<4 + z)
	a3 = a2
ag:
	bV = *(*int64)(unsafe.Add(a, uint32(q)))
	bW = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bW
	*(*int64)(unsafe.Add(a, uint32(r))) = bV
	a4 = 8
	a5 = q + a4
	bX = *(*int64)(unsafe.Add(a, uint32(a5)))
	a6 = r + a4
	bY = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = bY
	*(*int64)(unsafe.Add(a, uint32(a6))) = bX
	a7 = a3 + -1
	if a7 != 0 {
		q = q + 16
		r = r + -16
		a3 = a7
		goto ag
	}
	s = Z
	goto a
W:
	aS = 2
	if b == aS {
		Z = aS
		a2 = 1
		goto af
	}
	X = 2
	aT = Q
	C = n
	p = aD + z
	aU = T
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	D = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	if uint32(D) < uint32(C) {
		goto ai
	}
	aW = C
aj:
	aX = m.Env.Memcmp(m, aV, aT, aW)
	a = m.M
	if aX != 0 {
		goto ak
	}
	Y = D - C
al:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != 0 {
		goto am
	}
	aZ = base.B2i32(uint32(aY) < uint32(aU&255))
an:
	if aZ != 1 {
		g = X
		goto h
	}
	a0 = X + 1
	if b != a0 {
		X = a0
		aT = aV
		C = D
		p = p + 16
		aU = aY
		goto ah
	}
	goto ae
Q:
	aH = n
	goto R
S:
	S = aI
	goto T
U:
	U = base.B2i32(S < 0)
	goto V
Y:
	aN = B
	goto Z
aa:
	W = aO
	goto ab
ac:
	aQ = base.B2i32(W < 0)
	goto ad
ai:
	aW = D
	goto aj
ak:
	Y = aX
	goto al
am:
	aZ = base.B2i32(Y < 0)
	goto an
N:
	ba = 32
	if uint32(b) < uint32(ba) {
		goto ao
	}
	aa = ba
ap:
	bb = 0
	Fn3191(m, f, aa, l2, l3, bb, bb)
	a = m.M
	bc = 1
	E = aa<<(uint(bc)%32) | bc
	goto d
O:
	a9 = l
	goto P
ao:
	aa = b
	goto ap
e:
	aw = bz
	P = bA
	goto J
q:
	bg = 1
	Fn3191(m, i, c, l2, l3, base.I32_clz(c|bg)<<(uint(bg)%32)^62, 0)
	a = m.M
	goto r
p:
	av = G << 1
	goto I
t:
	af = c
	goto u
w:
	bj = ag
	goto x
y:
	u = ag
	v = H
	L = aC + be
aq:
	bn = -16
	bo = u + bn
	bp = v + bn
	bq = -12
	bR = *(*int32)(unsafe.Add(a, uint32(v+bq)))
	bS = *(*int32)(unsafe.Add(a, uint32(u+bq)))
	br = -8
	an = *(*int32)(unsafe.Add(a, uint32(v+br)))
	ao = *(*int32)(unsafe.Add(a, uint32(u+br)))
	if uint32(an) < uint32(ao) {
		goto ar
	}
	bs = ao
as:
	bt = m.Env.Memcmp(m, bR, bS, bs)
	a = m.M
	if bt != 0 {
		goto at
	}
	ap = an - ao
au:
	bu = -4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(v+bu))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(u+bu))))
	if ap != 0 {
		goto av
	}
	N = base.B2i32(uint32(bT) < uint32(bU))
aw:
	if N != 0 {
		goto ax
	}
	aq = bp
ay:
	b1 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(L))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b2
	bv = 4
	ar = bp + N<<(uint(bv)%32)
	as = bo + (N^1)<<(uint(bv)%32)
	if as == i {
		goto az
	}
	if ar != l2 {
		u = as
		v = ar
		L = L + -16
		goto aq
	}
az:
	at = ar
	O = l2
	au = as
	goto f
A:
	bk = ai
	goto B
C:
	ak = bl
	goto D
E:
	J = base.B2i32(ak < 0)
	goto F
G:
	al = j
	goto H
ar:
	bs = an
	goto as
at:
	ap = bt
	goto au
av:
	N = base.B2i32(ap < 0)
	goto aw
ax:
	aq = bo
	goto ay
	goto g
}
func Fn3191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ej, E, bT, d, b, P, F, aj, G, H, ek, bU, bV, w, x, bW int32
	var bX, ak, bY, bZ, al, b0, y, b1, b2, am, b3, b4, b5, b6, an, b7 int32
	var b8, e, ao, b9, el, em, ap, aq, ca, cb, ar, en, eo, cc, cd, as int32
	var at, Q, I, J, ce, cf, cg, ch, au, av, aw, R, f, ep, S, ci int32
	var ax, h, cj, ck, ay, eq, T, az, cl, cm, er, cn, aA, co, cp, aB int32
	var es, aC, cq, cr, cs, et, ct, aD, cu, cv, aE, eu, aF, cw, cx, cy int32
	var ev, cz, aG, cA, cB, aH, ew, aI, cC, cD, cE, cF, aJ, cG, aK, U int32
	var aL, cH, aM, z, cI, aN, ex, ey, cJ, aO, aP, cK, cL, aQ, ez, eA int32
	var aR, cM, cN, cO, aS, i, V, cP, cQ, cR, W, aT, cS, A, X, aU int32
	var cT, aV, aW, cU, cV, cW, cX, aX, aY, Y, K, L, cY, cZ, c0, c1 int32
	var aZ, a0, a1, Z, aa, g, eB, j, c2, a2, c3, c4, a3, ab, eC, a4 int32
	var c5, c6, eD, c7, a5, c8, c9, a6, eE, a7, da, db, dc, eF, dd, a8 int32
	var de, df, a9, eG, ba, dg, dh, di, eH, dj, bb, dk, dl, bc, eI, bd int32
	var dm, dn, do, dp, be, dq, ac, bf, bg, dr, B, bh, ds, bi, eJ, eK int32
	var bj, dt, bk, du, dv, bl, eL, eM, bm, dw, dx, dy, bn, ad, k, dz int32
	var dA, bo, N, ae, bp, C, af, dB, bq, br, dC, dD, dE, eN, ag, eO int32
	var c, eP, eQ, eR, eS, eT, eU, eV, dF, eW, q, eX, l, p, D, dG int32
	var dH, bs, bt, dI, O, bu, bv, dJ, dK, dL, r, dM, bw, bx, dN, s int32
	var by, bz, eY, u, bA, dO, dP, bB, bC, eZ, dQ, dR, e0, ah, n, dS int32
	var dT, e1, bD, dU, dV, bE, e2, dW, dX, dY, e3, e4, dZ, d0, d1, bF int32
	var bG, bH, bI, bJ, d2, t, bK, bL, e5, v, bM, d3, d4, bN, bO, e6 int32
	var d5, d6, e7, bP, bQ, o, d7, d8, e8, bR, d9, ea, bS, e9, eb, ec int32
	var ed, fa, fb, ee int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, ai, ef, eg, fO, fP, fQ, fR, fS, eh, fT int64
	var fU, fV, ei, fW, fX int64
	ej = m.G0
	E = ej - 16
	m.G0 = E
	if 33 <= uint32(l1) {
		goto i
	}
	l = l0
	p = l1
b:
	if uint32(p) < 2 {
		goto a
	}
	D = int32(uint32(p) >> 1)
	if 15 < uint32(p) {
		goto j
	}
	dG = 4
	dH = D << (uint(dG) % 32)
	bs = l2 + dH
	bt = l + dH
	if uint32(p) <= 7 {
		goto k
	}
	Fn3193(m, l, l2)
	a = m.M
	Fn3193(m, bt, bs)
	a = m.M
	r = dG
c:
	dM = p - D
	if uint32(D) <= uint32(r) {
		goto l
	}
	bw = r
	bx = r << 4
m:
	dN = bw << 4
	s = l2 + dN
	by = l + dN
	fS = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fS
	eh = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = eh
	bz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(s+-12)))
	u = base.I32_wrap_i64(eh)
	bA = *(*int32)(unsafe.Add(a, uint32(s+-8)))
	if uint32(u) < uint32(bA) {
		goto n
	}
	dO = bA
o:
	dP = m.Env.Memcmp(m, bz, eY, dO)
	a = m.M
	if dP != 0 {
		goto p
	}
	bB = u - bA
q:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+-4))))
	if bB != 0 {
		goto r
	}
	dQ = base.B2i32(uint32(bC) < uint32(eZ))
s:
	if dQ != 1 {
		goto t
	}
	dR = by + 13
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = bx
u:
	n = l2 + ah
	dS = n + -16
	fT = *(*int64)(unsafe.Add(a, uint32(dS)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fU
	if ah == 16 {
		goto v
	}
	dT = ah + -16
	e1 = *(*int32)(unsafe.Add(a, uint32(n+-28)))
	bD = *(*int32)(unsafe.Add(a, uint32(n+-24)))
	if uint32(u) < uint32(bD) {
		goto w
	}
	dU = bD
x:
	dV = m.Env.Memcmp(m, bz, e1, dU)
	a = m.M
	if dV != 0 {
		goto y
	}
	bE = u - bD
z:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+-20))))
	if bE != 0 {
		goto A
	}
	dW = base.B2i32(uint32(bC) < uint32(e2))
B:
	if dW != 0 {
		ah = dT
		goto u
	}
	dX = l2 + dT
C:
	*(*int32)(unsafe.Add(a, uint32(dX))) = e0
	*(*uint8)(unsafe.Add(a, uint32(n+-4))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(n+-8))) = u
	*(*int32)(unsafe.Add(a, uint32(n+-12))) = bz
	dY = n + -3
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	*(*uint16)(unsafe.Add(a, uint32(dY))) = uint16(e3)
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+2)))
	*(*uint8)(unsafe.Add(a, uint32(dY)+2)) = uint8(e4)
t:
	dZ = bw + 1
	if dZ != D {
		bw = dZ
		bx = bx + 16
		goto m
	}
l:
	if uint32(dM) <= uint32(r) {
		goto D
	}
	d0 = 4
	d1 = D << (uint(d0) % 32)
	bF = r << (uint(d0) % 32)
	bG = l2 + d1
	bH = r
	bI = 16
	bJ = bG
E:
	d2 = bH << 4
	t = bG + d2
	bK = l + d1 + d2
	fV = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(t))) = fV
	ei = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ei
	bL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(t+-12)))
	v = base.I32_wrap_i64(ei)
	bM = *(*int32)(unsafe.Add(a, uint32(t+-8)))
	if uint32(v) < uint32(bM) {
		goto F
	}
	d3 = bM
G:
	d4 = m.Env.Memcmp(m, bL, e5, d3)
	a = m.M
	if d4 != 0 {
		goto H
	}
	bN = v - bM
I:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+-4))))
	if bN != 0 {
		goto J
	}
	d5 = base.B2i32(uint32(bO) < uint32(e6))
K:
	if d5 != 1 {
		goto L
	}
	d6 = bK + 13
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	bP = bJ
	bQ = bI
M:
	o = bP + bF
	d7 = o + -16
	fW = *(*int64)(unsafe.Add(a, uint32(d7)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fX
	if bF == bQ {
		goto N
	}
	d8 = bP + -16
	e8 = *(*int32)(unsafe.Add(a, uint32(o+-28)))
	bR = *(*int32)(unsafe.Add(a, uint32(o+-24)))
	if uint32(v) < uint32(bR) {
		goto O
	}
	d9 = bR
P:
	ea = m.Env.Memcmp(m, bL, e8, d9)
	a = m.M
	if ea != 0 {
		goto Q
	}
	bS = v - bR
R:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(o+-20))))
	if bS != 0 {
		goto S
	}
	eb = base.B2i32(uint32(bO) < uint32(e9))
T:
	if eb != 0 {
		bP = d8
		bQ = bQ + 16
		goto M
	}
	ec = d8 + bF
U:
	*(*int32)(unsafe.Add(a, uint32(ec))) = e7
	*(*uint8)(unsafe.Add(a, uint32(o+-4))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(o+-8))) = v
	*(*int32)(unsafe.Add(a, uint32(o+-12))) = bL
	ed = o + -3
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+2)))
	*(*uint8)(unsafe.Add(a, uint32(ed)+2)) = uint8(fb)
L:
	ee = bH + 1
	if ee != dM {
		bH = ee
		bI = bI + -16
		bJ = bJ + 16
		goto E
	}
D:
	Fn3194(m, l2, p, l)
	a = m.M
a:
	m.G0 = E + 16
	return
i:
	bT = l2 + -16
	d = l0
	b = l1
	P = l4
	F = l5
d:
	if P != 0 {
		goto V
	}
	Fn3190(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dF = m.G1
	eW = m.G0
	q = eW - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dF + 210882
	eX = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(eX)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = dF + 534332
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn2771(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eN = m.G1
	ag = eN + 534348
	eO = m.G0
	c = eO - 32
	m.G0 = c
	if uint32(b) < uint32(k) {
		goto Y
	}
	if uint32(b) < uint32(b) {
		goto Z
	}
	eP = m.G2
	ai = base.I64_extend_i32_u(eP+32) << 32
	if uint32(k) <= uint32(b) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai | base.I64_extend_i32_u(c+8)
	eQ = m.G1
	Fn217(m, eQ+1206, c+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aj = int32(uint32(b) >> 3)
	G = d + aj*112
	H = d + aj<<6
	if uint32(b) < 64 {
		goto ab
	}
	ek = Fn3192(m, d, H, G, aj)
	a = m.M
	e = ek
f:
	ao = P + -1
	fc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fd
	b9 = int32(uint32(e-d) >> 4)
	if F == 0 {
		goto ac
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)+4))
	em = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ap) < uint32(aq) {
		goto ad
	}
	ca = aq
ae:
	cb = m.Env.Memcmp(m, el, em, ca)
	a = m.M
	if cb != 0 {
		goto af
	}
	ar = ap - aq
ag:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ar != 0 {
		goto ah
	}
	cc = base.B2i32(uint32(en) < uint32(eo))
ai:
	if cc != 1 {
		goto g
	}
ac:
	if uint32(l3) < uint32(b) {
		goto e
	}
	cd = b << 4
	as = l2 + cd
	at = 0
	Q = as
	I = d
	J = b9
aj:
	ce = J + -3
	if uint32(J) < uint32(ce) {
		goto ak
	}
	cf = ce
al:
	cg = d + cf<<4
	if uint32(I) < uint32(cg) {
		goto am
	}
	aK = at
	U = I
	aL = Q
an:
	cH = d + J<<4
	if uint32(cH) <= uint32(U) {
		i = aK
		V = U
		cP = aL
		goto ao
	}
	aM = aK
	z = U
	cI = aL
ap:
	aN = cI + -16
	ex = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = z + 8
	aO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aO) < uint32(aP) {
		goto aq
	}
	cK = aP
ar:
	cL = m.Env.Memcmp(m, ex, ey, cK)
	a = m.M
	if cL != 0 {
		goto as
	}
	aQ = aO - aP
at:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(z+12))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aQ != 0 {
		goto au
	}
	aR = base.B2i32(uint32(ez) < uint32(eA))
av:
	if aR != 0 {
		goto aw
	}
	cM = aN
ax:
	cN = cM + aM<<4
	fm = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(cN))) = fn
	cO = aM + aR
	aS = z + 16
	if uint32(aS) < uint32(cH) {
		aM = cO
		z = aS
		cI = aN
		goto ap
	}
	i = cO
	V = aS
	cP = aN
ao:
	if J == b {
		goto ay
	}
	cQ = cP + -16
	cR = cQ + i<<4
	fo = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = fp
	at = i
	Q = cQ
	I = V + 16
	J = b
	goto aj
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(w) < uint32(x) {
		goto az
	}
	bW = x
aA:
	bX = m.Env.Memcmp(m, bU, bV, bW)
	a = m.M
	if bX != 0 {
		goto aB
	}
	ak = w - x
aC:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	if ak != 0 {
		goto aD
	}
	al = base.B2i32(uint32(bY) < uint32(bZ))
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	y = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(w) < uint32(y) {
		goto aF
	}
	b1 = y
aG:
	b2 = m.Env.Memcmp(m, bU, b0, b1)
	a = m.M
	if b2 != 0 {
		goto aH
	}
	am = w - y
aI:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if am != 0 {
		goto aJ
	}
	b4 = base.B2i32(uint32(bY) < uint32(b3))
aK:
	if al != b4 {
		e = d
		goto f
	}
	if uint32(x) < uint32(y) {
		goto aL
	}
	b5 = y
aM:
	b6 = m.Env.Memcmp(m, bV, b0, b5)
	a = m.M
	if b6 != 0 {
		goto aN
	}
	an = x - y
aO:
	if an != 0 {
		goto aP
	}
	b7 = base.B2i32(uint32(bZ) < uint32(b3))
aQ:
	if al^b7 != 0 {
		goto aR
	}
	b8 = H
aS:
	e = b8
	goto f
az:
	bW = w
	goto aA
aB:
	ak = bX
	goto aC
aD:
	al = base.B2i32(ak < 0)
	goto aE
aF:
	b1 = w
	goto aG
aH:
	am = b2
	goto aI
aJ:
	b4 = base.B2i32(am < 0)
	goto aK
aL:
	b5 = x
	goto aM
aN:
	an = b6
	goto aO
aP:
	b7 = base.B2i32(an < 0)
	goto aQ
aR:
	b8 = G
	goto aS
g:
	if uint32(l3) < uint32(b) {
		goto e
	}
	cX = b << 4
	aX = l2 + cX
	aY = 0
	Y = aX
	K = d
	L = b9
aT:
	cY = L + -3
	if uint32(L) < uint32(cY) {
		goto aU
	}
	cZ = cY
aV:
	c0 = d + cZ<<4
	if uint32(K) < uint32(c0) {
		goto aW
	}
	ac = K
	bf = aY
	bg = Y
aX:
	dr = d + L<<4
	if uint32(dr) <= uint32(ac) {
		ad = ac
		k = bf
		dz = bg
		goto aY
	}
	B = ac
	bh = bf
	ds = bg
aZ:
	bi = ds + -16
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dt = B + 8
	bk = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(bj) < uint32(bk) {
		goto a0
	}
	du = bk
a1:
	dv = m.Env.Memcmp(m, eJ, eK, du)
	a = m.M
	if dv != 0 {
		goto a2
	}
	bl = bj - bk
a3:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(B+12))))
	if bl != 0 {
		goto a4
	}
	bm = base.B2i32(uint32(eM) <= uint32(eL))
a5:
	if bm != 0 {
		goto a6
	}
	dw = bi
a7:
	dx = dw + bh<<4
	fE = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(dx))) = fF
	dy = bh + bm
	bn = B + 16
	if uint32(bn) < uint32(dr) {
		B = bn
		bh = dy
		ds = bi
		goto aZ
	}
	ad = bn
	k = dy
	dz = bi
aY:
	if L == b {
		goto a8
	}
	dA = l2 + k<<4
	fG = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = fH
	aY = k + 1
	Y = dz + -16
	K = ad + 16
	L = b
	goto aT
ad:
	ca = ap
	goto ae
af:
	ar = cb
	goto ag
ah:
	cc = base.B2i32(ar < 0)
	goto ai
ay:
	W = i << 4
	if W == 0 {
		goto a9
	}
	base.MemoryCopy(m, d, l2, W)
a9:
	aT = b - i
	if b == i {
		goto h
	}
	cS = d + W
	if b == i+1 {
		aW = 0
		goto ba
	}
	A = cS
	X = bT + cd
	aU = 0
bb:
	fq = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(A))) = fr
	cT = as + (aU^268435454)<<4
	fs = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(A+16))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(cT+8)))
	*(*int64)(unsafe.Add(a, uint32(A+24))) = ft
	aV = aU + 2
	if aT&-2 != aV {
		A = A + 32
		X = X + -32
		aU = aV
		goto bb
	}
	if aT&1 == 0 {
		goto h
	}
	aW = aV
ba:
	cU = 4
	cV = cS + aW<<(uint(cU)%32)
	cW = as + (aW^-1)<<(uint(cU)%32)
	fu = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = fv
h:
	if i == 0 {
		goto g
	}
	if uint32(b) < uint32(i) {
		goto W
	}
	Fn3191(m, d+W, aT, l2, l3, ao, E)
	a = m.M
	if uint32(i) < 33 {
		l = d
		p = i
		goto b
	}
	b = i
	P = ao
	goto d
am:
	ch = 0
	au = at
	av = ch
	aw = ch
bc:
	R = Q + aw
	f = I + av
	ep = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = f + 8
	ax = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ax) < uint32(h) {
		goto bd
	}
	cj = h
be:
	ck = m.Env.Memcmp(m, ep, S, cj)
	a = m.M
	if ck != 0 {
		goto bf
	}
	ay = ax - h
bg:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ay != 0 {
		goto bh
	}
	az = base.B2i32(uint32(eq) < uint32(T))
bi:
	if az != 0 {
		goto bj
	}
	cl = R + -16
bk:
	cm = cl + au<<4
	fe = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(cm))) = ff
	er = *(*int32)(unsafe.Add(a, uint32(f+20)))
	cn = f + 24
	aA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(aA) < uint32(h) {
		goto bl
	}
	co = h
bm:
	cp = m.Env.Memcmp(m, er, S, co)
	a = m.M
	if cp != 0 {
		goto bn
	}
	aB = aA - h
bo:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(f+28))))
	if aB != 0 {
		goto bp
	}
	aC = base.B2i32(uint32(es) < uint32(T))
bq:
	if aC != 0 {
		goto br
	}
	cq = R + -32
bs:
	cr = au + az
	cs = cq + cr<<4
	fg = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(cs))) = fh
	et = *(*int32)(unsafe.Add(a, uint32(f+36)))
	ct = f + 40
	aD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if uint32(aD) < uint32(h) {
		goto bt
	}
	cu = h
bu:
	cv = m.Env.Memcmp(m, et, S, cu)
	a = m.M
	if cv != 0 {
		goto bv
	}
	aE = aD - h
bw:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f+44))))
	if aE != 0 {
		goto bx
	}
	aF = base.B2i32(uint32(eu) < uint32(T))
by:
	if aF != 0 {
		goto bz
	}
	cw = R + -48
bA:
	cx = cr + aC
	cy = cw + cx<<4
	fi = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(f+32)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = fj
	ev = *(*int32)(unsafe.Add(a, uint32(f+52)))
	cz = f + 56
	aG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if uint32(aG) < uint32(h) {
		goto bB
	}
	cA = h
bC:
	cB = m.Env.Memcmp(m, ev, S, cA)
	a = m.M
	if cB != 0 {
		goto bD
	}
	aH = aG - h
bE:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f+60))))
	if aH != 0 {
		goto bF
	}
	aI = base.B2i32(uint32(ew) < uint32(T))
bG:
	if aI != 0 {
		goto bH
	}
	cC = R + -64
bI:
	cD = cx + aF
	cE = cC + cD<<4
	fk = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(f+48)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = fl
	cF = cD + aI
	aJ = av + 64
	cG = I + aJ
	if uint32(cG) < uint32(cg) {
		au = cF
		av = aJ
		aw = aw + -64
		goto bc
	}
	aK = cF
	U = cG
	aL = Q - aJ
	goto an
ak:
	cf = 0
	goto al
bd:
	cj = ax
	goto be
bf:
	ay = ck
	goto bg
bh:
	az = base.B2i32(ay < 0)
	goto bi
bj:
	cl = l2
	goto bk
bl:
	co = aA
	goto bm
bn:
	aB = cp
	goto bo
bp:
	aC = base.B2i32(aB < 0)
	goto bq
br:
	cq = l2
	goto bs
bt:
	cu = aD
	goto bu
bv:
	aE = cv
	goto bw
bx:
	aF = base.B2i32(aE < 0)
	goto by
bz:
	cw = l2
	goto bA
bB:
	cA = aG
	goto bC
bD:
	aH = cB
	goto bE
bF:
	aI = base.B2i32(aH < 0)
	goto bG
bH:
	cC = l2
	goto bI
aq:
	cK = aO
	goto ar
as:
	aQ = cL
	goto at
au:
	aR = base.B2i32(aQ < 0)
	goto av
aw:
	cM = l2
	goto ax
a8:
	bo = k << 4
	if bo == 0 {
		goto bJ
	}
	base.MemoryCopy(m, d, l2, bo)
bJ:
	if b == k {
		goto a
	}
	N = b - k
	ae = d + bo
	if b == k+1 {
		br = 0
		goto bK
	}
	bp = 0
	C = ae
	af = bT + cX
bL:
	fI = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(C))) = fJ
	dB = aX + (bp^268435454)<<4
	fK = *(*int64)(unsafe.Add(a, uint32(dB)))
	*(*int64)(unsafe.Add(a, uint32(C+16))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(dB+8)))
	*(*int64)(unsafe.Add(a, uint32(C+24))) = fL
	bq = bp + 2
	if N&-2 != bq {
		bp = bq
		C = C + 32
		af = af + -32
		goto bL
	}
	if N&1 == 0 {
		goto bM
	}
	br = bq
bK:
	dC = 4
	dD = ae + br<<(uint(dC)%32)
	dE = aX + (br^-1)<<(uint(dC)%32)
	fM = *(*int64)(unsafe.Add(a, uint32(dE)+8))
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(dD))) = fN
bM:
	if uint32(b) < uint32(k) {
		goto X
	}
	if uint32(N) < 33 {
		l = ae
		p = N
		goto b
	}
	d = ae
	b = N
	P = ao
	F = 0
	goto d
aW:
	c1 = 0
	aZ = c1
	a0 = aY
	a1 = c1
bN:
	Z = Y + a1
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = K + aZ
	eB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c2 = g + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(j) < uint32(a2) {
		goto bO
	}
	c3 = a2
bP:
	c4 = m.Env.Memcmp(m, aa, eB, c3)
	a = m.M
	if c4 != 0 {
		goto bQ
	}
	a3 = j - a2
bR:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if a3 != 0 {
		goto bS
	}
	a4 = base.B2i32(uint32(eC) <= uint32(ab))
bT:
	if a4 != 0 {
		goto bU
	}
	c5 = Z + -16
bV:
	c6 = c5 + a0<<4
	fw = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c6))) = fx
	eD = *(*int32)(unsafe.Add(a, uint32(g+20)))
	c7 = g + 24
	a5 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if uint32(j) < uint32(a5) {
		goto bW
	}
	c8 = a5
bX:
	c9 = m.Env.Memcmp(m, aa, eD, c8)
	a = m.M
	if c9 != 0 {
		goto bY
	}
	a6 = j - a5
bZ:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g+28))))
	if a6 != 0 {
		goto b0
	}
	a7 = base.B2i32(uint32(eE) <= uint32(ab))
b1:
	if a7 != 0 {
		goto b2
	}
	da = Z + -32
b3:
	db = a0 + a4
	dc = da + db<<4
	fy = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = fz
	eF = *(*int32)(unsafe.Add(a, uint32(g+36)))
	dd = g + 40
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(j) < uint32(a8) {
		goto b4
	}
	de = a8
b5:
	df = m.Env.Memcmp(m, aa, eF, de)
	a = m.M
	if df != 0 {
		goto b6
	}
	a9 = j - a8
b7:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(g+44))))
	if a9 != 0 {
		goto b8
	}
	ba = base.B2i32(uint32(eG) <= uint32(ab))
b9:
	if ba != 0 {
		goto ca
	}
	dg = Z + -48
cb:
	dh = db + a7
	di = dg + dh<<4
	fA = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(g+32)))
	*(*int64)(unsafe.Add(a, uint32(di))) = fB
	eH = *(*int32)(unsafe.Add(a, uint32(g+52)))
	dj = g + 56
	bb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(j) < uint32(bb) {
		goto cc
	}
	dk = bb
cd:
	dl = m.Env.Memcmp(m, aa, eH, dk)
	a = m.M
	if dl != 0 {
		goto ce
	}
	bc = j - bb
cf:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g+60))))
	if bc != 0 {
		goto cg
	}
	bd = base.B2i32(uint32(eI) <= uint32(ab))
ch:
	if bd != 0 {
		goto ci
	}
	dm = Z + -64
cj:
	dn = dh + ba
	do = dm + dn<<4
	fC = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(g+48)))
	*(*int64)(unsafe.Add(a, uint32(do))) = fD
	dp = dn + bd
	be = aZ + 64
	dq = K + be
	if uint32(dq) < uint32(c0) {
		aZ = be
		a0 = dp
		a1 = a1 + -64
		goto bN
	}
	ac = dq
	bf = dp
	bg = Y - be
	goto aX
aU:
	cZ = 0
	goto aV
bO:
	c3 = j
	goto bP
bQ:
	a3 = c4
	goto bR
bS:
	a4 = base.B2i32(-1 < a3)
	goto bT
bU:
	c5 = l2
	goto bV
bW:
	c8 = j
	goto bX
bY:
	a6 = c9
	goto bZ
b0:
	a7 = base.B2i32(-1 < a6)
	goto b1
b2:
	da = l2
	goto b3
b4:
	de = j
	goto b5
b6:
	a9 = df
	goto b7
b8:
	ba = base.B2i32(-1 < a9)
	goto b9
ca:
	dg = l2
	goto cb
cc:
	dk = j
	goto cd
ce:
	bc = dl
	goto cf
cg:
	bd = base.B2i32(-1 < bc)
	goto ch
ci:
	dm = l2
	goto cj
a0:
	du = bj
	goto a1
a2:
	bl = dv
	goto a3
a4:
	bm = base.B2i32(-1 < bl)
	goto a5
a6:
	dw = l2
	goto a7
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai | base.I64_extend_i32_u(c+8)
	eV = m.G1
	Fn217(m, eV+1881, c+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eT = m.G2
	eg = base.I64_extend_i32_u(eT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eg | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eg | base.I64_extend_i32_u(c+8)
	eU = m.G1
	Fn217(m, eU+1881, c+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eR = m.G2
	ef = base.I64_extend_i32_u(eR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ef | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ef | base.I64_extend_i32_u(c+8)
	eS = m.G1
	Fn217(m, eS+1824, c+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = 4
	O = l2 + p<<(uint(dI)%32)
	Fn3193(m, l, O)
	a = m.M
	bu = 64
	Fn3193(m, l+bu, O+bu)
	a = m.M
	bv = 8
	Fn3194(m, O, bv, l2)
	a = m.M
	dJ = D << (uint(dI) % 32)
	dK = l + dJ
	dL = O + 128
	Fn3193(m, dK, dL)
	a = m.M
	Fn3193(m, dK+bu, O+192)
	a = m.M
	Fn3194(m, dL, bv, l2+dJ)
	a = m.M
	r = bv
	goto c
k:
	fO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = fR
	r = 1
	goto c
n:
	dO = u
	goto o
p:
	bB = dP
	goto q
r:
	dQ = base.B2i32(bB < 0)
	goto s
v:
	dX = l2
	goto C
w:
	dU = u
	goto x
y:
	bE = dV
	goto z
A:
	dW = base.B2i32(bE < 0)
	goto B
F:
	d3 = v
	goto G
H:
	bN = d4
	goto I
J:
	d5 = base.B2i32(bN < 0)
	goto K
N:
	ec = bG
	goto U
O:
	d9 = v
	goto P
Q:
	bS = ea
	goto R
S:
	eb = base.B2i32(bS < 0)
	goto T
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, fg, b, fh, aJ, bK, fi, aa, cg, du, dv, fj, dw, dx, ch, ci int32
	var fk, fl, fm, fn, fo, fp, cj, fq, ck, fr, ab, cl, dy, dz, fs, dA int32
	var dB, cm, cn, ft, fu, fv, fw, co, fx, fy, dC, fz, dD, o, K, cp int32
	var cq, cr, ac, a8, fA, cs, aK, fB, bL, fC, L, a9, v, w, dE, fD int32
	var ba, bb, dF, p, ad, ct, cu, cv, ae, bc, fE, cw, aL, fF, bM, fG int32
	var N, bd, x, y, be, bf, c, h, i, e, fH, dG, z, dH, bg, fI int32
	var dI, aM, fJ, dJ, fK, bh, af, ag, dK, bN, ah, dL, dM, dN, cx, dO int32
	var aN, bO, bi, f, bj, fL, dP, cy, fM, dQ, fN, ai, q, dR, r, aO int32
	var fO, fP, fQ, fR, cz, fS, fT, aP, O, dS, bP, fU, fV, dT, aj, dU int32
	var cA, dV, fW, fX, dW, fY, P, fZ, dX, f0, cB, cC, Q, bQ, f1, cD int32
	var dY, f2, ak, cE, dZ, d0, f3, d1, d2, cF, cG, f4, f5, f6, f7, f8 int32
	var cH, f9, R, ga, bR, gb, al, cI, d3, d4, gc, d5, d6, cJ, cK, gd int32
	var ge, gf, gg, d7, gh, gi, bS, bk, bl, cL, bT, bm, d8, cM, gj, aQ int32
	var cN, cO, cP, cQ, gk, bU, gl, am, cR, d9, ea, gm, eb, ec, cS, cT int32
	var gn, gp, gq, gr, gs, gt, bV, gu, an, ao, ap, aq, ar, cU, cV, bW int32
	var cW, cX, cY, g, ed, aR, bX, bY, bn, A, aS, B, s, bo, gv, ee int32
	var cZ, gw, ef, gx, bp, j, bq, eg, c0, eh, ei, c1, ej, br, bs, bt int32
	var bZ, b0, b1, b2, ek, b3, C, aT, aU, as, gy, gz, gA, b4, el, c2 int32
	var em, D, en, bu, gB, eo, aV, gC, ep, gD, S, bv, at, c3, c4, b5 int32
	var c5, gE, au, av, aW, aX, aw, ax, eq, er, gF, es, et, gG, eu, ev int32
	var ay, aY, gH, gI, ew, gJ, T, az, U, c6, b6, ex, gK, k, c7, gL int32
	var bw, gM, ey, c8, gN, ez, gO, b7, b8, E, bx, gP, eA, c9, gQ, eB int32
	var gR, V, aZ, eC, da, gS, t, eD, eE, gT, db, F, eF, eG, by, gU int32
	var dc, a0, gV, b9, gW, a1, a2, aA, aB, eH, eI, W, dd, de, df, d int32
	var G, eJ, eK, bz, gX, dg, a3, gY, ca, gZ, a4, X, bA, H, a5, eL int32
	var eM, dh, eN, I, eO, eP, bB, g0, di, a6, g1, cb, g2, bC, bD, bE int32
	var bF, bG, a7, dj, l, g3, g4, eQ, g5, g6, g7, g8, eR, g9, eS, ha int32
	var hb, hc, bH, bI, hd, he, eT, hf, cc, hg, aC, dk, eU, eV, hh, eW int32
	var eX, dl, dm, hi, hj, hk, hl, hm, eY, eZ, cd, hn, dn, e0, ho, hp int32
	var hq, e1, hr, hs, ht, hu, hv, hw, hx, hy, bJ, u, hz, e2, hA, aD int32
	var do, e3, e4, hB, e5, e6, dp, dq, hC, hD, hE, hF, hG, ce, hH, hI int32
	var hJ, aE, aF, Y, aG, Z, aH, aI, e7, hK, hL, e8, hM, hN, hO, hP int32
	var e9, hQ, hR, dr, ds, dt, fa, fb, hS, hT, fc, hU, hV, fd, hW, hX int32
	var hY, fe, cf, hZ, h0, h1, J, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ff, ia, ib, ic, id int64
	n = 0
	fg = m.G0
	b = fg - 128
	m.G0 = b
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fh != aJ {
		goto E
	}
	bK = 1
	fi = m.G0
	aa = fi - 16
	m.G0 = aa
	cg = bK + aJ
	if uint32(bK) <= uint32(cg) {
		goto ai
	}
	du = 0
	Fn257(m, du, du)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = 47
	*(*uint8)(unsafe.Add(a, uint32(fo+aJ))) = uint8(fp)
	cj = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cj
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fq != cj {
		goto F
	}
	ck = 1
	fr = m.G0
	ab = fr - 16
	m.G0 = ab
	cl = aJ + 2
	if uint32(ck) <= uint32(cl) {
		goto aj
	}
	dy = 0
	Fn257(m, dy, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	goto E
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = 8
	dx = dv << 1
	if uint32(cg) < uint32(dx) {
		goto al
	}
	ch = cg
am:
	if uint32(ch) < uint32(dw) {
		goto an
	}
	ci = ch
ao:
	Fn3910(m, aa+4, dv, fj, ci, bK, bK)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if fk != 1 {
		goto ap
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn257(m, fl, fm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ch = dx
	goto am
an:
	ci = dw
	goto ao
ap:
	fn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ci
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fn
	m.G0 = aa + 16
	goto ak
F:
	co = aJ + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = co
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fy = 47
	*(*uint8)(unsafe.Add(a, uint32(fx+cj))) = uint8(fy)
	if l2 != l3 {
		goto aq
	}
	an = l2
	ao = co
	ap = n
	aq = n
	ar = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	cU = b + 80
	cV = l3
	bW = ao
	cW = ap
	cX = aq
	cY = ar
G:
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto ar
	}
	J = bW
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(J)
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h2 == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, h3)
	a = m.M
H:
	m.G0 = b + 128
	return
aj:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dA = 8
	dB = dz << 1
	if uint32(cl) < uint32(dB) {
		goto as
	}
	cm = cl
at:
	if uint32(cm) < uint32(dA) {
		goto au
	}
	cn = cm
av:
	Fn3910(m, ab+4, dz, fs, cn, ck, ck)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ft != 1 {
		goto aw
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn257(m, fu, fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cm = dB
	goto at
au:
	cn = dA
	goto av
aw:
	fw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cn
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fw
	m.G0 = ab + 16
	goto F
aq:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if dC == 0 {
		goto ax
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dD = 0
	o = l2
	K = dD
	cp = dD
	cq = n
	cr = n
	ac = n
I:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if a8 <= -1 {
		goto ay
	}
	L = o + 1
	a9 = a8 & 255
	v = cq
	w = cr
m:
	switch a9 + -9 {
	case 0, 1, 4:
		goto az
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		ba = K
		bb = ac
		goto n
	case 26, 38, 54:
		c = K
		h = v
		i = w
		e = ac
		goto b
	case 55:
		goto aA
	default:
	}
	if a9 == 92 {
		goto aB
	}
	ba = K
	bb = ac
n:
	if L != l3 {
		o = L
		K = ba
		cp = cp + 1
		cq = v
		cr = w
		ac = bb
		goto I
	}
	c = ba
	h = v
	i = w
	e = bb
b:
	if c != 0 {
		goto aC
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = l2
	ao = fH
	ap = h
	aq = i
	ar = e
	goto c
ax:
	dF = 0
	p = l2
	ad = dF
	ct = dF
	cu = n
	cv = n
	ae = n
J:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if -1 < bc {
		goto aD
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	cw = fE & 63
	aL = bc & 31
	if 4294967264 <= uint32(bc) {
		goto aE
	}
	N = p + 2
	bd = aL<<6 | cw
	x = cw
	y = aL
o:
	switch bd + -9 {
	case 0, 1, 4:
		goto aF
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		be = ad
		bf = ae
		goto e
	case 26, 38, 54:
		c = ad
		h = x
		i = y
		e = ae
		goto b
	case 55:
		goto aG
	default:
	}
	if bd != 92 {
		be = ad
		bf = ae
		goto e
	}
	if l4&255 == 2 {
		be = ad
		bf = ae
		goto e
	}
	c = ad
	h = x
	i = y
	e = ae
	goto b
ay:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	cs = fA & 63
	aK = a8 & 31
	if !(4294967263 < uint32(a8)) {
		L = o + 2
		a9 = aK<<6 | cs
		v = cs
		w = aK
		goto m
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bL = cs<<6 | fB&63
	if !(4294967280 <= uint32(a8)) {
		L = o + 3
		a9 = bL | aK<<12
		v = bL
		w = aK
		goto m
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	L = o + 4
	a9 = bL<<6 | fC&63 | aK<<18&1835008
	v = bL
	w = aK
	goto m
aB:
	if l4&255 != 2 {
		c = K
		h = v
		i = w
		e = ac
		goto b
	}
	ba = K
	bb = ac
	goto n
aA:
	if K != 0 {
		goto aH
	}
	dE = 2
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(fz)+20))
	m.T0[fD].(func(*base.Module, int32, int32))(m, dC, dE)
	a = m.M
	ba = L
	bb = cp
	goto n
az:
	if L != l3 {
		o = L
		cq = v
		cr = w
		goto I
	}
	c = K
	h = v
	i = w
	e = ac
	goto b
aH:
	dE = 10
	goto aI
aJ:
	c = be
	h = x
	i = y
	e = bf
	goto b
aD:
	N = p + 1
	bd = bc & 255
	x = cu
	y = cv
	goto o
aE:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	bM = cw<<6 | fF&63
	if !(4294967280 <= uint32(bc)) {
		N = p + 3
		bd = bM | aL<<12
		x = bM
		y = aL
		goto o
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	N = p + 4
	bd = bM<<6 | fG&63 | aL<<18&1835008
	x = bM
	y = aL
	goto o
e:
	if N != l3 {
		p = N
		ad = be
		ct = ct + 1
		cu = x
		cv = y
		ae = bf
		goto J
	}
	goto aJ
aG:
	be = N
	bf = ct
	goto e
aF:
	if N != l3 {
		p = N
		cu = x
		cv = y
		goto J
	}
	c = ad
	h = x
	i = y
	e = ae
	goto b
aC:
	if e == 0 {
		goto aK
	}
	dG = 0
	if dG < e {
		goto aL
	}
	bV = h
p:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = c
	ao = gu
	ap = bV
	aq = i
	ar = e
	goto c
aL:
	cx = l2
	dO = n
	aN = e
	bO = dG
	bi = 0
aM:
	if cx == l3 {
		goto K
	}
	f = cx
aN:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if bj <= -1 {
		goto aO
	}
	ai = f + 1
	q = bj & 255
q:
	if 13 < uint32(q) {
		goto aP
	}
	if int32(1)<<(uint(q)%32)&9728 != 0 {
		goto aQ
	}
aP:
	if 128 <= uint32(q) {
		goto aR
	}
	r = 1
L:
	aO = l3 - f
	if uint32(r) < uint32(aO) {
		goto aS
	}
	if r != aO {
		goto M
	}
aT:
	if q != 58 {
		goto aU
	}
	if bi == 0 {
		goto aV
	}
aU:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cz == 0 {
		goto aW
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+20)))
	Fn3920(m, cz, fT, q, ai, l3)
	a = m.M
aW:
	aP = f
	O = r
	dS = cz
aX:
	if O == 0 {
		bS = dO
		bk = O
		bl = dS
		cL = bi ^ 1 | bO
		bT = bi
		goto N
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if base.I32_extend8_s(bP) <= -1 {
		goto O
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU+476068+int32(uint32(bP)>>3)&28)))
	if int32(uint32(fV)>>(uint(bP)%32))&1 != 0 {
		goto O
	}
	dT = 1
	aj = dT
aY:
	if O != aj {
		goto aZ
	}
	cB = aP
	cC = dT
	Q = O
	bQ = 0
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(Q) <= uint32(f1-cD) {
		cH = cD
		goto Q
	}
	dY = 1
	f2 = m.G0
	ak = f2 - 16
	m.G0 = ak
	cE = Q + cD
	if uint32(Q) <= uint32(cE) {
		goto a0
	}
	dZ = 0
	Fn257(m, dZ, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if c == l3 {
		dK = h
		goto a1
	}
	z = c
	dH = h
a2:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if bg <= -1 {
		goto a3
	}
	bh = z + 1
	af = bg & 255
	ag = dH
r:
	if 13 < uint32(af) {
		bN = af
		ah = ag
		goto R
	}
	if int32(1)<<(uint(af)%32)&9728 == 0 {
		bN = af
		ah = ag
		goto R
	}
	if bh != l3 {
		z = bh
		dH = ag
		goto a2
	}
	dK = ag
a1:
	bN = -1
	ah = dK
R:
	dL = 0
	dM = b + 24
	switch base.I32_rotl(bN+1, int32(30)) {
	case 0:
		bV = ah
		goto p
	default:
	case 9, 12, 16:
		cU = dM
		cV = dL
		bW = dL
		cW = ah
		cX = i
		cY = e
		goto G
	}
	if l4&255 == 2 {
		bV = ah
		goto p
	}
	dN = 0
	if bN != 92 {
		bV = ah
		goto p
	}
	cU = dM
	cV = dN
	bW = dN
	cW = ah
	cX = i
	cY = e
	goto G
a3:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	dI = fI & 63
	aM = bg & 31
	if !(4294967263 < uint32(bg)) {
		bh = z + 2
		af = aM<<6 | dI
		ag = aM
		goto r
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	dJ = dI<<6 | fJ&63
	if !(4294967280 <= uint32(bg)) {
		bh = z + 3
		af = dJ | aM<<12
		ag = aM
		goto r
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	bh = z + 4
	af = dJ<<6 | fK&63 | aM<<18&1835008
	ag = aM
	goto r
s:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gk != aQ {
		goto S
	}
	bU = 1
	gl = m.G0
	am = gl - 16
	m.G0 = am
	cR = bU + aQ
	if uint32(bU) <= uint32(cR) {
		goto a4
	}
	d9 = 0
	Fn257(m, d9, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	d8 = cL | bT
	if bT&1 != 0 {
		goto a6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d8&1 != 0 {
		aQ = cM
		cN = cM
		cO = bk
		cP = bl
		cQ = bm
		goto s
	}
	an = c
	ao = cM
	ap = bk
	aq = bl
	ar = bm
	goto c
K:
	fQ = m.G1
	fR = m.G1
	Fn296(m, fR+76155, 43, fQ+596216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	goto K
aO:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	dP = fL & 63
	cy = bj & 31
	if !(4294967263 < uint32(bj)) {
		ai = f + 2
		q = cy<<6 | dP
		goto q
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	dQ = dP<<6 | fM&63
	if !(4294967280 <= uint32(bj)) {
		ai = f + 3
		q = dQ | cy<<12
		goto q
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ai = f + 4
	q = dQ<<6 | fN&63 | cy<<18&1835008
	goto q
aQ:
	if ai != l3 {
		f = ai
		goto aN
	}
	goto a7
aR:
	if !(2048 <= uint32(q)) {
		r = 2
		goto L
	}
	if uint32(q) < 65536 {
		goto a8
	}
	dR = 4
a9:
	r = dR
	goto L
a8:
	dR = 3
	goto a9
M:
	fP = m.G1
	Fn2784(m, f, aO, 0, r, fP+595976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(f+r))))
	if -65 < fO {
		goto aT
	}
	goto M
N:
	bm = aN + -1
	if 1 < aN {
		cx = ai
		dO = bS
		aN = bm
		bO = cL
		bi = bT
		goto aM
	}
	goto a5
aV:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN != 1 {
		goto ba
	}
	if (bO|bi)&1 == 0 {
		an = c
		ao = R
		ap = r
		aq = aO
		ar = aN
		goto c
	}
	aQ = R
	cN = R
	cO = r
	cP = aO
	cQ = aN
	goto s
O:
	dX = 3
	f0 = m.G1
	cB = f0 + 203516 + bP*dX
	cC = aP + 1
	Q = dX
	bQ = O + -1
	goto P
bb:
	if uint32(O) <= uint32(aj+-1) {
		goto bc
	}
	cB = aP
	cC = dU
	Q = aj
	bQ = O - aj
	goto P
aZ:
	dU = aP + aj
	cA = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	if cA <= -1 {
		goto bd
	}
	dV = 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW+476068+int32(uint32(cA)>>3)&536870908)))
	if int32(uint32(fX)>>(uint(cA)%32))&dV == 0 {
		aj = aj + dV
		goto aY
	}
bd:
	goto bb
bc:
	dW = m.G1
	fY = m.G0
	P = fY - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dW + 210882
	fZ = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+28)) = uint16(fZ)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = dW + 525196
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = P + 12
	Fn2771(m, P+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if Q == 0 {
		goto be
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, f9+cH, cB, Q)
be:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cH + Q
	aP = cC
	O = bQ
	dS = bQ
	goto aX
bf:
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cH = f8
	goto Q
a0:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = 8
	d2 = d0 << 1
	if uint32(cE) < uint32(d2) {
		goto bg
	}
	cF = cE
bh:
	if uint32(cF) < uint32(d1) {
		goto bi
	}
	cG = cF
bj:
	Fn3910(m, ak+4, d0, f3, cG, dY, dY)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if f4 != 1 {
		goto bk
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	Fn257(m, f5, f6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cF = d2
	goto bh
bi:
	cG = d1
	goto bj
bk:
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cG
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f7
	m.G0 = ak + 16
	goto bf
ba:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ga != R {
		goto T
	}
	bR = 1
	gb = m.G0
	al = gb - 16
	m.G0 = al
	cI = bR + R
	if uint32(bR) <= uint32(cI) {
		goto bl
	}
	d3 = 0
	Fn257(m, d3, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R + d7
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gi = 58
	*(*uint8)(unsafe.Add(a, uint32(gh+R))) = uint8(gi)
	bS = R
	bk = r
	bl = aO
	cL = bO
	bT = d7
	goto N
bl:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = 8
	d6 = d4 << 1
	if uint32(cI) < uint32(d6) {
		goto bm
	}
	cJ = cI
bn:
	if uint32(cJ) < uint32(d5) {
		goto bo
	}
	cK = cJ
bp:
	Fn3910(m, al+4, d4, gc, cK, bR, bR)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if gd != 1 {
		goto bq
	}
	ge = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Fn257(m, ge, gf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cJ = d6
	goto bn
bo:
	cK = d5
	goto bp
bq:
	gg = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cK
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gg
	m.G0 = al + 16
	goto T
a6:
	if d8&1 == 0 {
		an = c
		ao = bS
		ap = bk
		aq = bl
		ar = bm
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = gj
	cN = bS
	cO = bk
	cP = bl
	cQ = bm
	goto s
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ + 1
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gt = 64
	*(*uint8)(unsafe.Add(a, uint32(gs+aQ))) = uint8(gt)
	an = c
	ao = cN
	ap = cO
	aq = cP
	ar = cQ
	goto c
a4:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = 8
	ec = ea << 1
	if uint32(cR) < uint32(ec) {
		goto br
	}
	cS = cR
bs:
	if uint32(cS) < uint32(eb) {
		goto bt
	}
	cT = cS
bu:
	Fn3910(m, am+4, ea, gm, cT, bU, bU)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if gn != 1 {
		goto bv
	}
	gp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Fn257(m, gp, gq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	cS = ec
	goto bs
bt:
	cT = eb
	goto bu
bv:
	gr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cT
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gr
	m.G0 = am + 16
	goto S
ar:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if aR != g {
		goto bw
	}
	au = -1
	av = g
	aW = cW
	aX = cX
	aw = cY
	ax = 0
f:
	if l4&255 != 1 {
		goto bx
	}
	if ax != 0 {
		goto by
	}
	if 4294967294 <= uint32(au+-1) {
		J = 0
		goto a
	}
	m.Env.Free(m, av)
	a = m.M
	J = 0
	goto a
U:
	h1 = m.G1
	Fn2784(m, g, bX, 0, C, h1+596056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bX = aR - g
	bY = 0
	bn = bY
	A = g
	aS = bY
	B = bY
	s = bY
bz:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if bo <= -1 {
		goto bA
	}
	bp = A + 1
	j = bo & 255
t:
	bq = 1
	switch j + -9 {
	case 0, 1, 4:
		bZ = bq
		b0 = B
		b1 = bq
		b2 = s
		goto V
	default:
	case 26, 38, 54:
		b3 = aS
		C = bn
		aT = B
		aU = bq
		as = s
		goto u
	case 49:
		goto bB
	case 82:
		goto bC
	case 83:
		goto bD
	case 84:
		goto bE
	}
	ei = 1
	c1 = B + ei
	if uint32(j) < 128 {
		br = c1
		bs = ei
		bt = s
		goto g
	}
	if uint32(j) < 2048 {
		br = c1
		bs = 2
		bt = s
		goto g
	}
	if uint32(j) < 65536 {
		goto bF
	}
	ej = 4
bG:
	br = c1
	bs = ej
	bt = s
g:
	bZ = aS
	b0 = br
	b1 = bs
	b2 = bt
V:
	ek = b1 + bn
	if bp != aR {
		bn = ek
		A = bp
		aS = bZ
		B = b0
		s = b2
		goto bz
	}
	b3 = bZ
	C = ek
	aT = b0
	aU = b1
	as = b2
u:
	if b3&1 == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	Fn3921(m, b+24, b+104, aT)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = gA
	av = gz
	aW = aU
	aX = j
	aw = as
	ax = gy
	goto f
bA:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	ee = gv & 63
	cZ = bo & 31
	if !(4294967263 < uint32(bo)) {
		bp = A + 2
		j = cZ<<6 | ee
		goto t
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ef = ee<<6 | gw&63
	if !(4294967280 <= uint32(bo)) {
		bp = A + 3
		j = ef | cZ<<12
		goto t
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	bp = A + 4
	j = ef<<6 | gx&63 | cZ<<18&1835008
	goto t
bE:
	eh = 1
	br = B + eh
	bs = eh
	bt = 0
	goto g
bC:
	c0 = 1
	bZ = aS
	b0 = B + c0
	b1 = c0
	b2 = c0
	goto V
W:
	eg = 1
	br = B + eg
	bs = eg
	bt = s
	goto g
bD:
	if l4&255 != 2 {
		b3 = aS
		C = bn
		aT = B
		aU = bq
		as = s
		goto u
	}
	goto W
bB:
	if s&1 != 0 {
		goto W
	}
	b3 = aS
	C = bn
	aT = B
	aU = bq
	as = s
	goto u
bF:
	ej = 3
	goto bG
bH:
	if aT == 0 {
		b5 = aU
		goto bI
	}
	b4 = g
	el = aT
	c2 = aU
bJ:
	if b4 == aR {
		c3 = b4
		c4 = c2
		goto X
	}
	em = el + -1
	D = b4
	en = c2
bK:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if bu <= -1 {
		goto bL
	}
	S = D + 1
	bv = bu & 255
	at = en
v:
	if 13 < uint32(bv) {
		goto Y
	}
	if int32(1)<<(uint(bv)%32)&9728 == 0 {
		goto Y
	}
	if S != aR {
		D = S
		en = at
		goto bK
	}
	c3 = S
	c4 = at
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c3
	b5 = c4
bI:
	c5 = -1
	if C != 0 {
		goto bM
	}
	au = c5
	av = g
	aW = b5
	aX = j
	aw = as
	ax = 0
	goto f
bN:
	c3 = S
	c4 = at
	goto X
bO:
	if em != 0 {
		b4 = S
		el = em
		c2 = at
		goto bJ
	}
	goto bN
bL:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	eo = gB & 63
	aV = bu & 31
	if !(4294967263 < uint32(bu)) {
		S = D + 2
		bv = aV<<6 | eo
		at = aV
		goto v
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ep = eo<<6 | gC&63
	if !(4294967280 <= uint32(bu)) {
		S = D + 3
		bv = ep | aV<<12
		at = aV
		goto v
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	S = D + 4
	bv = ep<<6 | gD&63 | aV<<18&1835008
	at = aV
	goto v
Y:
	goto bO
bM:
	if uint32(C) < uint32(bX) {
		goto bP
	}
	if C == bX {
		au = c5
		av = g
		aW = b5
		aX = j
		aw = as
		ax = bX
		goto f
	}
	goto U
bP:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(g+C))))
	if gE <= -65 {
		goto U
	}
	au = c5
	av = g
	aW = b5
	aX = j
	aw = as
	ax = C
	goto f
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(gH)
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = h9
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(eu)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ev)
	gI = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(gI+433)<<32 | base.I64_extend_i32_u(b+24)
	ew = m.G1
	gJ = Fn421(m, l1, ew+596872, ew+3861, b+80)
	a = m.M
	if gJ != 0 {
		goto bQ
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if U != 0 {
		goto w
	}
	if az != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	c6 = m.G1
	b6 = b + 80
	ex = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(b6)))
	k = c6 + 476008
	c7 = gK
bR:
	gL = base.B2i32(k == c6+476009)
	if k == c6+476009 {
		goto x
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if bw <= -1 {
		goto bS
	}
	b7 = k + 1
	b8 = bw & 255
y:
	if c7 == ex {
		goto x
	}
	E = c7
bT:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if bx <= -1 {
		goto bU
	}
	V = E + 1
	aZ = bx & 255
z:
	if 13 < uint32(aZ) {
		goto aa
	}
	if int32(1)<<(uint(aZ)%32)&9728 == 0 {
		goto aa
	}
	if V != ex {
		E = V
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = V
bV:
	eC = 0
	if l4&255 != 2 {
		cf = eC
		goto ab
	}
	if gL == 0 {
		goto w
	}
	cf = eC
ab:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if hZ < 1 {
		J = cf
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.Env.Free(m, h0)
	a = m.M
	J = cf
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	Fn3923(m, b+24, b+112)
	a = m.M
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if et == 255 {
		J = es
		goto a
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(gG)
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+34))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+26))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h7
	eu = es
	ev = et
	goto Z
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	Fn3922(m, b+24, b+112)
	a = m.M
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if er == 255 {
		J = eq
		goto a
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(gF)
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+34))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+26))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	eu = eq
	ev = er
	goto Z
w:
	db = 0
	if aY != ay {
		goto bW
	}
	aE = aY
	aF = U
	Y = az
	aG = aW
	Z = aX
	aH = aw
	aI = db
d:
	e7 = b + 24 | 1
	hK = *(*int32)(unsafe.Add(a, uint32(e7)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+83)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hL
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch aF & 255 {
	default:
	case 1:
		goto bX
	case 2:
		goto bY
	}
	e9 = base.B2i32(Y != 0)
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+83))
	if 1 <= hQ {
		goto bZ
	}
	dr = e9
	ds = Z
ac:
	dt = dr
	fa = aG
	fb = ds
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fb
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(dt)
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+100)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(hS)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(hT)
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(fa)
	*(*int32)(unsafe.Add(a, uint32(b)+75)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+71)) = e8
	if co == ed {
		goto b1
	}
	fc = 0
	if dt == fc {
		J = fc
		goto a
	}
b1:
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(hV)
	fd = b + 24
	Fn3926(m, b+8, l1, l4, fd, aE, ay)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	ia = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = id
	Fn3915(m, l0, fd, l4, l5, bW, ed, T, b+63, aI, aH, hU, hX, hW)
	a = m.M
	goto H
bQ:
	da = m.G1
	gS = m.G0
	t = gS - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(t))) = da + 475794
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = da + 596232
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 127
	eD = m.G2
	ff = 32
	eE = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(eD+28)<<(uint(ff)%64) | base.I64_extend_i32_u(t+eE)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(eD+eE)<<(uint(ff)%64) | base.I64_extend_i32_u(t)
	gT = m.G1
	Fn217(m, gT+3518, t+16, da+596264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto bV
bS:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	ey = gM & 63
	c8 = bw & 31
	if !(4294967263 < uint32(bw)) {
		b7 = k + 2
		b8 = c8<<6 | ey
		goto y
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ez = ey<<6 | gN&63
	if !(4294967280 <= uint32(bw)) {
		b7 = k + 3
		b8 = ez | c8<<12
		goto y
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	b7 = k + 4
	b8 = ez<<6 | gO&63 | c8<<18&1835008
	goto y
aa:
	*(*int32)(unsafe.Add(a, uint32(b6))) = V
	if aZ == b8 {
		k = b7
		c7 = V
		goto bR
	}
	goto x
bU:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	eA = gP & 63
	c9 = bx & 31
	if !(4294967263 < uint32(bx)) {
		V = E + 2
		aZ = c9<<6 | eA
		goto z
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	eB = eA<<6 | gQ&63
	if !(4294967280 <= uint32(bx)) {
		V = E + 3
		aZ = eB | c9<<12
		goto z
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	V = E + 4
	aZ = eB<<6 | gR&63 | c9<<18&1835008
	goto z
h:
	fe = 2
	if U != 0 {
		J = fe
		goto a
	}
	cf = fe
	goto ab
bW:
	F = aY
	eF = aW
	eG = aX
b2:
	by = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if by <= -1 {
		goto b3
	}
	a1 = F + 1
	a2 = by & 255
	aA = eF
	aB = eG
A:
	if 13 < uint32(a2) {
		goto ad
	}
	if int32(1)<<(uint(a2)%32)&9728 == 0 {
		goto ad
	}
	if a1 != ay {
		F = a1
		eF = aA
		eG = aB
		goto b2
	}
	aE = aY
	aF = U
	Y = az
	aG = aA
	Z = aB
	aH = aw
	aI = db
	goto d
ad:
	if a2 == 58 {
		goto b4
	}
	aE = aY
	aF = U
	Y = az
	aG = aA
	Z = aB
	aH = aw
	aI = db
	goto d
b3:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	dc = gU & 63
	a0 = by & 31
	if !(4294967263 < uint32(by)) {
		a1 = F + 2
		a2 = a0<<6 | dc
		aA = dc
		aB = a0
		goto A
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	b9 = dc<<6 | gV&63
	if !(4294967280 <= uint32(by)) {
		a1 = F + 3
		a2 = b9 | a0<<12
		aA = b9
		aB = a0
		goto A
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	a1 = F + 4
	a2 = b9<<6 | gW&63 | a0<<18&1835008
	aA = b9
	aB = a0
	goto A
b4:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	eI = 0
	W = a1
	dd = eI
	de = aA
	df = aB
	d = eI
b5:
	if W == ay {
		bG = de
		a7 = df
		goto i
	}
	G = W
	eJ = de
	eK = df
b6:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if bz <= -1 {
		goto b7
	}
	a4 = G + 1
	X = bz & 255
	bA = eJ
	H = eK
B:
	if 13 < uint32(X) {
		goto ae
	}
	if int32(1)<<(uint(X)%32)&9728 == 0 {
		goto ae
	}
	if a4 != ay {
		G = a4
		eJ = bA
		eK = H
		goto b6
	}
	dh = bA
b8:
	eN = 1
	if (base.B2i32(eH&255 != eN)|dd)&eN != 0 {
		bG = dh
		a7 = H
		goto i
	}
	I = W
	eO = dh
	eP = H
b9:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if bB <= -1 {
		goto ca
	}
	bC = I + 1
	bD = bB & 255
	bE = eO
	bF = eP
C:
	if 13 < uint32(bD) {
		goto h
	}
	if int32(1)<<(uint(bD)%32)&9728 == 0 {
		goto h
	}
	if bC != ay {
		I = bC
		eO = bE
		eP = bF
		goto b9
	}
	aE = W
	aF = U
	Y = az
	aG = bE
	Z = bF
	aH = d
	aI = 0
	goto d
i:
	dj = 0
	if dd&1 == dj {
		aE = W
		aF = U
		Y = az
		aG = bG
		Z = a7
		aH = d
		aI = dj
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l5 == 0 {
		goto D
	}
	if uint32(l5) < uint32(T) {
		goto cb
	}
	if l5 == T {
		goto D
	}
cc:
	g4 = m.G1
	Fn2784(m, l, T, 0, l5, g4+595880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if eH&255 != 0 {
		dh = a5
		goto b8
	}
	eM = X + -35
	if 28 < uint32(eM) {
		goto ce
	}
	if int32(1)<<(uint(eM)%32)&268439553 != 0 {
		bG = a5
		a7 = H
		goto i
	}
ce:
	if X != 92 {
		goto h
	}
	bG = a5
	a7 = H
	goto i
cf:
	a5 = X + -48
	if 10 <= uint32(a5) {
		goto cd
	}
	eL = a5 + d*10
	if uint32(eL) <= 65535 {
		W = a4
		dd = 1
		de = a5
		df = H
		d = eL
		goto b5
	}
	goto h
b7:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	dg = gX & 63
	a3 = bz & 31
	if !(4294967263 < uint32(bz)) {
		a4 = G + 2
		X = a3<<6 | dg
		bA = a3
		H = dg
		goto B
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	ca = dg<<6 | gY&63
	if !(4294967280 <= uint32(bz)) {
		a4 = G + 3
		X = ca | a3<<12
		bA = a3
		H = ca
		goto B
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	a4 = G + 4
	X = ca<<6 | gZ&63 | a3<<18&1835008
	bA = a3
	H = ca
	goto B
ae:
	goto cf
ca:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	di = g0 & 63
	a6 = bB & 31
	if !(4294967263 < uint32(bB)) {
		bC = I + 2
		bD = a6<<6 | di
		bE = di
		bF = a6
		goto C
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	cb = di<<6 | g1&63
	if !(4294967280 <= uint32(bB)) {
		bC = I + 3
		bD = cb | a6<<12
		bE = cb
		bF = a6
		goto C
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	bC = I + 4
	bD = cb<<6 | g2&63 | a6<<18&1835008
	bE = cb
	bF = a6
	goto C
D:
	eQ = b + 16
	switch l5 + -2 {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	default:
	}
j:
	bH = l
	bI = 0
k:
	*(*uint16)(unsafe.Add(a, uint32(eQ)+2)) = uint16(bH)
	*(*uint16)(unsafe.Add(a, uint32(eQ))) = uint16(bI)
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if hd&1 == 0 {
		goto ck
	}
	he = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	eT = 65535
	if he&eT == d&eT {
		aE = W
		aF = U
		Y = az
		aG = bG
		Z = a7
		aH = d
		aI = dj
		goto d
	}
ck:
	hf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hf != T {
		eY = l
		goto af
	}
	cc = 1
	hg = m.G0
	aC = hg - 16
	m.G0 = aC
	dk = cc + T
	if uint32(cc) <= uint32(dk) {
		goto cl
	}
	eU = 0
	Fn257(m, eU, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(l+l5))))
	if -65 < g3 {
		goto D
	}
	goto cc
ag:
	bH = 80
	bI = 1
	goto k
ch:
	eR = 1
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	eS = l + 2
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if (g9^29559|(ha^115))&65535 != 0 {
		goto cm
	}
	bH = 443
	bI = eR
	goto k
cj:
	g7 = *(*int32)(unsafe.Add(a, uint32(l)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if g7^1886680168|(g8^115) != 0 {
		goto j
	}
	bH = 443
	bI = 1
	goto k
cg:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if g6 == 29559 {
		goto ag
	}
	goto j
ci:
	g5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if g5 != 1886680168 {
		goto j
	}
	goto ag
cm:
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if (hb^29798|(hc^112))&65535 != 0 {
		goto j
	}
	bH = 21
	bI = eR
	goto k
af:
	eZ = 1
	cd = T + eZ
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cd
	hn = 58
	*(*uint8)(unsafe.Add(a, uint32(eY+T))) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dn = 10
	e0 = base.I32_div_u_s(d&65535, dn)
	ho = d - e0*dn | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(ho)
	if uint32(dn) <= uint32(d) {
		goto cn
	}
	bJ = b + 84
	u = eZ
l:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(u) <= uint32(hz-cd) {
		ce = cd
		goto ah
	}
	e2 = 1
	hA = m.G0
	aD = hA - 16
	m.G0 = aD
	do = u + cd
	if uint32(u) <= uint32(do) {
		goto co
	}
	e3 = 0
	Fn257(m, e3, e3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eY = hm
	goto af
cl:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eW = 8
	eX = eV << 1
	if uint32(dk) < uint32(eX) {
		goto cq
	}
	dl = dk
cr:
	if uint32(dl) < uint32(eW) {
		goto cs
	}
	dm = dl
ct:
	Fn3910(m, aC+4, eV, hh, dm, cc, cc)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hi != 1 {
		goto cu
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Fn257(m, hj, hk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	dl = eX
	goto cr
cs:
	dm = eW
	goto ct
cu:
	hl = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dm
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hl
	m.G0 = aC + 16
	goto cp
cn:
	hp = base.I32_rem_u_s(e0, int32(10))
	hq = hp | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(hq)
	if !(100 <= uint32(d)) {
		bJ = b + 80 | 3
		u = 2
		goto l
	}
	e1 = d & 65535
	hr = base.I32_div_u_s(e1, int32(100))
	hs = base.I32_rem_u_s(hr, int32(10))
	ht = hs | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(ht)
	if !(1000 <= uint32(d)) {
		bJ = b + 80 | 2
		u = 3
		goto l
	}
	hu = base.I32_div_u_s(e1, int32(1000))
	hv = base.I32_rem_u_s(hu, int32(10))
	hw = hv | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(hw)
	if !(10000 <= uint32(d)) {
		bJ = b + 80 | 1
		u = 4
		goto l
	}
	hx = base.I32_div_u_s(d&65535, int32(10000))
	hy = hx | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(hy)
	bJ = b + 80
	u = 5
	goto l
ah:
	if u == 0 {
		goto cv
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, hH+ce, bJ, u)
cv:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ce + u
	hI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	aE = W
	aF = hJ
	Y = hI
	aG = ce
	Z = a7
	aH = d
	aI = 1
	goto d
cw:
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = hG
	goto ah
co:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e5 = 8
	e6 = e4 << 1
	if uint32(do) < uint32(e6) {
		goto cx
	}
	dp = do
cy:
	if uint32(dp) < uint32(e5) {
		goto cz
	}
	dq = dp
cA:
	Fn3910(m, aD+4, e4, hB, dq, e2, e2)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hC != 1 {
		goto cB
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn257(m, hD, hE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	dp = e6
	goto cy
cz:
	dq = e5
	goto cA
cB:
	hF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dq
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hF
	m.G0 = aD + 16
	goto cw
bX:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dr = 2
	ds = hR
	goto ac
bY:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(hN)
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(hO)
	hP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dt = 3
	fa = hM
	fb = hP
	goto b0
bZ:
	m.Env.Free(m, e8)
	a = m.M
	dr = e9
	ds = Z
	goto ac
}
