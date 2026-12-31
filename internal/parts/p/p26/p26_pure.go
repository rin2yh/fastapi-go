//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p25"
	"unsafe"
)

func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b int32
	a = m.Env.PyByteArray_AsString(m, l1)
	b = m.Env.PyByteArray_Size(m, l1)
	Fn354(m, l0, l2, a, b)
	return
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var by, b, bz, an, aF, bA, aG, bB, bC, bD, bE, j, bF, bG, bH, aH int32
	var bI, aI, ae, bJ, aJ, aK, bK, bL, bM, aL, ao, ab, bN, bO, bP, bQ int32
	var aM, bR, aN, bS, bT, aO, bU, E, bV, l, aP, aQ, bW, aR, bX, bY int32
	var aS, bZ, aT, b0, ap, b1, b2, b3, aU, b4, T, b5, b6, aV, b7, b8 int32
	var b9, aW, ca, aX, af, cb, cc, cd, ce, cf, cg, aY, aZ, a0, X, Y int32
	var a1, aq, ar, a2, as, a3, a4, a5, a6, at, a7, a8, ch, ci, cj, ck int32
	var ag, cl, cm, a9, cn, co, cp, au, av, aw, ba, cq, cr, cs, ct, cu int32
	var cv, cw, cx, Z, bb, bc, bd, be, cy, bf, ax, ah, cz, bg, ay, cA int32
	var cB, cC, cD, bh, cE, ai, az, aA, aB, bi, bj, cF, cG, cH, cI, aC int32
	var cJ, bk, aD, bl, U, V, W, bm, bn, s, k, n, bo, cK, aa, cL int32
	var bp, cM, cN, cO, bq, br, cP int32
	var cQ, cR, cS, ac, ad, c, d, e, f, g, h, i, t, F, u, aj int64
	var bs, v, G, bt, w, H, o, x, ak, I, al, bu, y, J, bv, z int64
	var K, p, L, A, N, B, O, q, P, C, Q, D, R, r, S, cT int64
	var aE, cU, bw, bx, am, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db int64
	by = m.G0
	b = by - 448
	m.G0 = b
	bz = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[0])))
	if an <= -1 {
		goto h
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0]))) = an + 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[1]))))
	if bA == 0 {
		goto i
	}
	Fn186(m)
	a = m.M
i:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bB = m.G1
	Fn232(m, b+40, bB+496020, l1, l2, b+8, 3)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cQ != 1 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = bE
	k = bC
	n = bD
a:
	if s != 1 {
		goto k
	}
	if n != 0 {
		goto l
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
m:
	bq = 0
n:
	br = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[0]))) = cP + -1
	m.G0 = b + 448
	return bq
b:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		s = U
		k = V
		n = W
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		s = U
		k = V
		n = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = U
	k = V
	n = W
	goto a
o:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cI = m.G0
	aC = cI - 16
	m.G0 = aC
	if an != -1 {
		goto r
	}
	cJ = m.G2
	bk = 8
	aD = m.G1
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = base.I64_extend_i32_u(cJ+bk)<<32 | base.I64_extend_i32_u(aD+525684)
	Fn217(m, aD+3861, aC+bk, aD+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if bG&32 != 0 {
		goto t
	}
	bH = m.G14
	aH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aH {
		goto u
	}
	bI = m.G14
	*(*int32)(unsafe.Add(a, uint32(bI))) = aH + 1
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
v:
	ae = m.Env.Malloc(m, int32(8))
	a = m.M
	if ae == 0 {
		goto q
	}
	bJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aJ)
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK + 526372
	Fn265(m, b+120, aK+52437, 6, b+40)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	s = bM
	k = bK
	n = bL
	goto a
w:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn842(m, b+40)
	a = m.M
	s = cH
	k = cF
	n = cG
	goto a
e:
	az = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		s = aB
		k = az
		n = aA
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		s = aB
		k = az
		n = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = aB
	k = az
	n = aA
	goto a
c:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aQ == aP {
		goto x
	}
	Fn310(m, b+40, aQ)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bW != 0 {
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(aR)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(bX)
	aS = aR
z:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j
	bZ = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2])))
	if aT != 0 {
		ap = aT
		goto A
	}
	b0 = Fn267(m)
	a = m.M
	ap = b0
A:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[3])))
	if aU != 0 {
		T = aU
		goto B
	}
	b4 = Fn268(m)
	a = m.M
	T = b4
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aS)
	aV = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	ac = *(*int64)(unsafe.Add(a, uint32(T+8)))
	ad = ac ^ base.I64_extend_i32_u(b6)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	t = -6364136223846793006
	F = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) * t
	u = 3278503208170049880
	aj = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64)))) ^ ad*u
	bs = *(*int64)(unsafe.Add(a, uint32(T)+56))
	v = aj ^ bs
	G = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * t
	bt = *(*int64)(unsafe.Add(a, uint32(T)+32))
	w = v*u ^ (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) ^ bt
	H = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * t
	o = H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64)))) ^ w*u
	x = *(*int64)(unsafe.Add(a, uint32(T)))
	ak = x ^ -1
	I = (o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))) * ak
	al = x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(I<<(uint(c)%64)|I&d<<(uint(e)%64)|(I&f<<(uint(g)%64)|I&h<<(uint(i)%64))|(int64(uint64(I)>>(uint(i)%64))&h|int64(uint64(I)>>(uint(g)%64))&f|(int64(uint64(I)>>(uint(e)%64))&d|int64(uint64(I)>>(uint(c)%64))))^o*al, o)
	bu = *(*int64)(unsafe.Add(a, uint32(T)+48))
	y = aj ^ bu
	J = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * t
	bv = *(*int64)(unsafe.Add(a, uint32(T)+40))
	z = y*u ^ (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) ^ bv
	K = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * t
	p = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64)))) ^ z*u
	L = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(L<<(uint(c)%64)|L&d<<(uint(e)%64)|(L&f<<(uint(g)%64)|L&h<<(uint(i)%64))|(int64(uint64(L)>>(uint(i)%64))&h|int64(uint64(L)>>(uint(g)%64))&f|(int64(uint64(L)>>(uint(e)%64))&d|int64(uint64(L)>>(uint(c)%64))))^p*al, p)
	A = aj ^ bv
	N = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * t
	B = bs ^ (A*u ^ (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))))
	O = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * t
	q = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ B*u
	P = (q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))) * ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(P<<(uint(c)%64)|P&d<<(uint(e)%64)|(P&f<<(uint(g)%64)|P&h<<(uint(i)%64))|(int64(uint64(P)>>(uint(i)%64))&h|int64(uint64(P)>>(uint(g)%64))&f|(int64(uint64(P)>>(uint(e)%64))&d|int64(uint64(P)>>(uint(c)%64))))^q*al, q)
	C = aj ^ bt
	Q = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * t
	D = bu ^ (C*u ^ (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))))
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * t
	r = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ D*u
	S = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^r*al, r)
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+87)))
	if b8&32 != 0 {
		goto C
	}
	b9 = m.G14
	aW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aW {
		goto D
	}
	ca = m.G14
	*(*int32)(unsafe.Add(a, uint32(ca))) = aW + 1
D:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
E:
	af = m.Env.Malloc(m, int32(8))
	a = m.M
	if af == 0 {
		goto p
	}
	cb = m.G14
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(af))) = j
	cc = m.G1
	aY = 1
	aZ = cc + 526372
	a0 = af
F:
	Fn846(m, b+40)
	a = m.M
	U = aY
	V = aZ
	W = a0
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	l = b + 4
	goto c
s:
	aO = m.G1
	bU = m.G0
	E = bU - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aO + 202213
	bV = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+28)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aO + 523636
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = E + 12
	Fn2771(m, E+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
H:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab == ao {
		l = ao
		goto c
	}
	bN = m.G15
	if ab == bN {
		l = 0
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if bP&32 != 0 {
		goto G
	}
	bQ = m.G14
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aM {
		goto I
	}
	bR = m.G14
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM + 1
I:
	aN = b + 40
	bS = m.G14
	Fn274(m, aN, ab, bS)
	a = m.M
	bT = m.G1
	Fn265(m, b+160, bT+209805, 6, aN)
	a = m.M
	ai = b + 152
	goto e
y:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	cE = m.G1
	Fn265(m, b+200, cE+52443, 13, b+240)
	a = m.M
	ai = b + 192
	goto e
x:
	bY = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(bY)
	aS = 1
	goto z
J:
	X = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 == 0 {
		goto f
	}
	cT = *(*int64)(unsafe.Add(a, uint32(Y)))
	aq = Y + 8
	ar = Y
	a2 = a1
	aE = (cT ^ -1) & -9187201950435737472
K:
	if aE != 0 {
		a6 = aq
		at = ar
		am = aE
		goto L
	}
	as = aq
	a3 = ar
M:
	a4 = as + 8
	a5 = a3 + -96
	cU = *(*int64)(unsafe.Add(a, uint32(as)))
	bw = -9187201950435737472
	bx = cU & bw
	if bx == bw {
		as = a4
		a3 = a5
		goto M
	}
	a6 = a4
	at = a5
	am = bx ^ -9187201950435737472
L:
	a7 = 3
	a8 = at + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(am)))>>(uint(a7)%32)))*12
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = a8 + -12
	ch = *(*int32)(unsafe.Add(a, uint32(a8+-8)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+12)))
	if ci == a7 {
		goto N
	}
	cj = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = base.I64_extend_i32_u(cj+80)<<32 | base.I64_extend_i32_u(b+328)
	ck = m.G1
	Fn214(m, b+408, ck+29373, b+368)
	a = m.M
	ag = m.Env.Malloc(m, int32(12))
	a = m.M
	if ag == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = cl
	cV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(ag))) = cV
	cm = m.G1
	Fn846(m, b+40)
	a = m.M
	au = 1
	av = cm + 493424
	aw = ag
O:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + -1
	if ba != 1 {
		U = au
		V = av
		W = aw
		goto b
	}
	Fn486(m, b+236)
	a = m.M
	U = au
	V = av
	W = aw
	goto b
C:
	Fn848(m, b+240, b+232, l, b+40)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cd != 1 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aY = cg
	aZ = ce
	a0 = cf
	goto F
P:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = cZ
	cq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cq
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Y
	Fn850(m, b+288, l)
	a = m.M
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if cr == 0 {
		goto Q
	}
	Z = b + 296
d:
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	Fn846(m, b+240)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = be + -1
	if be != 1 {
		U = bd
		V = bb
		W = bc
		goto b
	}
	Fn486(m, b+236)
	a = m.M
	U = bd
	V = bb
	W = bc
	goto b
f:
	if Y != 0 {
		goto P
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	au = cp
	av = cn
	aw = co
	goto O
N:
	a9 = a2 + -1
	if a9 != 0 {
		aq = a6
		ar = at
		a2 = a9
		aE = (am + -1) & am
		goto K
	}
	goto f
R:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+409)))
	bf = cw<<8 | cy<<16 | cu
	ax = 0
	if l == ax {
		ay = ax
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if cz == 0 {
		ay = ax
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bg {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bg + 1
S:
	ay = ah
g:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	cA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint16)(unsafe.Add(a, uint32(b)+105)) = uint16(bf)
	cB = int32(uint32(bf) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+107))) = uint8(cB)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1024
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	cC = m.G8
	Fn222(m, b+240, cC, l0)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cD != 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	base.MemoryCopy(m, bh+8, b+40, int32(72))
	bq = bh
	goto n
Q:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	Fn851(m, b+328, l)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	if ct != 0 {
		Z = b + 336
		goto d
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+329)))
	Fn852(m, b+368, l)
	a = m.M
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+368)))
	if cv != 0 {
		Z = b + 376
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+369)))
	Fn853(m, b+408, l)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	if cx != 1 {
		goto R
	}
	Z = b + 416
	goto d
r:
	bl = m.G1
	Fn217(m, bl+205296, 125, bl+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cN = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn190(m, n, cN, cO)
	a = m.M
	goto m
k:
	bo = m.G1
	cK = m.G0
	aa = cK - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo + 205095
	cL = m.G2
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(cL+bp)<<32 | base.I64_extend_i32_u(aa)
	cM = m.G1
	Fn217(m, cM+3861, aa+bp, bo+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bw, b, C, bx, by, bz, ag, D, bA, bB, bC, ah, bD, E, bE, bF int32
	var ai, F, bG, bH, bI, bJ, aj, bK, G, ak, bL, bM, bN, al, bO, bP int32
	var bQ, bR, bS, H, I, bT, bU, bV, am, bW, h, bX, J, bY, bZ, b0 int32
	var an, b1, ao, ap, c, b2, aq, ar, u, b3, b4, b5, b6, b7, v, as int32
	var b8, at, g, b9, w, au, ca, cb, cc, av, cd, ce, aw, cf, ax, K int32
	var cg, L, ay, ch, ci, az, aA, q, aB, N, cj, O, aC, i, P, ck int32
	var aD, aE, x, y, z, A, B, r, aF, cl, Q, cm, cn, e, aG, f int32
	var aH, co, cp, cq, aI, cr, cs, aJ, aK, ct, cu, aL, aM, R, aN, aO int32
	var cv, aP, cw, S, aQ, s, aR, aS, aT, aU, o, aV, cx, cy, cz, cA int32
	var T, U, aW, aX, aY, aZ, V, cB, a0, a1, W, d, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, a2, cK, cL, X, cM, cN, cO, a3, cP, cQ, Y, a4 int32
	var cR, cS, cT, a5, cU, cV, Z, cW, aa, cX, cY, cZ, a6, c0, c1, c2 int32
	var ab, c3, c4, c5, a7, c6, a8, a9, j, t, p, ac, c7, c8, c9, ba int32
	var da, n, db, bb, bc, ad, bd, dc, be, dd, de, df, bf, bg, ae, bh int32
	var dg, dh, bi, di, k, dj, bj, bk, bl, bm, dk, bn, dl, bo, dm, l int32
	var dn, bp, bq, br, bs, af, bt, bu, bv int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY int64
	bw = m.G0
	b = bw - 624
	m.G0 = b
	C = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = do
	bx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if bx != 2 {
		goto t
	}
	ag = C + 506892
u:
	D = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = dp
	bA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if bA != 2 {
		goto v
	}
	ah = D + 507036
w:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn971(m, b+576, E, bE)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if bF != 1 {
		goto x
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
y:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 624
	return
t:
	by = m.G1
	bz = Fn272(m, by+506888, b+576)
	a = m.M
	ag = bz
	goto u
v:
	bB = m.G1
	bC = Fn272(m, bB+507032, b+576)
	a = m.M
	ah = bC
	goto w
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+577)))
	if ai != 2 {
		F = ai
		goto z
	}
	if l2 != 0 {
		goto A
	}
	F = 2
z:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(F)
	aj = F
B:
	Fn1108(m, b+144, l1, l2, 2)
	a = m.M
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if bK != 1 {
		goto C
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
A:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+104, bH, bD)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if bI != 0 {
		goto y
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	aj = bJ
	goto B
C:
	G = m.G1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	dy = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = dy
	bL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if bL != 2 {
		goto D
	}
	al = G + 506908
E:
	if l2 != 0 {
		goto F
	}
	bO = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+184)) = uint16(bO)
	H = 2
G:
	I = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dz
	bT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 623
	if bT != 2 {
		goto H
	}
	am = I + 506924
I:
	Fn1047(m, b+576, E, am)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if bW != 1 {
		goto J
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
D:
	bM = m.G1
	bN = Fn272(m, bM+506904, b+576)
	a = m.M
	al = bN
	goto E
e:
	if i == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bv + -1
	if bv != 1 {
		goto j
	}
	Fn486(m, b+4)
	a = m.M
j:
	Fn504(m, b+424)
	a = m.M
	goto a
k:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eR = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	goto k
c:
	Fn683(m, b+24)
	a = m.M
	goto k
K:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn971(m, b+184, bP, bQ)
	a = m.M
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if bR != 0 {
		goto K
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	H = bS
	goto G
H:
	bU = m.G1
	bV = Fn272(m, bU+506920, b+8)
	a = m.M
	am = bV
	goto I
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+580))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn1125(m, b+424, bX)
	a = m.M
	J = m.G1
	dE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = dE
	bY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if bY != 2 {
		goto L
	}
	an = J + 506940
M:
	b1 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ao
	ap = m.Env.PyDict_GetItemRef(m, E, b1, b+576)
	a = m.M
	if ap < ao {
		goto N
	}
	if ap == 0 {
		goto O
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if ak == 0 {
		goto P
	}
	b2 = m.G1
	Fn973(m, l0+8, b2+59412, 109)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		goto n
	}
b:
	Fn491(m, b+472)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ch == 0 {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+476))
	m.Env.Free(m, ci)
	a = m.M
Q:
	Fn492(m, b+424)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	bZ = m.G1
	b0 = Fn272(m, bZ+506936, b+576)
	a = m.M
	an = b0
	goto M
R:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P != ck {
		goto o
	}
	if ak != 0 {
		goto S
	}
	aD = 2
T:
	aE = 4
	x = b + 588
	y = b + 236
	z = b + 596
	A = b + 344 | aE
	B = b + 224 | aE
	r = b + 232
	aF = h
U:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cl == -1 {
		goto V
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = Q
	cm = m.Env.PyDict_Next(m, aF, b+12, b+564, b+576)
	a = m.M
	if cm == Q {
		goto W
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+564))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
X:
	f = *(*int32)(unsafe.Add(a, uint32(b)+576))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
Y:
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+87)))
	if cp&16 != 0 {
		goto Z
	}
	cq = m.G6
	aI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aI {
		goto aa
	}
	cr = m.G6
	*(*int32)(unsafe.Add(a, uint32(cr))) = aI + 1
aa:
	cs = m.G6
	Fn274(m, r, e, cs)
	a = m.M
	goto f
ab:
	q = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aB {
		i = q
		goto d
	}
	N = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		O = N
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	O = cj
ac:
	if 1073741823 < O {
		i = q
		goto d
	}
	aC = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = q
	goto d
n:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
P:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+87)))
	if cb&32 != 0 {
		goto ad
	}
	cc = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < av {
		goto ae
	}
	cd = m.G14
	*(*int32)(unsafe.Add(a, uint32(cd))) = av + 1
ae:
	ce = m.G14
	Fn274(m, l0+8, c, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
af:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	L = cg
ag:
	if 1073741823 < L {
		goto b
	}
	ay = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto b
	}
	goto n
O:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	i = au
	goto d
N:
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto ah
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[16])))
	if b5 == 2 {
		goto ai
	}
	Fn187(m, b+623)
	a = m.M
ai:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[17])))
	if b4 == b7 {
		goto R
	}
	v = b + 496
	as = 0
	b8 = m.G0
	at = 48
	g = b8 - at
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(as)
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(b9)
	Fn3039(m, g+36, g+47)
	a = m.M
	dF = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = dI
	m.G0 = g + at
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w = b + 496
	dJ = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	goto b
ah:
	Fn189(m, b+496)
	a = m.M
	goto aj
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn848(m, b+576, b+8, l2, l3)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if cf != 1 {
		goto ab
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ax {
		goto b
	}
	K = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		L = K
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto af
o:
	bo = m.G1
	dm = m.G0
	l = dm - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bo + 50068
	dn = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bo + 495428
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aD = 0
	goto T
g:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if dk == dl {
		aF = bn
		goto U
	}
	goto o
V:
	bi = m.G1
	di = m.G0
	k = di - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bi + 50028
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bi + 495412
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	d5 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+87)))
	if cI&32 != 0 {
		goto am
	}
	cJ = m.G14
	a2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < a2 {
		goto an
	}
	cK = m.G14
	*(*int32)(unsafe.Add(a, uint32(cK))) = a2 + 1
an:
	cL = m.G14
	Fn274(m, l0+8, f, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
W:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	Fn1126(m, b+384, l1, l2, l3)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if cv != 1 {
		goto ao
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 0
	aK = m.Env.PyUnicode_AsUTF8AndSize(m, e, b+564)
	a = m.M
	if aK != 0 {
		goto al
	}
	Fn239(m, b+584)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(y))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dT
	ct = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cu
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
ao:
	aP = b + 384 | 4
	cw = *(*int32)(unsafe.Add(a, uint32(b)+484))
	S = *(*int32)(unsafe.Add(a, uint32(b)+476))
	aQ = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if s == aQ {
		W = aQ
		goto s
	}
	aR = s & 3
	aS = 0
	if uint32(s) < 4 {
		aW = aS
		aX = aS
		goto aq
	}
	aT = 0
	aU = aT
	o = S + 141
	aV = aT
ar:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(o+-108))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o+-72))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o+-36))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = aU + cx + cy + cz + cA
	U = aV + 4
	if s&-4 != U {
		aU = T
		o = o + 144
		aV = U
		goto ar
	}
	if aR == 0 {
		W = T
		goto s
	}
	aW = T
	aX = U
aq:
	aY = aW
	aZ = aR
	V = aX*36 + S + 33
as:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a0 = aY + cB
	a1 = aZ + -1
	if a1 != 0 {
		aY = a0
		aZ = a1
		V = V + 36
		goto as
	}
	W = a0
s:
	d = Fn289(m, 8, 112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	cC = 47
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(cC)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	dY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = d3
	cD = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = S
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = d4
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = cE
	goto a
am:
	X = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = d6
	cM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if cM != 2 {
		goto at
	}
	a3 = X + 506956
au:
	cP = *(*int32)(unsafe.Add(a, uint32(a3)))
	Fn971(m, b+264, f, cP)
	a = m.M
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if cQ != 1 {
		goto av
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
at:
	cN = m.G1
	cO = Fn272(m, cN+506952, b+576)
	a = m.M
	a3 = cO
	goto au
av:
	Y = m.G1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	eb = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = eb
	cR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if cR != 2 {
		goto aw
	}
	a5 = Y + 506972
ax:
	cU = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn971(m, b+304, f, cU)
	a = m.M
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if cV != 1 {
		goto ay
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
aw:
	cS = m.G1
	cT = Fn272(m, cS+506968, b+576)
	a = m.M
	a5 = cT
	goto ax
ay:
	if a4 == 2 {
		goto az
	}
	Z = a4
aA:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if cW&1 != 0 {
		goto aB
	}
	aa = m.G1
	eg = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = eg
	cX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if cX != 2 {
		goto aC
	}
	a6 = aa + 506988
aD:
	c0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Fn1127(m, b+344, f, c0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if c1 == 0 {
		goto aE
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
az:
	Z = base.B2i32(aj&255 != 0)
	goto aA
aB:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh + 1
aF:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ae
	dg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dg
	eM = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(z))) = eM
	dh = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+609)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = 0
	Fn1129(m, b+424, b+564, b+576)
	a = m.M
	goto g
aC:
	cY = m.G1
	cZ = Fn272(m, cY+506984, b+576)
	a = m.M
	a6 = cZ
	goto aD
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2
	el = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	ab = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = em
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 623
	if c3 != 2 {
		goto aG
	}
	a7 = ab + 507004
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = a8
	a9 = m.Env.PyDict_GetItemRef(m, f, c6, b+564)
	a = m.M
	if a9 < a8 {
		goto aI
	}
	if a9 == 0 {
		goto aJ
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+564))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= t {
		p = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	if t == 1073741823 {
		p = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	if t != 0 {
		p = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ac = m.G1
	ew = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ew
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b + 623
	if c7 != 2 {
		goto aK
	}
	ba = ac + 507020
aL:
	Fn1047(m, b+576, f, ba)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if da != 1 {
		goto aM
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	Fn983(m, b+56)
	a = m.M
aN:
	Fn957(m, b+40)
	a = m.M
	goto c
aG:
	c4 = m.G1
	c5 = Fn272(m, c4+507000, b+576)
	a = m.M
	a7 = c5
	goto aH
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
aP:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = be
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = be
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(z))) = eJ
	de = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+609)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = dc
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = p
	eK = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eK
	df = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = df
	Fn1129(m, b+424, b+564, b+576)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
aJ:
	p = 0
	goto h
aI:
	Fn286(m, b+576)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+576))
	if en != 1 {
		goto aQ
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = er
aR:
	es = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto aN
aQ:
	Fn189(m, b+528)
	a = m.M
	goto aR
aK:
	c8 = m.G1
	c9 = Fn272(m, c8+507016, b+564)
	a = m.M
	ba = c9
	goto aL
aM:
	n = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	Fn848(m, b+64, b+60, l2, l3)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if db != 1 {
		goto aO
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	Fn1128(m, b+72, b+24, b+576)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto i
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ct, cu, cv, b, cw, Q, aJ, aK, R, aL, aM, S, A, c, cx, aN int32
	var aO, aP, T, aQ, aR, h, aS, aT, aU, ae, af, aV, ag, r, cy, ah int32
	var cz, cA, ai, aW, cB, E, F, aX, aj, U, cC, w, ak, aY, cD, aZ int32
	var al, cE, cF, cG, cH, cI, am, G, a0, i, a1, a2, an, cJ, cK, a3 int32
	var cL, a4, a5, ao, ap, a6, a7, H, cM, cN, aq, cO, cP, cQ, cR, V int32
	var cS, a8, a9, ba, ar, W, bb, j, bc, bd, as, at, x, be, k, au int32
	var av, cT, cU, bf, cV, bg, aw, ax, bh, bi, I, cW, cX, bj, cY, cZ int32
	var c0, X, c1, bk, bl, c2, c3, bm, bn, c4, c5, c6, c7, bo, bp, c8 int32
	var bq, c9, da, br, B, Y, db, dc, dd, bs, de, df, dg, dh, di, dj int32
	var bt, bu, e, dk, bv, bw, bx, by, bz, Z, u, y, ay, bA, bB, bC int32
	var dl, bD, dm, aa, dn, do, dp, dq, bE, J, bF, bG, az, l, s, K int32
	var dr, bH, aA, ds, bI, dt, f, g, v, bJ, du, dv, dw, dx, bK, n int32
	var o, p, C, bL, bM, aB, bN, bO, bP, bQ, bR, bS, bT, dy, bU, bV int32
	var bW, bX, aC, t, bY, dz, dA, dB, dC, ab, L, dD, dE, dF, bZ, dG int32
	var N, b0, dH, O, dI, aD, ac, dJ, dK, dL, dM, dN, b1, dO, b2, d int32
	var dP, aE, dQ, q, b3, b4, dR, dS, dT, b5, b6, b7, b8, aF, b9, dU int32
	var ca, aG, dV, ad, dW, z, aH, cb, dX, cc, aI, cd, dY, dZ, d0, d1 int32
	var d2, d3, d4, ce, cf, d5, d6, d7, D, d8, cg, ch, d9, ci, cj, ea int32
	var eb, ec, ed, ck, P, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, cl, cm, cn, co, cp, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, cq, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, cr, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, cs, fJ, fK, fL, fM, fN int64
	ct = l2
	cu = l5
	cv = m.G0
	b = cv - 432
	m.G0 = b
	cw = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch cw {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cx == -1 {
		goto I
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aN = 72
	aO = S * aN
	aP = c + aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	T = A * aN
	aQ = 56
	aR = base.I32_div_u_s(T, aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + aQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 431
	if S == 0 {
		ao = c
		goto m
	}
	h = b + 120
	aS = 4
	aT = 0
	aU = c
	ae = aT
	af = aT
J:
	aV = c + af
	base.MemoryCopy(m, b+216, aV, int32(72))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch ag {
	default:
	case 1:
		goto K
	case 2:
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r != 0 {
		goto M
	}
	E = r
	F = 1
	P = base.I64_extend_i32_u(r)
n:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aX == -1 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aj != aX {
		goto u
	}
	U = b + 272
	cC = m.G0
	w = cC - 16
	m.G0 = w
	ak = 4
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	cD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aZ = aY << 1
	if uint32(ak) < uint32(aZ) {
		goto O
	}
	al = ak
P:
	Fn259(m, w+ak, aY, cD, al, 8, 16)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cE != 1 {
		goto Q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, cF, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 432
	return
o:
	Fn434(m, l0, e)
	a = m.M
	goto a
v:
	Fn224(m, l1)
	a = m.M
	goto a
h:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c8
	fo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fo
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(cu)
	bq = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[28]))))
	if c9 != 3 {
		goto R
	}
	bs = bq + 509952
S:
	de = *(*int32)(unsafe.Add(a, uint32(bs)))
	df = m.G9
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	Fn222(m, b+216, dg, de)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dh != 1 {
		goto T
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fs
	di = m.G1
	Fn978(m, b+296)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[0])))
	if 0 < dj {
		goto U
	}
	Fn224(m, l1)
	a = m.M
p:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fw
	goto a
i:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[0])))
	if c7 <= 0 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bo {
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp
	if bp != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto a
e:
	if aq == 0 {
		goto h
	}
	goto i
V:
	Fn2746(m, ax, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2746(m, ap, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c4 = m.G1
	c5 = m.G1
	Fn217(m, c5+206009, 145, c4+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn194(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bj == -1 {
		goto b
	}
	switch bj {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
b:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[0])))
	if c3 <= 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bn
	if bn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto a
F:
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
	goto q
H:
	R = m.Env.Malloc(m, int32(8))
	a = m.M
	if R == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 132
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 43890
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aM + 493408
	goto q
G:
	Q = m.Env.Malloc(m, int32(8))
	a = m.M
	if Q == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 69
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 43764
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK + 493408
	goto q
I:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	ba = 72
	ar = c + S*ba
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	W = A * ba
	bb = base.I32_div_u_s(W, int32(56))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 431
	if S == 0 {
		aw = c
		goto w
	}
	j = b + 240
	bc = b + 224
	bd = 0
	as = bd
	at = bd
ae:
	x = c + at
	be = 72
	base.MemoryCopy(m, bc, x, be)
	k = c + as
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	eH = *(*int64)(unsafe.Add(a, uint32(x+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(x+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(x+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(x+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(x+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eL
	au = x + be
	av = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cT == -1 {
		bf = b + 228
		goto x
	}
	Fn1883(m, b+104, bc)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cU != 1 {
		bf = b + 104 | 4
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	eM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eP
	if av == -1 {
		goto af
	}
	Fn980(m, b+280)
	a = m.M
af:
	Fn979(m, b+376)
	a = m.M
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eU
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 1
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	aw = k
w:
	Fn1884(m, b+72)
	a = m.M
	if A == 0 {
		I = c
		goto j
	}
	ax = bb * 56
	if W == ax {
		I = c
		goto j
	}
	if 55 < uint32(W) {
		goto ah
	}
	bh = 8
	if W == 0 {
		I = bh
		goto j
	}
	m.Env.Free(m, c)
	a = m.M
	I = bh
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	cW = base.I32_div_u_s(aw-c, int32(56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	Fn1885(m, b+72)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if fa != 1 {
		goto ai
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = fe
	Fn978(m, b+56)
	a = m.M
	goto i
m:
	Fn1884(m, b+72)
	a = m.M
	if A == 0 {
		H = c
		goto k
	}
	ap = aR * 56
	if T == ap {
		H = c
		goto k
	}
	if 55 < uint32(T) {
		goto aj
	}
	a6 = 8
	if T == 0 {
		H = a6
		goto k
	}
	m.Env.Free(m, c)
	a = m.M
	H = a6
k:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aR
	cM = base.I32_div_u_s(ao-c, int32(56))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cM
	Fn1885(m, b+72)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if cq != 1 {
		goto ak
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eF
	Fn978(m, b+216)
	a = m.M
al:
	aq = base.I32_wrap_i64(cq)
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch cO {
	case 0:
		goto am
	case 1:
		goto an
	default:
		goto e
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	ao = c + a4
	goto m
L:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	E = aU
	F = base.I32_wrap_i64(ck)
	P = int64(uint64(ck) >> 32)
	goto n
K:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[0])))
	if cA <= 0 {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
ap:
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = ai
	F = cB
	P = ed
	goto n
M:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = m.Env.Malloc(m, r)
	a = m.M
	if ah == 0 {
		goto Z
	}
	if r == 0 {
		goto aq
	}
	base.MemoryCopy(m, ah, cy, r)
aq:
	E = r
	F = ah
	P = base.I64_extend_i32_u(r)
	goto n
y:
	i = c + ae
	a1 = 72
	a2 = aV + a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a0
	base.MemoryCopy(m, b+104, b+216, a1)
	ee = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ei
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cJ == -1 {
		a3 = b + 104 | aS
		goto z
	}
	Fn1883(m, b+216, b+104)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cK != 1 {
		a3 = b + 216 | aS
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	ej = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = em
	if an == -1 {
		goto ar
	}
	Fn980(m, b+160)
	a = m.M
ar:
	Fn979(m, b+376)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = er
as:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 1
	es = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ev
	ao = i
	goto m
N:
	G = m.Env.Malloc(m, int32(48))
	a = m.M
	if G == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = P<<32 | base.I64_extend_i32_u(F)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	a0 = 1
	goto y
u:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	am = cI + aj<<4
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = P<<32 | base.I64_extend_i32_u(F)
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(am))) = ag
	a0 = aj + 1
	goto y
O:
	al = aZ
	goto P
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = al
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cH
	m.G0 = w + 16
	goto u
at:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+164))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(i))) = eB
	*(*int64)(unsafe.Add(a, uint32(i+48))) = ew
	*(*int32)(unsafe.Add(a, uint32(i+44))) = an
	*(*int32)(unsafe.Add(a, uint32(i+40))) = cL
	a4 = ae + 56
	a5 = af + 72
	if aO != a5 {
		aU = i
		ae = a4
		af = a5
		goto J
	}
	goto ao
z:
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	cl = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	if an != -2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	goto as
aj:
	a7 = m.Env.Realloc(m, c, ap)
	a = m.M
	if a7 == 0 {
		goto W
	}
	H = a7
	goto k
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	eG = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eG
	goto al
an:
	cR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[0])))
	if 0 < cS {
		goto au
	}
	Fn224(m, V)
	a = m.M
	goto e
am:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cP == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.Env.Free(m, cQ)
	a = m.M
	if aq != 0 {
		goto i
	}
	goto h
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	if aq != 0 {
		goto i
	}
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	aw = c + bg
	goto w
aw:
	e5 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = e9
	*(*int64)(unsafe.Add(a, uint32(k+48))) = eV
	*(*int32)(unsafe.Add(a, uint32(k+44))) = av
	*(*int32)(unsafe.Add(a, uint32(k+40))) = cV
	bg = as + 56
	if au != ar {
		as = bg
		at = at + 72
		goto ae
	}
	goto av
x:
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+284))
	eW = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e0
	if av != -2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto ag
ah:
	bi = m.Env.Realloc(m, c, ax)
	a = m.M
	if bi == 0 {
		goto V
	}
	I = bi
	goto j
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	ff = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ff
	goto h
ad:
	c0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[0])))
	if 0 < c1 {
		goto ax
	}
	Fn224(m, X)
	a = m.M
	goto b
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cY == 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.Env.Free(m, cZ)
	a = m.M
	goto b
ax:
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto b
ay:
	ea = m.G1
	Fn225(m, b+224, ea+40870, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	da = m.G0
	br = 16
	B = da - br
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y + 511932
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y + 67804
	db = m.G2
	Fn196(m, b+216, Y+509912, db+27, Y+40870, 15, B+4)
	a = m.M
	m.G0 = B + br
	dc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dc != 0 {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bs = dd
	goto S
T:
	e = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dk
	fx = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = fy
	if l6 == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
az:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	bx = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bx == bw {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bz = m.G2
	cr = 32
	Z = b + 112
	u = b + 224
	y = by + 44
	ay = by
	bA = bx * 56
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(y+-44)))
	if bB < 0 {
		goto aB
	}
	bC = 87
aC:
	switch bC + -58 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
l:
	ce = 56
	cf = bA + -56
	if cf != 0 {
		y = y + ce
		ay = ay + ce
		bA = cf
		goto aA
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if d5 != 0 {
		goto aF
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if d6 == 0 {
		goto r
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	m.Env.Free(m, d7)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Fn434(m, l0, e)
	a = m.M
	goto a
U:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto p
aG:
	Fn2746(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == -1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967296
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = do + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 104
	dp = Fn997(m, y, b+216)
	a = m.M
	if dp != 0 {
		goto aI
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bE = b + 8
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bG = 0
	az = J + bF
	if bF != 0 {
		goto aJ
	}
	n = J
	o = bG
	p = 0
c:
	if n == az {
		ab = o
		L = p
		goto s
	}
	C = az
aK:
	bL = -1
	bM = C + bL
	aB = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	if bL < aB {
		aC = bM
		t = aB
		goto aL
	}
	bN = C + -2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bP = base.I32_extend8_s(bO)
	if bP < -64 {
		goto aM
	}
	bW = bN
	bX = bO & 31
aN:
	aC = bW
	t = bX<<6 | aB&63
aL:
	if uint32(t+-9) < 5 {
		goto f
	}
	if t == 32 {
		goto f
	}
	if uint32(t) < 133 {
		goto d
	}
	bY = int32(uint32(t) >> 8)
	switch bY + -22 {
	case 0:
		goto aO
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto aP
	case 26:
		goto aQ
	default:
	}
	if bY != 0 {
		goto d
	}
	dB = m.G1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+462138+t&255))))
	if dC&1 == 0 {
		goto d
	}
f:
	if n != aC {
		C = aC
		goto aK
	}
	ab = o
	L = p
s:
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = ab - L
	*(*int32)(unsafe.Add(a, uint32(bE))) = J + L
	fz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(bz+8)<<(uint(cr)%64) | base.I64_extend_i32_u(b+376)
	dD = m.G1
	Fn214(m, b+176, dD+3268, b+216)
	a = m.M
	if dq == 0 {
		goto aR
	}
	m.Env.Free(m, J)
	a = m.M
aR:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fA
	dE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(bz+46)<<(uint(cr)%64) | base.I64_extend_i32_u(b+72)
	bZ = m.G1
	Fn214(m, b+216, bZ+3859, b+376)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	N = m.Env.PyUnicode_FromStringAndSize(m, bZ+205962, int32(8))
	a = m.M
	if N == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+224))
	O = m.Env.PyUnicode_FromStringAndSize(m, b0, dH)
	a = m.M
	if O == 0 {
		goto aU
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dI == 0 {
		goto aV
	}
	m.Env.Free(m, b0)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dG
	aD = m.Env.PyObject_VectorcallMethod(m, N, b+216, int32(-2147483646), int32(0))
	a = m.M
	if aD != 0 {
		goto B
	}
	ac = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ac == 0 {
		goto aW
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[16])))
	if dL == 2 {
		goto aX
	}
	Fn187(m, b+431)
	a = m.M
aX:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[17])))
	if dK == dN {
		goto aY
	}
	b1 = 0
	dO = m.G0
	b2 = 48
	d = dO - b2
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(b1)
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dP)
	Fn3039(m, d+36, d+47)
	a = m.M
	fB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = fE
	m.G0 = d + b2
	fF = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fI
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto C
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto D
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	if aD != 0 {
		goto aZ
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(Z))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	Fn558(m, b+104)
	a = m.M
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d3 < 1 {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, d4)
	a = m.M
	goto l
aE:
	bD = y + -36
	dm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dm == 0 {
		goto l
	}
	aa = bD
	goto A
aD:
	dl = *(*int32)(unsafe.Add(a, uint32(y+-36)))
	if dl == 0 {
		goto l
	}
	aa = ay + 8
	goto A
aB:
	bC = bB ^ -2147483648
	goto aC
aY:
	Fn193(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn189(m, b+376)
	a = m.M
	goto B
aU:
	dT = m.G1
	Fn167(m, dT+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dS = m.G1
	Fn167(m, dS+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	aE = m.G1
	dQ = m.G0
	q = dQ - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 431
	b3 = m.G2
	cs = 32
	b4 = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(b3+28)<<(uint(cs)%64) | base.I64_extend_i32_u(q+b4)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(b3+b4)<<(uint(cs)%64) | base.I64_extend_i32_u(q)
	dR = m.G1
	Fn217(m, dR+3518, q+16, aE+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 28
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	dF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF + 43833
	goto aS
aJ:
	l = J
	s = bG
a1:
	K = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if K <= -1 {
		goto a2
	}
	f = l + 1
	g = K & 255
t:
	v = f - l + s
	if uint32(g+-9) < 5 {
		goto g
	}
	if g == 32 {
		goto g
	}
	if uint32(g) < 133 {
		n = f
		o = v
		p = s
		goto c
	}
	bJ = int32(uint32(g) >> 8)
	switch bJ + -22 {
	case 0:
		goto a3
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		n = f
		o = v
		p = s
		goto c
	case 10:
		goto a4
	case 26:
		goto a5
	default:
	}
	if bJ != 0 {
		n = f
		o = v
		p = s
		goto c
	}
	du = m.G1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du+462138+g&255))))
	if dv&1 == 0 {
		n = f
		o = v
		p = s
		goto c
	}
g:
	if f != az {
		l = f
		s = v
		goto a1
	}
	bK = 0
	ab = bK
	L = bK
	goto s
a2:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bH = dr & 63
	aA = K & 31
	if !(4294967263 < uint32(K)) {
		f = l + 2
		g = aA<<6 | bH
		goto t
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bI = bH<<6 | ds&63
	if !(4294967280 <= uint32(K)) {
		f = l + 3
		g = bI | aA<<12
		goto t
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	f = l + 4
	g = bI<<6 | dt&63 | aA<<18&1835008
	goto t
a4:
	dw = m.G1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+462138+g&255))))
	if dx&2 == 0 {
		n = f
		o = v
		p = s
		goto c
	}
	goto g
a5:
	if g != 12288 {
		n = f
		o = v
		p = s
		goto c
	}
	goto g
a3:
	if g != 5760 {
		n = f
		o = v
		p = s
		goto c
	}
	goto g
a6:
	ab = o - n + C
	L = p
	goto s
aM:
	bQ = C + -3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bS = base.I32_extend8_s(bR)
	if bS < -64 {
		goto a7
	}
	bU = bQ
	bV = bR & 15
a8:
	bW = bU
	bX = bV<<6 | bP&63
	goto aN
a7:
	bT = C + -4
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bU = bT
	bV = dy&7<<6 | bS&63
	goto a8
d:
	goto a6
aP:
	dz = m.G1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz+462138+t&255))))
	if dA&2 != 0 {
		goto f
	}
	goto d
aQ:
	if t == 12288 {
		goto f
	}
	goto d
aO:
	if t == 5760 {
		goto f
	}
	goto d
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	Fn558(m, b+104)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= b9 {
		ca = aF
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b9 + 1
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	ca = dU
a9:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if aG != dV {
		goto E
	}
	ad = b + 416
	dW = m.G0
	z = dW - 16
	m.G0 = z
	aH = 4
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	dX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cc = cb << 1
	if uint32(aH) < uint32(cc) {
		goto ba
	}
	aI = aH
bb:
	cd = 4
	Fn3040(m, z+aH, cb, dX, aI, cd, cd)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dY != 1 {
		goto bc
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, dZ, d0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(d2+aG<<2))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aG + 1
	goto a0
ba:
	aI = cc
	goto bb
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d1
	m.G0 = z + 16
	goto E
aF:
	D = m.Env.Malloc(m, int32(20))
	a = m.M
	if D == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 29
	fN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = fN
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = d8
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg + 43861
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cg + 495284
	d9 = Fn1886(m, b+216)
	a = m.M
	m.Env.PyException_SetCause(m, e, d9)
	a = m.M
	goto r
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bI, b, w, bJ, n, o, p, U, N, bK, bL, bM, x, O, V, bN int32
	var W, bO, bP, bQ, s, X, bR, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, bS, q, g, A, bT, bU, bV, bW, bX, B, ak, bY, al int32
	var d, bZ, b0, b1, C, b2, b3, b4, b5, b6, D, am, b7, an, e, b8 int32
	var ao, ap, b9, P, ca, cb, cc, aq, Q, cd, ce, cf, cg, ch, ci, ar int32
	var as, cj, ck, at, au, av, aw, cl, cm, ax, E, cn, ay, az, co, cp int32
	var cq, cr, cs, y, ct, cu, cv, aA, aB, cw, h, i, j, aC, R, cx int32
	var cy, cz, z, S, aD, cA, aE, T, cB, cC, k, aF, cD, cE, cF, aG int32
	var aH, aI, aJ, aK, aL, t, cG, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, cH, cI, cJ, cK, cL, aY, aZ, r, u, c, F, cM, cN int32
	var cO, cP, cQ, G, a0, cR, a1, f, cS, cT, cU, a2, a3, cV, H, cW int32
	var v, cX, cY, a4, cZ, c0, a5, a6, c1, c2, c3, c4, a7, a8, a9, ba int32
	var bb, bc, I, bd, be, J, c5, c6, l, bf, bg, K, bh, bi, L, bj int32
	var c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, bk, bl, bm, bn, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bo, bp, bq, br int64
	var ej, ek, el, em, en, bs, bt, bu, bv, eo, ep, eq, er, bw, bx, by int64
	var bz, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, bA, bB, bC, bD, eP, eQ, eR, eS int64
	var eT, bE, bF, bG, bH, eU, eV, eW, eX int64
	bI = m.G0
	b = bI - 256
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if w == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if bJ != 0 {
		goto B
	}
	Fn2190(m, b+128, l1, l2, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if U == -1 {
		goto C
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = w
a:
	m.G0 = b + 256
	return
l:
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= bj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
D:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Fn2195(m, l0, c7, L, l2, c8)
	a = m.M
	goto b
m:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if cw != 0 {
		goto E
	}
	Fn2190(m, b+128, l1, l2, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = *(*int32)(unsafe.Add(a, uint32(b)+140))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aC == -1 {
		goto F
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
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
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if co != 2 {
		goto I
	}
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cp)
I:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if cq == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = Fn2191(m, cr, cs)
	a = m.M
	if y == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn754(m, b+128, ct, y)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cu != 1 {
		goto J
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	Fn2192(m, l0, b+32, l2)
	a = m.M
K:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
e:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = m.T0[cm].(func(*base.Module, int32) int32)(m, cl)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ax))) = cn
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
L:
	q = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = m.Env.PySet_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto M
	}
	A = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if A == 0 {
		goto N
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[16])))
	if bV == 2 {
		goto O
	}
	Fn187(m, b+255)
	a = m.M
O:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[17])))
	if bU == bX {
		goto H
	}
	B = b + 176
	ak = 0
	bY = m.G0
	al = 48
	d = bY - al
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bZ)
	Fn3039(m, d+36, d+47)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = dp
	m.G0 = d + al
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dy = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dF
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b9
j:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[0])))
	if 0 < ck {
		goto P
	}
	Fn224(m, s)
	a = m.M
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	Fn1980(m, b+128, w, b+24, b+28, b+12)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dh != 1 {
		goto Q
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bn
	di = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bm
	dj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bl
	dk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dl
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bR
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
	dc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dc
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if bK != 2 {
		goto R
	}
	x = N + 503068
S:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	V = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= V {
		W = O
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = V + 1
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	W = bN
T:
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 296
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1871(m, b+128, bQ+8, l2, l3)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if X == -1 {
		goto L
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto e
R:
	bL = m.G1
	bM = Fn272(m, bL+503064, b+128)
	a = m.M
	x = bM
	goto S
Q:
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
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	L = bS
	goto l
P:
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
U:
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
V:
	P = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dG
	ca = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if ca != 2 {
		goto W
	}
	aq = P + 501484
X:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	cd = *(*int32)(unsafe.Add(a, uint32(aq)))
	ce = m.Env.PyObject_GenericSetAttr(m, Q, cd, g)
	a = m.M
	if ce != -1 {
		goto Y
	}
	Fn286(m, b+128)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dH != 1 {
		goto Z
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dT
	cf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
ab:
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
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	b1 = m.Env.PySet_Add(m, g, b0)
	a = m.M
	if -1 < b1 {
		goto V
	}
	C = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if C == 0 {
		goto ac
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[16])))
	if b4 == 2 {
		goto ad
	}
	Fn187(m, b+255)
	a = m.M
ad:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[17])))
	if b3 == b6 {
		goto G
	}
	D = b + 136
	am = 0
	b7 = m.G0
	an = 48
	e = b7 - an
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(am)
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b8)
	Fn3039(m, e+36, e+47)
	a = m.M
	dq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = dt
	m.G0 = e + an
	du = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(q))) = dx
ae:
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
N:
	Fn189(m, b+176)
	a = m.M
	goto g
ac:
	Fn189(m, b+176)
	a = m.M
	goto ae
W:
	cb = m.G1
	cc = Fn272(m, cb+501480, b+128)
	a = m.M
	aq = cc
	goto X
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	ch = m.Env.PyObject_GenericSetAttr(m, Q, cg, s)
	a = m.M
	if ch != -1 {
		goto U
	}
	Fn286(m, b+128)
	a = m.M
	dU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dU != 1 {
		goto af
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d6
	ci = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ci
	goto ab
Z:
	Fn189(m, b+96)
	a = m.M
	goto aa
af:
	Fn189(m, b+64)
	a = m.M
	goto ag
J:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cv
	goto K
f:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = T
	if K == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Fn2195(m, l0, c5, J, l2, c6)
	a = m.M
	goto a
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1992(m, b+128, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cI != 1 {
		goto ai
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bz
	es = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = by
	et = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bx
	eu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bw
	ev = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ev
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cJ
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[0])))
	if 0 < cL {
		goto aj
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
		goto ak
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = br
	ej = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bq
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bp
	el = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bo
	em = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = em
	cF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cF
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
E:
	R = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ee
	cx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if cx != 2 {
		goto al
	}
	z = R + 503068
am:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aD {
		aE = S
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aD + 1
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = cA
an:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	cB = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB + 296
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1871(m, b+128, cC+8, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == -1 {
		goto ah
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	goto f
al:
	cy = m.G1
	cz = Fn272(m, cy+503064, b+128)
	a = m.M
	z = cz
	goto am
ak:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1980(m, b+128, b+8, b+24, b+28, b+12)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if en != 1 {
		goto ao
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bv
	eo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bu
	ep = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bt
	eq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bs
	er = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = er
	cG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cG
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		l = t
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = t
	goto c
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		J = t
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		J = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = t
	goto h
ai:
	r = b + 216
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = m.Env.PySet_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ap
	}
	F = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if F == 0 {
		goto aq
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[16])))
	if cO == 2 {
		goto ar
	}
	Fn187(m, b+255)
	a = m.M
ar:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[17])))
	if cN == cQ {
		goto as
	}
	G = b + 216
	a0 = 0
	cR = m.G0
	a1 = 48
	f = cR - a1
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a0)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cS)
	Fn3039(m, f+36, f+47)
	a = m.M
	ew = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = ez
	m.G0 = f + a1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eF = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eM
	cV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cV
k:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[0])))
	if 0 < c2 {
		goto at
	}
	Fn224(m, k)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = T
	if I == 0 {
		l = u
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		l = u
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		l = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	l = u
	goto c
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
as:
	Fn193(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
au:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn2194(m, b+128, u, c3, k)
	a = m.M
	eT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eT != 1 {
		goto av
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bH
	eU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bG
	eV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bF
	eW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bE
	eX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eX
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c4
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
aw:
	H = m.G1
	cW = m.G0
	v = cW - 16
	m.G0 = v
	eN = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = eN
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 15
	if cX != 2 {
		goto ax
	}
	a4 = H + 501500
ay:
	m.G0 = v + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	Fn2193(m, b+128, u, cZ, c)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eO != 1 {
		goto au
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bD
	eP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bC
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bB
	eR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bA
	eS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eS
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto k
ap:
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	cU = m.Env.PySet_Add(m, c, cT)
	a = m.M
	if -1 < cU {
		goto aw
	}
	Fn286(m, b+128)
	a = m.M
	eA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eA != 1 {
		goto az
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(r))) = eE
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto i
aq:
	Fn189(m, b+216)
	a = m.M
	goto i
az:
	Fn189(m, b+216)
	a = m.M
	goto aA
ax:
	cY = Fn272(m, H+501496, v)
	a = m.M
	a4 = cY
	goto ay
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	Fn1962(m, b+12)
	a = m.M
	J = u
	goto h
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bF, b, w, bG, n, o, p, T, L, bH, bI, bJ, x, N, U, bK int32
	var V, bL, bM, bN, s, W, bO, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, bP, q, g, z, bQ, bR, bS, bT, bU, A, aj, bV, ak int32
	var d, bW, bX, bY, B, bZ, b0, b1, b2, b3, C, al, b4, am, e, b5 int32
	var an, ao, b6, O, b7, b8, b9, ap, P, ca, cb, cc, cd, ce, cf, aq int32
	var ar, cg, ch, as, at, au, av, ci, cj, aw, D, ck, ax, ay, cl, cm int32
	var cn, h, i, j, az, Q, co, cp, cq, y, R, aA, cr, aB, S, cs int32
	var ct, k, aC, cu, cv, cw, aD, aE, aF, aG, aH, aI, t, cx, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, cy, cz, cA, cB, cC, aV int32
	var aW, r, u, c, E, cD, cE, cF, cG, cH, F, aX, cI, aY, f, cJ int32
	var cK, cL, aZ, a0, cM, G, cN, v, cO, cP, a1, cQ, cR, a2, a3, cS int32
	var cT, cU, cV, a4, a5, a6, a7, a8, a9, H, ba, bb, I, cW, cX, l int32
	var bc, bd, J, be, bf, K, bg, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, bh, bi, bj, bk, c9, da, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, bl, bm, bn, bo, d6, d7, d8, d9 int64
	var ea, bp, bq, br, bs, eb, ec, ed, ee, bt, bu, bv, bw, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, bx, by, bz, bA, eC, eD, eE, eF, eG, bB, bC, bD int64
	var bE, eH, eI, eJ, eK int64
	bF = m.G0
	b = bF - 256
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if w == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if bG != 0 {
		goto A
	}
	Fn2341(m, b+128, l1, l2, l3, l4)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if T == -1 {
		goto B
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = w
a:
	m.G0 = b + 256
	return
l:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= bg {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bg + 1
C:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn2342(m, l0, cY, K, l2, l3, cZ)
	a = m.M
	goto b
e:
	J = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = S
	if J == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto a
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
g:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn2342(m, l0, cW, I, l2, l3, cX)
	a = m.M
	goto a
d:
	H = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = S
	if H == 0 {
		l = u
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		l = u
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		l = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = u
	goto c
D:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn193(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn193(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if cl != 2 {
		goto G
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cm)
G:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if cn != 0 {
		goto H
	}
	Fn2341(m, b+128, l1, l2, l3, l4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = *(*int32)(unsafe.Add(a, uint32(b)+140))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az == -1 {
		goto I
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	goto a
f:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = m.T0[cj].(func(*base.Module, int32) int32)(m, ci)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ck
	if D == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
J:
	q = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = m.Env.PySet_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto K
	}
	z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if z == 0 {
		goto L
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[16])))
	if bS == 2 {
		goto M
	}
	Fn187(m, b+255)
	a = m.M
M:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	if bR == bU {
		goto F
	}
	A = b + 176
	aj = 0
	bV = m.G0
	ak = 48
	d = bV - ak
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aj)
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bW)
	Fn3039(m, d+36, d+47)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = dg
	m.G0 = d + ak
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dp = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dw
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b6
j:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	if 0 < ch {
		goto N
	}
	Fn224(m, s)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	Fn1980(m, b+128, w, b+24, b+28, b+12)
	a = m.M
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if c8 != 1 {
		goto O
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bk
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bj
	da = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bi
	db = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bh
	dc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dc
	bO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
A:
	L = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = c3
	bH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if bH != 2 {
		goto P
	}
	x = L + 503068
Q:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= U {
		V = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = U + 1
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	V = bK
R:
	bL = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bM + 296
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn2214(m, b+128, bN+8, l2, l3, l4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if W == -1 {
		goto J
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto f
P:
	bI = m.G1
	bJ = Fn272(m, bI+503064, b+128)
	a = m.M
	x = bJ
	goto Q
O:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	K = bP
	goto l
N:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto f
S:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	Fn398(m, b+12)
	a = m.M
	Fn1962(m, b+32)
	a = m.M
	K = P
	goto l
T:
	O = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dx
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if b7 != 2 {
		goto U
	}
	ap = O + 501484
V:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	ca = *(*int32)(unsafe.Add(a, uint32(ap)))
	cb = m.Env.PyObject_GenericSetAttr(m, P, ca, g)
	a = m.M
	if cb != -1 {
		goto W
	}
	Fn286(m, b+128)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dy != 1 {
		goto X
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dC
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dK
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cc
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto j
K:
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	bY = m.Env.PySet_Add(m, g, bX)
	a = m.M
	if -1 < bY {
		goto T
	}
	B = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if B == 0 {
		goto aa
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[16])))
	if b1 == 2 {
		goto ab
	}
	Fn187(m, b+255)
	a = m.M
ab:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[17])))
	if b0 == b3 {
		goto E
	}
	C = b + 136
	al = 0
	b4 = m.G0
	am = 48
	e = b4 - am
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(al)
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b5)
	Fn3039(m, e+36, e+47)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = dk
	m.G0 = e + am
	dl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(q))) = do
ac:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
L:
	Fn189(m, b+176)
	a = m.M
	goto h
aa:
	Fn189(m, b+176)
	a = m.M
	goto ac
U:
	b8 = m.G1
	b9 = Fn272(m, b8+501480, b+128)
	a = m.M
	ap = b9
	goto V
W:
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	ce = m.Env.PyObject_GenericSetAttr(m, P, cd, s)
	a = m.M
	if ce != -1 {
		goto S
	}
	Fn286(m, b+128)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if dL != 1 {
		goto ad
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dX
	cf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
	goto Z
X:
	Fn189(m, b+96)
	a = m.M
	goto Y
ad:
	Fn189(m, b+64)
	a = m.M
	goto ae
af:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1992(m, b+128, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cz != 1 {
		goto ag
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
	ef = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bv
	eg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bu
	eh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bt
	ei = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ei
	cA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[0])))
	if 0 < cC {
		goto ah
	}
	Fn224(m, k)
	a = m.M
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1992(m, b+128, cu)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cv != 1 {
		goto ai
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
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bn
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bm
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bl
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d9
	cw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
H:
	Q = m.G1
	d1 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d1
	co = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if co != 2 {
		goto aj
	}
	y = Q + 503068
ak:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741824 <= aA {
		aB = R
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = cr
al:
	S = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	cs = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs + 296
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn2214(m, b+128, ct+8, l2, l3, l4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aC == -1 {
		goto af
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	goto e
aj:
	cp = m.G1
	cq = Fn272(m, cp+503064, b+128)
	a = m.M
	y = cq
	goto ak
ai:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1980(m, b+128, b+8, b+24, b+28, b+12)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if ea != 1 {
		goto am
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
	eb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = br
	ec = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bq
	ed = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bp
	ee = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ee
	cx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cx
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		l = t
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = t
	goto c
am:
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
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		I = t
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		I = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = t
	goto g
ag:
	r = b + 216
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = m.Env.PySet_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto an
	}
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto ao
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[16])))
	if cF == 2 {
		goto ap
	}
	Fn187(m, b+255)
	a = m.M
ap:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[17])))
	if cE == cH {
		goto D
	}
	F = b + 216
	aX = 0
	cI = m.G0
	aY = 48
	f = cI - aY
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aX)
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cJ)
	Fn3039(m, f+36, f+47)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = em
	m.G0 = f + aY
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	es = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ez
	cM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cM
k:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[0])))
	if 0 < cT {
		goto aq
	}
	Fn224(m, k)
	a = m.M
	goto d
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn2194(m, b+128, u, cU, k)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eG != 1 {
		goto as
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
	eH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bD
	eI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bC
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bB
	eK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eK
	cV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cV
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
at:
	G = m.G1
	cN = m.G0
	v = cN - 16
	m.G0 = v
	eA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = eA
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 15
	if cO != 2 {
		goto au
	}
	a1 = G + 501500
av:
	m.G0 = v + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	Fn2193(m, b+128, u, cQ, c)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if eB != 1 {
		goto ar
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
	eC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bz
	eD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = by
	eE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bx
	eF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eF
	cR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cR
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto k
an:
	cK = *(*int32)(unsafe.Add(a, uint32(y)))
	cL = m.Env.PySet_Add(m, c, cK)
	a = m.M
	if -1 < cL {
		goto at
	}
	Fn286(m, b+128)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if en != 1 {
		goto aw
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(r))) = er
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto i
ao:
	Fn189(m, b+216)
	a = m.M
	goto i
aw:
	Fn189(m, b+216)
	a = m.M
	goto ax
au:
	cP = Fn272(m, G+501496, v)
	a = m.M
	a1 = cP
	goto av
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	Fn1962(m, b+12)
	a = m.M
	I = u
	goto g
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bU, b, U, bV, bW, bX, ai, bY, bZ, aj, b0, u, E, b1, b2, b3 int32
	var b4, b5, F, ak, b6, al, c, b7, G, b8, v, am, an, H, b9, ca int32
	var cb, cc, cd, I, ao, ce, ap, d, cf, aq, ar, cg, ch, ci, cj, as int32
	var ck, h, at, cl, r, A, au, av, cm, aw, ax, ay, az, aA, cn, w int32
	var V, aB, co, cp, cq, aC, aD, W, aE, aF, aG, X, cr, n, o, aH int32
	var cs, aI, ct, aJ, aK, aL, aM, aN, aO, cu, Y, aP, cv, aQ, aR, cw int32
	var aS, cx, aT, aU, cy, J, aV, aW, Z, g, aX, K, aa, x, B, aY int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, ab, i, aZ, C, ac int32
	var cK, cL, ad, cM, cN, y, a0, a1, a2, a3, ae, cO, j, a4, a5, cP int32
	var af, cQ, k, a6, a7, cR, s, L, a8, a9, p, cS, cT, cU, cV, cW int32
	var cX, t, cY, cZ, c0, ba, bb, bc, bd, be, bf, c1, bg, c2, bh, N int32
	var c3, c4, c5, c6, q, c7, ag, bi, z, O, c8, c9, da, db, dc, P int32
	var bj, dd, bk, e, de, D, bl, Q, df, dg, dh, di, dj, R, bm, dk int32
	var bn, f, dl, bo, bp, S, bq, br, dm, dn, do, dp, ah, dq, l, bs int32
	var bt, dr, ds, T, bu, bv int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, bw, bx, by int64
	var bz, bA, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, bB int64
	var bC, bD, bE, bF, bG, ep, eq, er, es, bH, bI, bJ, bK, et, eu, ev int64
	var ew, ex, bL, bM, bN, bO, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bP, bQ int64
	var bR, bS, eW, eX, eY, eZ, bT int64
	bU = m.G0
	b = bU - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	bV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW&32 != 0 {
		goto u
	}
	bX = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ai {
		goto v
	}
	bY = m.G14
	*(*int32)(unsafe.Add(a, uint32(bY))) = ai + 1
v:
	bZ = m.G14
	Fn1982(m, l0, U, bZ)
	a = m.M
a:
	m.G0 = b + 288
	return
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	u = m.Env.PyDict_Copy(m, U)
	a = m.M
	if u != 0 {
		goto w
	}
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto x
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[16])))
	if b3 == 2 {
		goto y
	}
	Fn187(m, b+287)
	a = m.M
y:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	if b2 == b5 {
		goto z
	}
	F = b + 152
	ak = 0
	b6 = m.G0
	al = 48
	c = b6 - al
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ak)
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(b7)
	Fn3039(m, c+36, c+47)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = dw
	m.G0 = c + al
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	G = b + 152
	dx = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dE
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b8
	goto a
b:
	if aj == 255 {
		goto B
	}
	W = aj
C:
	aE = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aG = aF * 76
	X = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if aF == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = X
	aH = aG
E:
	cs = *(*int32)(unsafe.Add(a, uint32(o+64)))
	if cs != n {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o+60)))
	ct = m.Env.Memcmp(m, aI, cr, n)
	a = m.M
	if ct == 0 {
		goto G
	}
F:
	aJ = aH + -76
	if aJ != 0 {
		o = o + 76
		aH = aJ
		goto E
	}
D:
	if W&255 != 0 {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if aK == 0 {
		goto I
	}
	aL = b + 96
	aM = 8
	Fn1889(m, aL, aK+aM, l4, l5)
	a = m.M
	Fn2442(m, b+48, b+12, b+aM, l3, aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO == -1 {
		s = aN
		goto g
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
c:
	T = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = aE
	if T == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bu {
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	if bv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto a
h:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cn == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if aB == 0 {
		goto K
	}
	m.T0[aB].(func(*base.Module, int32))(m, V)
	a = m.M
K:
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if co == 0 {
		goto b
	}
	m.Env.Free(m, V)
	a = m.M
	goto b
l:
	ay = m.G1
	Fn217(m, ay+211140, 81, ay+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn193(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
M:
	an = m.Env.PyDict_DelItem(m, u, v)
	a = m.M
	if -1 < an {
		goto N
	}
	H = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if H == 0 {
		goto O
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[16])))
	if cb == 2 {
		goto P
	}
	Fn187(m, b+287)
	a = m.M
P:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[17])))
	if ca == cd {
		goto L
	}
	I = b + 104
	ao = 0
	ce = m.G0
	ap = 48
	d = ce - ap
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ao)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cf)
	Fn3039(m, d+36, d+47)
	a = m.M
	dF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = dI
	m.G0 = d + ap
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dM
Q:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
N:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if -1 < an {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dU
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if cg == 3 {
		goto R
	}
	ch = Fn612(m, b+48)
	a = m.M
	as = ch
S:
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	h = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
T:
	cl = m.G17
	r = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A < 1073741824 {
		goto U
	}
	if h != r {
		goto i
	}
	goto h
x:
	Fn189(m, b+152)
	a = m.M
	goto A
O:
	Fn189(m, b+48)
	a = m.M
	goto Q
R:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ci != 1 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cj != 0 {
		goto l
	}
	as = b + 72
	goto S
i:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d2
	cm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cm
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	if A == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	if A != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	if h == r {
		goto h
	}
	goto i
o:
	if h == r {
		goto h
	}
	goto i
J:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[0])))
	if !(0 < cq) {
		Fn224(m, w)
		a = m.M
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
B:
	W = b0
	goto C
g:
	L = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = aE
	if L == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if W&255 != 0 {
		goto V
	}
	p = Fn541(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn2443(m, b+96, b+16, cS, p)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cT == 0 {
		goto W
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bG
	ep = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bF
	eq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bE
	er = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bD
	es = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = es
	cU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cU
d:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
X:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	af = m.G1
	cQ = m.G0
	k = cQ - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = af + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 287
	a6 = m.G2
	bC = 32
	a7 = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(a6+28)<<(uint(bC)%64) | base.I64_extend_i32_u(k+a7)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(a6+a7)<<(uint(bC)%64) | base.I64_extend_i32_u(k)
	cR = m.G1
	Fn217(m, cR+3518, k+16, af+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ae = m.G1
	cO = m.G0
	j = cO - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 461777
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae + 495332
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 287
	a4 = m.G2
	bB = 32
	a5 = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(a4+28)<<(uint(bB)%64) | base.I64_extend_i32_u(j+a5)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(a4+a5)<<(uint(bB)%64) | base.I64_extend_i32_u(j)
	cP = m.G1
	Fn217(m, cP+3518, j+16, ae+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn194(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cM = *(*int32)(unsafe.Add(a, uint32(l4)))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
ae:
	a1 = m.Env.PyDict_SetItem(m, cN, y, cM)
	a = m.M
	if -1 < a1 {
		goto p
	}
	Fn286(m, b+96)
	a = m.M
	eg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if eg != 1 {
		goto af
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	if -1 < a1 {
		s = l2
		goto g
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
H:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	cD = Fn436(m, b+96, cB, cA)
	a = m.M
	if cD != 0 {
		goto aa
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	ec = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ec
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	cI = Fn436(m, b+96, cG, cF)
	a = m.M
	if cI != 0 {
		goto Z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	ed = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto Y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
ag:
	C = m.Env.Malloc(m, int32(48))
	a = m.M
	if C == 0 {
		goto X
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = ee
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	ef = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = ef
	cL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cL
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	goto c
G:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+72)))
	if cu != 0 {
		goto ah
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aP {
		aQ = Y
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
	cv = *(*int32)(unsafe.Add(a, uint32(o)+56))
	aQ = cv
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	cw = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + 296
	aS = b + 96
	cx = *(*int32)(unsafe.Add(a, uint32(o)+68))
	aT = 8
	Fn1889(m, aS, cx+aT, l4, l5)
	a = m.M
	Fn2442(m, b+48, b+12, b+aT, l3, aS)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aU == -1 {
		goto aj
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ea
	cy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	J = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = aR
	if J == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1962(m, b+16)
	a = m.M
	s = cz
	goto g
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
ak:
	if n != 0 {
		goto al
	}
	aa = 1
r:
	x = m.Env.Malloc(m, int32(48))
	a = m.M
	if x == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	eb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eb
	B = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
al:
	K = Fn252(m, n, 1)
	a = m.M
	if K == 0 {
		goto ac
	}
	if n == 0 {
		aa = K
		goto r
	}
	base.MemoryCopy(m, K, aI, n)
	aa = K
	goto r
af:
	Fn189(m, b+48)
	a = m.M
	goto p
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5 + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	c6 = Fn436(m, b+96, c4, c3)
	a = m.M
	if c6 != 0 {
		goto am
	}
	q = b + 248
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	z = m.Env.PySet_New(m, int32(0))
	a = m.M
	if z != 0 {
		goto an
	}
	O = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if O == 0 {
		goto ao
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[16])))
	if da == 2 {
		goto ap
	}
	Fn187(m, b+287)
	a = m.M
ap:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[17])))
	if c9 == dc {
		goto aq
	}
	P = b + 248
	bj = 0
	dd = m.G0
	bk = 48
	e = dd - bk
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bj)
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(de)
	Fn3039(m, e+36, e+47)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = eF
	m.G0 = e + bk
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eV
	dm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dm
	if bi == 0 {
		goto ar
	}
	m.Env.Free(m, ag)
	a = m.M
ar:
	Fn398(m, b+92)
	a = m.M
	goto a
V:
	c1 = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= bg {
		goto as
	}
	c2 = m.G15
	*(*int32)(unsafe.Add(a, uint32(c2))) = bg + 1
as:
	bh = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	N = bh
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		N = t
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		N = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	N = t
	goto e
W:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn817(m, b+96, cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW == 1 {
		bH = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
		bI = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+100)) = bK
		et = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = et
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = bJ
		eu = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eu
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = bI
		ev = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ev
		*(*int64)(unsafe.Add(a, uint32(b)+124)) = bH
		ew = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ew
		cX = *(*int32)(unsafe.Add(a, uint32(b)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cX
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyDict_Clear(m, cY)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn1035(m, b+96, cZ, p)
	a = m.M
	ex = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if ex != 1 {
		goto at
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bO
	ey = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bN
	ez = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bM
	eA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bL
	eB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eB
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c0
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
au:
	Fn193(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ds = m.G1
	Fn167(m, ds+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn193(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ah = m.G1
	dq = m.G0
	l = dq - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 461777
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ah + 495332
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 287
	bs = m.G2
	bT = 32
	bt = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(bs+28)<<(uint(bT)%64) | base.I64_extend_i32_u(l+bt)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(bs+bt)<<(uint(bT)%64) | base.I64_extend_i32_u(l)
	dr = m.G1
	Fn217(m, dr+3518, l+16, ah+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if bi == 0 {
		goto ax
	}
	m.Env.Free(m, ag)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	Fn2444(m, b+96, b+48)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dn != 1 {
		goto ay
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bS
	eW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bR
	eX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bQ
	eY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bP
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eZ
	do = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = do
	goto a
ao:
	Fn189(m, b+248)
	a = m.M
	goto f
an:
	D = m.Env.PyUnicode_FromStringAndSize(m, ag, c7)
	a = m.M
	if D == 0 {
		goto av
	}
	bl = m.Env.PySet_Add(m, z, D)
	a = m.M
	if -1 < bl {
		goto s
	}
	Q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Q == 0 {
		goto az
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[16])))
	if dh == 2 {
		goto aA
	}
	Fn187(m, b+287)
	a = m.M
aA:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[17])))
	if dg == dj {
		goto au
	}
	R = b + 208
	bm = 0
	dk = m.G0
	bn = 48
	f = dk - bn
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bm)
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dl)
	Fn3039(m, f+36, f+47)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = eJ
	m.G0 = f + bn
s:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if -1 < bl {
		goto aw
	}
	S = b + 208
	eK = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eN
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
az:
	Fn189(m, b+208)
	a = m.M
	goto s
ay:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dp
	goto a
}
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dF, b, d, bG, dG, bH, bI, a2, u, bJ, bK, ab, a3, v, bL, bM int32
	var ac, bN, bO, bP, ay, dH, dI, dJ, dK, bQ, bR, dL, bS, dM, bT, B int32
	var a4, a5, bU, ad, bV, bW, a6, G, o, j, k, l, dN, f, H, a7 int32
	var V, c, dO, dP, dQ, dR, dS, dT, bX, bY, az, dU, bZ, b0, aA, a8 int32
	var b1, aB, w, ae, dV, af, b2, dW, dX, a9, aC, dY, J, ba, b3, dZ int32
	var b4, bb, d0, d1, d2, d3, d4, bc, ag, b5, b6, bd, be, d5, K, bf int32
	var b7, d6, b8, bg, d7, d8, d9, ea, eb, bh, aD, b9, ca, ec, aE, ed int32
	var L, bi, cb, ee, cc, bj, ef, eg, eh, ei, ej, aF, cd, ah, ce, ek int32
	var el, em, en, eo, ep, bk, bl, bm, bn, bo, h, i, e, bp, g, cf int32
	var cg, ch, ci, eq, er, cj, ck, aG, cl, cm, aH, cn, co, cp, cq, N int32
	var ai, es, et, eu, ev, ew, cr, ex, ey, cs, ct, ez, aI, cu, eA, C int32
	var cv, cw, cx, aJ, cy, cz, aK, cA, cB, O, bq, cC, eB, aj, eC, aL int32
	var eD, P, br, cD, bs, cE, eE, cF, bt, bu, eF, eG, eH, eI, eJ, eK int32
	var bv, bw, cG, bx, by, cH, cI, cJ, cK, bz, eL, Q, bA, cL, eM, cM int32
	var bB, eN, eO, eP, eQ, eR, cN, aM, cO, aN, cP, cQ, bC, cR, cS, aO int32
	var eS, ak, al, am, an, eT, eU, cT, cU, R, S, T, U, eV, eW, cV int32
	var cW, x, y, z, A, aP, cX, cY, aQ, cZ, c0, p, q, r, s, t int32
	var aR, c1, c2, aS, c3, c4, aT, aU, aV, aW, eX, E, I, F, bD, c5 int32
	var c6, eY, c7, bE, aX, eZ, c8, e0, e1, e2, aY, c9, e3, da, n, e4 int32
	var aZ, db, e5, D, dc, dd, de, df, e6, e7, e8, e9, a0, a1, dg, dh int32
	var W, X, Y, Z, aa, bF, di, dj, ao, ap, aq, ar, as, dk, dl, dm int32
	var dn, do, dp, dq, at, au, av, aw, ax, fa, dr, ds int32
	var fb, dt, du, dv, dw, dx, fc, dy, dz, dA, dB, dC, dD, dE, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	dF = m.G0
	b = dF - 528
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bH == 2 {
		goto K
	}
	bI = bH
L:
	if bI&1 != 0 {
		goto M
	}
	if bG != 1 {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a2 {
		ay = a2
		goto q
	}
	bO = a2
O:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	ay = bP
q:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if dH != 2 {
		goto P
	}
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dI)
P:
	if 1073741823 < ay {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
Q:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		goto R
	}
	a4 = b + 500
	a5 = 8
	bU = dJ + a5
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = d
	Fn2529(m, b+40, b+408)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	dD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	fd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	fe = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fi
	bW = b + 324
	a6 = b + 124
	G = b + 464
	o = bQ
	j = a5
	k = ad
	l = ad
a:
	Fn2529(m, b+408, b+144)
	a = m.M
	fj = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	fk = *(*int64)(unsafe.Add(a, uint32(a6)))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fl
	dN = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fm
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dN
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fo
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fp
	if a7 == -2 {
		E = o
		I = j
		F = k
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dO
	fq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fr
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ + 1
	if a7 == -1 {
		goto S
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dR
	fs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ft
	W = a7
	X = H
	Y = f
	Z = c
	aa = V
f:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	di = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < di {
		goto r
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dj
	if dj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
r:
	Fn2530(m, b+104)
	a = m.M
	ao = W
	ap = X
	aq = Y
	ar = Z
	as = aa
s:
	Fn1266(m, b+28)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		at = ao
		au = ap
		av = aq
		aw = ar
		ax = as
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		at = ao
		au = ap
		av = aq
		aw = ar
		ax = as
		goto g
	}
	dm = ao
	dn = ap
	do = aq
	dp = ar
	dq = as
T:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	at = dm
	au = dn
	av = do
	aw = dp
	ax = dq
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	fY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fZ
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fa
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	m.G0 = b + 528
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto n
U:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if bG != 1 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 < 1073741824 {
		bO = a3
		goto O
	}
	ay = a3
	goto q
K:
	bI = dG
	goto L
N:
	u = m.Env.Malloc(m, int32(72))
	a = m.M
	if u == 0 {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
X:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	bK = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	fb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = fb
	ab = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dt
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = bK
	bN = u
	goto t
W:
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto U
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	bM = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	fc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = fc
	ac = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dy
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = bM
	bN = v
	goto t
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c5 {
		goto u
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c6
	if c6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	Fn2530(m, b+104)
	a = m.M
	if F == 0 {
		goto Z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a0 = 0
	a1 = eY
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(B)))
	if dg <= 1073741823 {
		goto ab
	}
	at = a0
	au = a1
	av = E
	aw = I
	ax = F
	goto g
R:
	eX = m.G1
	Fn167(m, eX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V
	Fn1874(m, b+208, dK+a5, b+192, l3)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	switch bX + 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	case 3:
		goto ae
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fH
	el = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = el
	em = *(*int32)(unsafe.Add(a, uint32(b)+224))
	en = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+212))
	p = bX
	q = ep
	r = em
	s = eo
	t = en
b:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto af
	}
	if 1073741823 < aR {
		goto h
	}
	c1 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 == 0 {
		goto v
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto ag
	}
	if 1073741823 < aS {
		W = p
		X = q
		Y = r
		Z = s
		aa = t
		goto f
	}
	c3 = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		W = p
		X = q
		Y = r
		Z = s
		aa = t
		goto f
	}
ah:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = p
	X = q
	Y = r
	Z = s
	aa = t
	goto f
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = aT
	j = aU
	k = aV
	l = aW
	goto a
d:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto ai
	}
	if 1073741823 < aP {
		goto j
	}
	cX = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX == 0 {
		goto w
	}
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto aj
	}
	if 1073741823 < aQ {
		o = x
		j = y
		k = z
		l = A
		goto a
	}
	cZ = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		o = x
		j = y
		k = z
		l = A
		goto a
	}
	aT = x
	aU = y
	aV = z
	aW = A
	goto i
x:
	cf = 0
	cg = base.B2i32(dS != cf) & base.B2i32(dT == -2)
	if cg != 0 {
		goto ak
	}
	ch = cf
al:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ch)
	if bQ&1 != 0 {
		goto am
	}
	Fn1874(m, b+264, bU, b+200, l3)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ci == -1 {
		N = bp
		goto y
	}
	O = ci
	bq = bp
an:
	switch O {
	case 0:
		goto ao
	default:
	case 2:
		goto ap
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fQ
	eS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eS
	ak = *(*int32)(unsafe.Add(a, uint32(b)+280))
	al = *(*int32)(unsafe.Add(a, uint32(b)+276))
	am = *(*int32)(unsafe.Add(a, uint32(b)+272))
	an = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == 0 {
		p = O
		q = an
		r = ak
		s = am
		t = al
		goto b
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[0])))
	if 0 < eU {
		goto aq
	}
	Fn224(m, g)
	a = m.M
	p = O
	q = an
	r = ak
	s = am
	t = al
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bo
	Fn1885(m, b+248)
	a = m.M
	h = bk
	i = bl
	e = bm
	bp = bn
	g = 0
	goto x
ar:
	bk = ae
	bl = a8
	bm = b1
	bn = aB
	bo = w + 72
	goto o
as:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn1259(m, b+208)
	a = m.M
	x = o
	y = j
	z = k
	A = l
	goto d
ac:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h = o
	i = j
	e = k
	bp = l
	g = ek
	goto x
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	az = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = az
	bZ = bY * 72
	b0 = az + bZ
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b0
	if bY == 0 {
		bk = o
		bl = j
		bm = k
		bn = l
		bo = az
		goto o
	}
	aA = 0
	a8 = j
	b1 = k
	aB = l
av:
	w = az + aA
	ae = *(*int32)(unsafe.Add(a, uint32(w+56)))
	if ae == -2 {
		goto ar
	}
	fu = *(*int64)(unsafe.Add(a, uint32(w+60)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = fu
	dV = *(*int32)(unsafe.Add(a, uint32(w+68)))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ae
	fv = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fB
	af = m.Env.Malloc(m, int32(5))
	a = m.M
	if af == 0 {
		goto au
	}
	b2 = m.G1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(af)+4)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(af))) = dX
	if ae == -1 {
		goto aw
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if a9 != ae {
		goto z
	}
	aC = b + 320
	dY = m.G0
	J = dY - 16
	m.G0 = J
	ba = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b4 = b3 << 1
	if uint32(ba) < uint32(b4) {
		goto ax
	}
	bb = ba
ay:
	Fn259(m, J+ba, b3, dZ, bb, 8, 16)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if d0 != 1 {
		goto az
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, d1, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bk = ca
	bl = aF
	bm = ah
	bn = ah
	bo = b0
	goto o
A:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b5
	base.MemoryCopy(m, b+408, b+264, int32(72))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aB:
	Fn2520(m, b+336, H, c)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if bd == -1 {
		goto aC
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if be != bd {
		goto B
	}
	d5 = m.G0
	K = d5 - 16
	m.G0 = K
	bf = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b8 = b7 << 1
	if uint32(bf) < uint32(b8) {
		goto aD
	}
	bg = bf
aE:
	Fn259(m, K+bf, b7, d6, bg, 8, 16)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if d7 != 1 {
		goto aF
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, d8, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ag = m.Env.Malloc(m, int32(48))
	a = m.M
	if ag == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(ag))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 3
	b5 = 1
	goto A
z:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bc = d4 + a9<<4
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(bc))) = 21474836480
	b5 = a9 + 1
	goto A
ax:
	bb = b4
	goto ay
az:
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bb
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = d3
	m.G0 = J + 16
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b9
	base.MemoryCopy(m, b+336, b+408, int32(72))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aB != ec {
		aF = a8
		goto D
	}
	aE = b + 28
	ed = m.G0
	L = ed - 16
	m.G0 = L
	bi = 4
	cb = *(*int32)(unsafe.Add(a, uint32(aE)))
	ee = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cc = cb << 1
	if uint32(bi) < uint32(cc) {
		goto aG
	}
	bj = bi
aH:
	Fn259(m, L+bi, cb, ee, bj, 8, 72)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ef != 1 {
		goto aI
	}
	eg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, eg, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aD = m.Env.Malloc(m, int32(48))
	a = m.M
	if aD == 0 {
		goto as
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(aD))) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	b9 = 1
	ca = bd
	goto C
B:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+468))
	bh = eb + be<<4
	fC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(bh))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = fD
	b9 = be + 1
	ca = bh
	goto C
aD:
	bg = b8
	goto aE
aF:
	ea = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ea
	m.G0 = K + 16
	goto B
D:
	cd = 72
	base.MemoryCopy(m, aF+l*72+aA, b+336, cd)
	ah = aB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ce = aA + cd
	if bZ != ce {
		aA = ce
		a8 = aF
		b1 = ah
		aB = ah
		goto av
	}
	goto aA
aJ:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aF = ej
	goto D
aG:
	bj = cc
	goto aH
aI:
	ei = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ei
	m.G0 = L + 16
	goto aJ
ak:
	ch = bV
	goto al
y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == 0 {
		goto aK
	}
	Fn544(m, b+408, B, g, ai)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if es == 0 {
		goto aL
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fJ
	et = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+420))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+416))
	cr = 1
	p = cr
	q = cr
	r = eu
	s = ew
	t = ev
	goto b
am:
	if e == 0 {
		goto aM
	}
	if g == 0 {
		goto k
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[0])))
	if 0 < er {
		goto aN
	}
	Fn224(m, g)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto aO
	}
	if 1073741823 < aG {
		goto l
	}
	cl = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl == 0 {
		goto E
	}
l:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto aP
	}
	if 1073741823 < aH {
		E = h
		I = i
		F = e
		goto c
	}
	cn = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		E = h
		I = i
		F = e
		goto c
	}
aQ:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = h
	I = i
	F = e
	goto c
aM:
	Fn1874(m, b+264, bU, b+200, l3)
	a = m.M
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cq != -1 {
		O = cq
		bq = cp
		goto an
	}
	N = cp
	goto y
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
E:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto l
aO:
	if 1073741823 < aG {
		goto l
	}
	cm = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto l
	}
	goto E
aP:
	if 1073741823 < aH {
		E = h
		I = i
		F = e
		goto c
	}
	co = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		E = h
		I = i
		F = e
		goto c
	}
	goto aQ
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto aR
	}
	if 1073741823 < aJ {
		goto m
	}
	cy = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy == 0 {
		goto F
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto aS
	}
	if 1073741823 < aK {
		o = h
		j = i
		k = e
		l = N
		goto a
	}
	cA = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		o = h
		j = i
		k = e
		l = N
		goto a
	}
	aT = h
	aU = i
	aV = e
	aW = N
	goto i
aL:
	if dL == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ez) <= uint32(bR) {
		goto e
	}
	aI = m.Env.Malloc(m, int32(10))
	a = m.M
	if aI == 0 {
		goto aT
	}
	cu = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(aI)+8)) = uint16(eA)
	fK = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(aI))) = fK
	C = m.Env.Malloc(m, int32(72))
	a = m.M
	if C == 0 {
		goto aU
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cv + 1
aV:
	cw = -1
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = cw
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bR
	*(*int64)(unsafe.Add(a, uint32(C)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	cx = 1
	p = 0
	q = cx
	r = h
	s = C
	t = cx
	goto b
aK:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[0])))
	if !(0 < ey) {
		Fn224(m, ai)
		a = m.M
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
aU:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto m
aR:
	if 1073741823 < aJ {
		goto m
	}
	cz = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto m
	}
	goto F
aS:
	if 1073741823 < aK {
		o = h
		j = i
		k = e
		l = N
		goto a
	}
	cB = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		o = h
		j = i
		k = e
		l = N
		goto a
	}
	aT = h
	aU = i
	aV = e
	aW = N
	goto i
p:
	if g == 0 {
		x = R
		y = S
		z = T
		A = U
		goto d
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[0])))
	if 0 < eW {
		goto aW
	}
	Fn224(m, g)
	a = m.M
	x = R
	y = S
	z = T
	A = U
	goto d
ap:
	Fn1259(m, b+264)
	a = m.M
	R = h
	S = i
	T = e
	U = bq
	goto p
aX:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if cg != 0 {
		goto aY
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aj) <= uint32(eC-e) {
		goto aZ
	}
	aL = b + 28
	eD = m.G0
	P = eD - 16
	m.G0 = P
	br = aj + e
	if uint32(aj) <= uint32(br) {
		goto a0
	}
	cD = 0
	Fn257(m, cD, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn1266(m, b+264|4)
	a = m.M
	R = h
	S = i
	T = e
	U = bq
	goto p
G:
	if eB == 0 {
		goto a1
	}
	m.Env.Free(m, cC)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	R = cR
	S = cS
	T = aO
	U = aO
	goto p
H:
	cG = 72
	bx = cC
	by = bv + bw*cG
	cH = aj * cG
	cI = bw
a2:
	base.MemoryCopy(m, b+408, bx, int32(72))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
a3:
	Fn2520(m, b+336, H, c)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if cK == -1 {
		goto a4
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bz != cK {
		goto I
	}
	eL = m.G0
	Q = eL - 16
	m.G0 = Q
	bA = 4
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cM = cL << 1
	if uint32(bA) < uint32(cM) {
		goto a5
	}
	bB = bA
a6:
	Fn259(m, Q+bA, cL, eM, bB, 8, 16)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if eN != 1 {
		goto a7
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, eO, eP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if aj == 0 {
		cR = h
		cS = i
		aO = e
		goto G
	}
	bv = i
	bw = e
	goto H
a8:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = eJ
	bw = eK
	goto H
a0:
	bs = 4
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	eE = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cF = cE << 1
	if uint32(br) < uint32(cF) {
		goto a9
	}
	bt = br
ba:
	if uint32(bt) < uint32(bs) {
		goto bb
	}
	bu = bt
bc:
	Fn259(m, P+bs, cE, eE, bu, 8, 72)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if eF != 1 {
		goto bd
	}
	eG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bt = cF
	goto ba
bb:
	bu = bs
	goto bc
bd:
	eI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bu
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = eI
	m.G0 = P + 16
	goto a8
be:
	cR = bC
	cS = bv
	aO = cQ
	goto G
J:
	aN = 72
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cO
	cP = b + 336
	base.MemoryCopy(m, cP, b+408, aN)
	base.MemoryCopy(m, by, cP, aN)
	cQ = cI + 1
	bC = cH + -72
	if bC != 0 {
		bx = bx + aN
		by = by + aN
		cH = bC
		cI = cQ
		goto a2
	}
	goto be
a4:
	aM = m.Env.Malloc(m, int32(48))
	a = m.M
	if aM == 0 {
		goto aX
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(aM))) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	cO = 1
	goto J
I:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cN = eR + bz<<4
	fL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(cN))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = fM
	cO = bz + 1
	goto J
a5:
	bB = cM
	goto a6
a7:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = eQ
	m.G0 = Q + 16
	goto I
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		p = O
		q = an
		r = ak
		s = am
		t = al
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		p = O
		q = an
		r = ak
		s = am
		t = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = O
	q = an
	r = ak
	s = am
	t = al
	goto b
aW:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		x = R
		y = S
		z = T
		A = U
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		x = R
		y = S
		z = T
		A = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = R
	y = S
	z = T
	A = U
	goto d
w:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
ai:
	if 1073741823 < aP {
		goto j
	}
	cY = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto j
	}
	goto w
aj:
	if 1073741823 < aQ {
		o = x
		j = y
		k = z
		l = A
		goto a
	}
	c0 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		o = x
		j = y
		k = z
		l = A
		goto a
	}
	aT = x
	aU = y
	aV = z
	aW = A
	goto i
v:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
af:
	if 1073741823 < aR {
		goto h
	}
	c2 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto h
	}
	goto v
ag:
	if 1073741823 < aS {
		W = p
		X = q
		Y = r
		Z = s
		aa = t
		goto f
	}
	c4 = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		W = p
		X = q
		Y = r
		Z = s
		aa = t
		goto f
	}
	goto ah
Z:
	if dM == 0 {
		goto bf
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(c7) < uint32(bS) {
		goto bg
	}
bf:
	bE = m.Env.PyFrozenDict_New(m, B)
	a = m.M
	if bE != 0 {
		goto bh
	}
	aX = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aX == 0 {
		goto bi
	}
	eZ = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[16])))
	if e0 == 2 {
		goto bj
	}
	Fn187(m, b+527)
	a = m.M
bj:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[17])))
	if c8 == e2 {
		goto bk
	}
	aY = b + 488
	c9 = 0
	e3 = m.G0
	da = 48
	n = e3 - da
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(c9)
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(e4)
	Fn3039(m, n+36, n+47)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aY))) = fU
	m.G0 = n + da
	df = c8
bl:
	fW = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fX
	e6 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	ao = 1
	ap = df
	aq = e7
	ar = e9
	as = e8
	goto s
bh:
	Fn1266(m, b+28)
	a = m.M
	a0 = -1
	a1 = bE
	goto aa
bm:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn193(m, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn189(m, b+488)
	a = m.M
	df = bE
	goto bl
bg:
	aZ = m.Env.Malloc(m, int32(10))
	a = m.M
	if aZ == 0 {
		goto bn
	}
	db = m.G1
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(db)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(aZ)+8)) = uint16(e5)
	fV = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = fV
	D = m.Env.Malloc(m, int32(72))
	a = m.M
	if D == 0 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dc + 1
bo:
	dd = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = dd
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = c7
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = bS
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	de = 1
	ao = 0
	ap = de
	aq = E
	ar = D
	as = de
	goto s
ab:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dh
	if dh != 0 {
		at = a0
		au = a1
		av = E
		aw = I
		ax = F
		goto g
	}
	dm = a0
	dn = a1
	do = E
	dp = I
	dq = F
	goto T
}
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, eF, c, b, d, eG, az, eH, aZ, aA, eI, eJ, a0, aB, a1, eK int32
	var bK, eL, a2, bL, eM, bM, eN, eO, ak, bN, eP, bO, bP, bQ, a3, a4 int32
	var a5, a6, a7, eQ, ah, bR, al, am, an, ao, eR, eS, a8, bS, eT, ap int32
	var eU, eV, a9, bT, eW, bU, eX, eY, aq, bV, eZ, bW, ba, bb, bX, e0 int32
	var e1, bY, f, e2, e3, e4, e5, bZ, g, e6, e7, e8, e9, b0, h, fa int32
	var fb, b1, fc, fd, b2, i, fe, ff, fg, fh, b3, j, fi, fj, b4, fk int32
	var k, fl, ar, as, at, au, b5, b6, fm, l, fn, fo, fp, b7, n, fq int32
	var fr, b8, fs, ft, b9, o, fu, fv, fw, fx, ca, p, fy, fz, aC, fA int32
	var cb, fB, bc, cc, fC, cd, fD, fE, aD, ce, fF, cf, bd, be, bf, bg int32
	var bh, fG, ai, aE, aF, cg, aG, aH, fH, fI, bi, ch, fJ, av, fK, fL int32
	var bj, ci, fM, cj, fN, fO, aI, ck, fP, cl, cm, cn, co, fQ, q, fR int32
	var fS, fT, cp, r, fU, fV, fW, fX, cq, s, fY, fZ, f0, f1, cr, t int32
	var f2, f3, cs, f4, f5, ct, u, f6, f7, f8, f9, cu, v, ga, gb, aJ int32
	var aK, aL, aM, cv, bk, bl, bm, bn, cw, gc, w, gd, ge, gf, cx, x int32
	var gg, gh, cy, gi, gj, cz, y, gk, gl, gm, gn, cA, z, gp, gq, cB int32
	var cC, aN, bo, gr, gs, gt, bp, cD, gu, cE, gv, gw, aO, cF, gx, cG int32
	var cH, gy, cI, bq, aP, cJ, cK, cL, A, cM, gz, gA, br, cN, gB, aw int32
	var gC, gD, gE, bs, cO, gF, cP, gG, gH, aQ, cQ, bt, gI, cR, gJ, gK int32
	var gL, cS, B, gM, gN, gO, gP, cT, C, gQ, gR, gS, gT, cU, D, gU int32
	var gV, cV, gW, gX, cW, E, gY, gZ, g0, g1, cX, F, g2, g3, cY, g4 int32
	var G, g5, cZ, bu, c0, g6, H, g7, g8, g9, c1, I, ha, hb, c2, hc int32
	var hd, c3, J, he, hf, hg, hh, c4, K, hi, hj, aR, bv, hk, c5, bw int32
	var bx, hl, ax, c6, hm, hn, by, c7, ho, ay, hp, c8, hq, bz, c9, hr int32
	var da, hs, ht, aS, db, hu, dc, hv, bA, dd, hw, de, hx, hy, aT, df int32
	var bB, hz, dg, hA, hB, dh, L, hC, hD, di, hE, hF, dj, N, hG, hH int32
	var hI, hJ, dk, O, hK, hL, dl, hM, P, hN, hO, hP, dm, Q, hQ, hR int32
	var hS, hT, dn, R, hU, hV, hW, hX, do, S, hY, hZ, dp, h0, h1, dq int32
	var T, h2, h3, h4, h5, dr, U, h6, h7, ds, h8, V, h9, ia, ib, ic int32
	var bC, dt, id, du, ie, ig, aU, dv, ih, dw, dx, dy, dz, dA, ii, dB int32
	var bD, aV, dC, dD, ij, ik, dE, aW, dF, dG, e, dH, il, im, bE, dI int32
	var in, ag, io, ip, iq, bF, dJ, ir, dK, is, it, aX, dL, dM, aY, iu int32
	var dN, dO, iv, W, iw, ix, iy, dP, iz, iA, dQ, X, iB, iC, iD, iE int32
	var dR, Y, iF, iG, iH, iI, dS, Z, iJ, iK, dT, iL, iM, dU, aa, iN int32
	var iO, iP, iQ, dV, ab, iR, iS, dW, iT, ac, iU, iV, iW, dX, ad, iX int32
	var iY, dY, iZ, i0, dZ, ae, i1, i2, i3, i4, d0, af, i5, i6, bG, bH int32
	var bI, bJ int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var i7, i8, ex, ey, ez, eA, eB, eC, eD, eE int64
	aj = 0
	eF = m.G0
	c = eF - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(d) < uint32(b) {
		goto p
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+344)))
	if eG == 0 {
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eH != 0 {
		a0 = az
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aZ == 0 {
		goto r
	}
	if az&1 != 0 {
		cC = aZ
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aA != 0 {
		goto s
	}
	eI = Fn2634(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eI
a:
	m.G0 = c + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG
	goto a
s:
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aA) <= uint32(ib) {
		goto t
	}
	dx = 0
	dy = aj
	dz = aj
u:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ii = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dB = (ii + -1) & -8
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+16))
	m.T0[dC].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, aZ+dB+8, bD, aV, b, d)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dD {
	default:
	case 1:
		goto v
	case 2:
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = dD
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK
	goto a
y:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ia
	i7 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i7
	goto g
h:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aR != 0 {
		goto z
	}
	bv = m.Env.Malloc(m, int32(2))
	a = m.M
	if bv == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
f:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aN != 0 {
		goto B
	}
	bo = m.Env.Malloc(m, int32(2))
	a = m.M
	if bo == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
D:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if cB == 0 {
		goto h
	}
	cC = cB
	goto f
r:
	if az&1 != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aC != 0 {
		goto E
	}
	fA = Fn2634(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fA
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	if aB != 0 {
		goto F
	}
	a1 = m.Env.Malloc(m, int32(2))
	a = m.M
	if a1 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a1
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
q:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eJ == 0 {
		goto D
	}
	a0 = 1
	goto e
G:
	Fn2746(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aB) <= uint32(bK) {
		goto H
	}
	a3 = 0
	a4 = aj
	a5 = aj
I:
	if uint32(b) < uint32(d) {
		goto J
	}
	bG = a3
	bH = a4
	bI = a5
	bJ = b
	goto b
K:
	fw = m.G1
	fx = m.G0
	ca = 32
	p = fx - ca
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a2
	fy = m.G2
	d8 = base.I64_extend_i32_u(fy+ca) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = d8 | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d8 | base.I64_extend_i32_u(p+12)
	fz = m.G1
	Fn217(m, fz+1375, p+16, fw+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b8 = 0
	fs = m.G1
	ft = m.G0
	b9 = 32
	o = ft - b9
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b8
	fu = m.G2
	d7 = base.I64_extend_i32_u(fu+b9) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = d7 | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d7 | base.I64_extend_i32_u(o+12)
	fv = m.G1
	Fn217(m, fv+1375, o+16, fs+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fo = m.G1
	fp = m.G0
	b7 = 32
	n = fp - b7
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ak
	fq = m.G2
	d6 = base.I64_extend_i32_u(fq+b7) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = d6 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = d6 | base.I64_extend_i32_u(n+12)
	fr = m.G1
	Fn217(m, fr+1375, n+16, fo+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b6 = m.G1
	fm = m.G0
	l = fm - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b6 + 206488
	fn = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(fn)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = b6 + 527376
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
H:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	a2 = int32(uint32(aB)>>(uint(eL)%32)) + -2
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bL) <= uint32(a2) {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bM = eM + a2*12
	eN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if eN == 0 {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(eO)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(bN) <= uint32(ak) {
		goto M
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(eP+ak<<2)))
	if uint32(b) < uint32(bO) {
		goto N
	}
	bP = b - bO
	bQ = 1
	if a0&bQ != 0 {
		goto O
	}
	a3 = bQ
	a4 = ak
	a5 = bP
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(b) < uint32(a6) {
		goto P
	}
	a7 = b
Q:
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ah = b
	bR = aB
	al = a3
	am = a4
	an = a5
	ao = b
R:
	if a7 == ah {
		goto S
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+ah))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+eR))))
	a8 = bR + eS
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bS) <= uint32(a8) {
		goto T
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(eT+a8<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(eU) < uint32(ap) {
		ar = al
		as = am
		at = an
		au = ao
		goto c
	}
	if ap == 0 {
		bG = al
		bH = am
		bI = an
		bJ = ao
		goto b
	}
	if uint32(bK) < uint32(ap) {
		ar = al
		as = am
		at = an
		au = ao
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	a9 = int32(uint32(ap)>>(uint(eV)%32)) + -2
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bT) <= uint32(a9) {
		goto U
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = eW + a9*12
	eX = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if eX == 0 {
		goto V
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(eY)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(bV) <= uint32(aq) {
		goto W
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(eZ+aq<<2)))
	ba = ah + 1
	if uint32(ba) < uint32(bW) {
		goto X
	}
	bb = ah - bW + 1
	if uint32(b) < uint32(bb) {
		ar = al
		as = am
		at = an
		au = ao
		goto c
	}
	bX = 1
	if a0&bX != 0 {
		goto Y
	}
	ar = bX
	as = aq
	at = bb
	au = ba
c:
	b5 = ah + 1
	if d == b5 {
		bG = ar
		bH = as
		bI = at
		bJ = au
		goto b
	}
	ah = b5
	bR = ap
	al = ar
	am = as
	an = at
	ao = au
	goto R
P:
	a7 = a6
	goto Q
X:
	b4 = m.G1
	fk = m.G0
	k = fk - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b4 + 206488
	fl = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = b4 + 527376
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	fg = m.G1
	fh = m.G0
	b3 = 32
	j = fh - b3
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	fi = m.G2
	d5 = base.I64_extend_i32_u(fi+b3) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d5 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d5 | base.I64_extend_i32_u(j+12)
	fj = m.G1
	Fn217(m, fj+1375, j+16, fg+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	b1 = 0
	fc = m.G1
	fd = m.G0
	b2 = 32
	i = fd - b2
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b1
	fe = m.G2
	d4 = base.I64_extend_i32_u(fe+b2) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d4 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = d4 | base.I64_extend_i32_u(i+12)
	ff = m.G1
	Fn217(m, ff+1375, i+16, fc+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	e8 = m.G1
	e9 = m.G0
	b0 = 32
	h = e9 - b0
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a9
	fa = m.G2
	d3 = base.I64_extend_i32_u(fa+b0) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d3 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = d3 | base.I64_extend_i32_u(h+12)
	fb = m.G1
	Fn217(m, fb+1375, h+16, e8+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	e4 = m.G1
	e5 = m.G0
	bZ = 32
	g = e5 - bZ
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a7
	e6 = m.G2
	d2 = base.I64_extend_i32_u(e6+bZ) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = d2 | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = d2 | base.I64_extend_i32_u(g+12)
	e7 = m.G1
	Fn217(m, e7+1375, g+16, e4+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e0 = m.G1
	e1 = m.G0
	bY = 32
	f = e1 - bY
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	e2 = m.G2
	d1 = base.I64_extend_i32_u(e2+bY) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d1 | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d1 | base.I64_extend_i32_u(f+12)
	e3 = m.G1
	Fn217(m, e3+1375, f+16, e0+532820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
E:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aC) <= uint32(cb) {
		goto Z
	}
	bd = az
	be = aj
	bf = 0
aa:
	if uint32(d) <= uint32(b) {
		bk = b
		bl = bd
		bm = be
		bn = bf
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(b) < uint32(bg) {
		goto ab
	}
	bh = b
ac:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = b
	aE = b
	aF = bd
	cg = aC
	aG = be
	aH = bf
ad:
	if bh == ai {
		goto ae
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+ai))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+fH))))
	bi = cg + fI
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ch) <= uint32(bi) {
		goto af
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(fJ+bi<<2)))
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(fK) < uint32(av) {
		aJ = aE
		aK = aF
		aL = aG
		aM = aH
		goto j
	}
	if av == 0 {
		bk = aE
		bl = aF
		bm = aG
		bn = aH
		goto i
	}
	if uint32(cb) < uint32(av) {
		aJ = aE
		aK = aF
		aL = aG
		aM = aH
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bj = int32(uint32(av)>>(uint(fL)%32)) + -2
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ci) <= uint32(bj) {
		goto ag
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cj = fM + bj*12
	fN = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if fN == 0 {
		goto ah
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(fO)))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(ck) <= uint32(aI) {
		goto ai
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(fP+aI<<2)))
	cm = ai + 1
	if uint32(cm) < uint32(cl) {
		goto aj
	}
	cn = 1
	aJ = cm
	aK = aI
	aL = ai - cl + cn
	aM = cn
j:
	cv = ai + 1
	if d != cv {
		ai = cv
		aE = aJ
		aF = aK
		cg = av
		aG = aL
		aH = aM
		goto ad
	}
	bk = aJ
	bl = aK
	bm = aL
	bn = aM
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	goto a
ak:
	gm = m.G1
	gn = m.G0
	cA = 32
	z = gn - cA
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bc
	gp = m.G2
	eg = base.I64_extend_i32_u(gp+cA) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eg | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eg | base.I64_extend_i32_u(z+12)
	gq = m.G1
	Fn217(m, gq+1375, z+16, gm+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cy = 0
	gi = m.G1
	gj = m.G0
	cz = 32
	y = gj - cz
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cy
	gk = m.G2
	ef = base.I64_extend_i32_u(gk+cz) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ef | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ef | base.I64_extend_i32_u(y+12)
	gl = m.G1
	Fn217(m, gl+1375, y+16, gi+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ge = m.G1
	gf = m.G0
	cx = 32
	x = gf - cx
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aD
	gg = m.G2
	ee = base.I64_extend_i32_u(gg+cx) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ee | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ee | base.I64_extend_i32_u(x+12)
	gh = m.G1
	Fn217(m, gh+1375, x+16, ge+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cw = m.G1
	gc = m.G0
	w = gc - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cw + 206488
	gd = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(gd)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = cw + 527376
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn2771(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bc = int32(uint32(aC)>>(uint(fB)%32)) + -2
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cc) <= uint32(bc) {
		goto ak
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cd = fC + bc*12
	fD = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if fD == 0 {
		goto al
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(fE)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(ce) <= uint32(aD) {
		goto am
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(fF+aD<<2)))
	if uint32(b) < uint32(cf) {
		goto an
	}
	bd = aD
	be = b - cf
	bf = 1
	goto aa
ab:
	bh = bg
	goto ac
ai:
	f8 = m.G1
	f9 = m.G0
	cu = 32
	v = f9 - cu
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aI
	ga = m.G2
	ed = base.I64_extend_i32_u(ga+cu) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ed | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ed | base.I64_extend_i32_u(v+12)
	gb = m.G1
	Fn217(m, gb+1375, v+16, f8+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cs = 0
	f4 = m.G1
	f5 = m.G0
	ct = 32
	u = f5 - ct
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cs
	f6 = m.G2
	ec = base.I64_extend_i32_u(f6+ct) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ec | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ec | base.I64_extend_i32_u(u+12)
	f7 = m.G1
	Fn217(m, f7+1375, u+16, f4+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	f0 = m.G1
	f1 = m.G0
	cr = 32
	t = f1 - cr
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	f2 = m.G2
	eb = base.I64_extend_i32_u(f2+cr) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eb | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eb | base.I64_extend_i32_u(t+12)
	f3 = m.G1
	Fn217(m, f3+1375, t+16, f0+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fW = m.G1
	fX = m.G0
	cq = 32
	s = fX - cq
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bh
	fY = m.G2
	ea = base.I64_extend_i32_u(fY+cq) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ea | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ea | base.I64_extend_i32_u(s+12)
	fZ = m.G1
	Fn217(m, fZ+1375, s+16, fW+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fS = m.G1
	fT = m.G0
	cp = 32
	r = fT - cp
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bi
	fU = m.G2
	d9 = base.I64_extend_i32_u(fU+cp) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = d9 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = d9 | base.I64_extend_i32_u(r+12)
	fV = m.G1
	Fn217(m, fV+1375, r+16, fS+532820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	co = m.G1
	fQ = m.G0
	q = fQ - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = co + 206488
	fR = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = co + 527376
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn2771(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2746(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(gs) < uint32(aN) {
		goto ao
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bp = int32(uint32(aN)>>(uint(gt)%32)) + -2
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cD) <= uint32(bp) {
		goto ap
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cE = gu + bp*12
	gv = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if gv == 0 {
		goto aq
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(gw)))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cF) <= uint32(aO) {
		goto ar
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(gx+aO<<2)))
	if uint32(b) < uint32(cG) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b - cG
	goto a
ap:
	hg = m.G1
	hh = m.G0
	c4 = 32
	K = hh - c4
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bp
	hi = m.G2
	eo = base.I64_extend_i32_u(hi+c4) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = eo | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = eo | base.I64_extend_i32_u(K+12)
	hj = m.G1
	Fn217(m, hj+1375, K+16, hg+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	c2 = 0
	hc = m.G1
	hd = m.G0
	c3 = 32
	J = hd - c3
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c2
	he = m.G2
	en = base.I64_extend_i32_u(he+c3) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = en | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = en | base.I64_extend_i32_u(J+12)
	hf = m.G1
	Fn217(m, hf+1375, J+16, hc+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	g8 = m.G1
	g9 = m.G0
	c1 = 32
	I = g9 - c1
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aO
	ha = m.G2
	em = base.I64_extend_i32_u(ha+c1) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = em | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = em | base.I64_extend_i32_u(I+12)
	hb = m.G1
	Fn217(m, hb+1375, I+16, g8+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	c0 = m.G1
	g6 = m.G0
	H = g6 - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c0 + 206488
	g7 = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+28)) = uint16(g7)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = c0 + 527376
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = H + 12
	Fn2771(m, H+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gy = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	cI = cC + (gy+-1)&-8 + 8
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	m.T0[cJ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, cI, bq, aP, b, d)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cK {
	default:
		goto g
	case 1:
		goto y
	case 2:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d) <= uint32(cL) {
		goto k
	}
	A = cL
	cM = aN
at:
	if uint32(aP) <= uint32(A) {
		goto au
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bq+A))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+gz))))
	br = cM + gA
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(cN) <= uint32(br) {
		goto av
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(gB+br<<2)))
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(gC) < uint32(aw) {
		goto l
	}
	if aw == 0 {
		goto aw
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(gD) < uint32(aw) {
		goto ax
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bs = int32(uint32(aw)>>(uint(gE)%32)) + -2
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cO) <= uint32(bs) {
		goto ay
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cP = gF + bs*12
	gG = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if gG == 0 {
		goto az
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(gH)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cQ) <= uint32(aQ) {
		goto aA
	}
	bt = A + 1
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(gI+aQ<<2)))
	if uint32(bt) < uint32(cR) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bt - cR
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	if uint32(bu) < uint32(d) {
		A = bu
		cM = aw
		goto at
	}
	goto k
l:
	bu = A + 1
	goto m
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(A) < uint32(cZ) {
		bu = cZ
		goto m
	}
	goto l
aB:
	cY = m.G1
	g4 = m.G0
	G = g4 - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cY + 206488
	g5 = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+28)) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cY + 527376
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = G + 12
	Fn2771(m, G+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g0 = m.G1
	g1 = m.G0
	cX = 32
	F = g1 - cX
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aQ
	g2 = m.G2
	el = base.I64_extend_i32_u(g2+cX) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = el | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = el | base.I64_extend_i32_u(F+12)
	g3 = m.G1
	Fn217(m, g3+1375, F+16, g0+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cV = 0
	gW = m.G1
	gX = m.G0
	cW = 32
	E = gX - cW
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cV
	gY = m.G2
	ek = base.I64_extend_i32_u(gY+cW) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ek | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ek | base.I64_extend_i32_u(E+12)
	gZ = m.G1
	Fn217(m, gZ+1375, E+16, gW+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	gS = m.G1
	gT = m.G0
	cU = 32
	D = gT - cU
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bs
	gU = m.G2
	ej = base.I64_extend_i32_u(gU+cU) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ej | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ej | base.I64_extend_i32_u(D+12)
	gV = m.G1
	Fn217(m, gV+1375, D+16, gS+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gO = m.G1
	gP = m.G0
	cT = 32
	C = gP - cT
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	gQ = m.G2
	ei = base.I64_extend_i32_u(gQ+cT) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ei | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ei | base.I64_extend_i32_u(C+12)
	gR = m.G1
	Fn217(m, gR+1375, C+16, gO+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	gK = m.G1
	gL = m.G0
	cS = 32
	B = gL - cS
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = br
	gM = m.G2
	eh = base.I64_extend_i32_u(gM+cS) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = eh | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = eh | base.I64_extend_i32_u(B+12)
	gN = m.G1
	Fn217(m, gN+1375, B+16, gK+532820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.T0[cJ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, cI, bq, aP, A, d)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gJ != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aD:
	ds = m.G1
	h8 = m.G0
	V = h8 - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ds + 206488
	h9 = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+28)) = uint16(h9)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = ds + 527376
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = V + 12
	Fn2771(m, V+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	h4 = m.G1
	h5 = m.G0
	dr = 32
	U = h5 - dr
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aT
	h6 = m.G2
	ew = base.I64_extend_i32_u(h6+dr) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = ew | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = ew | base.I64_extend_i32_u(U+12)
	h7 = m.G1
	Fn217(m, h7+1375, U+16, h4+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dp = 0
	h0 = m.G1
	h1 = m.G0
	dq = 32
	T = h1 - dq
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dp
	h2 = m.G2
	ev = base.I64_extend_i32_u(h2+dq) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = ev | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ev | base.I64_extend_i32_u(T+12)
	h3 = m.G1
	Fn217(m, h3+1375, T+16, h0+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	hW = m.G1
	hX = m.G0
	do = 32
	S = hX - do
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bA
	hY = m.G2
	eu = base.I64_extend_i32_u(hY+do) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = eu | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = eu | base.I64_extend_i32_u(S+12)
	hZ = m.G1
	Fn217(m, hZ+1375, S+16, hW+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hS = m.G1
	hT = m.G0
	dn = 32
	R = hT - dn
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bx
	hU = m.G2
	et = base.I64_extend_i32_u(hU+dn) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = et | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = et | base.I64_extend_i32_u(R+12)
	hV = m.G1
	Fn217(m, hV+1375, R+16, hS+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	hO = m.G1
	hP = m.G0
	dm = 32
	Q = hP - dm
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = by
	hQ = m.G2
	es = base.I64_extend_i32_u(hQ+dm) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = es | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = es | base.I64_extend_i32_u(Q+12)
	hR = m.G1
	Fn217(m, hR+1375, Q+16, hO+532820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dl = m.G1
	hM = m.G0
	P = hM - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dl + 206488
	hN = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+28)) = uint16(hN)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = dl + 527376
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = P + 12
	Fn2771(m, P+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	hI = m.G1
	hJ = m.G0
	dk = 32
	O = hJ - dk
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aS
	hK = m.G2
	er = base.I64_extend_i32_u(hK+dk) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = er | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = er | base.I64_extend_i32_u(O+12)
	hL = m.G1
	Fn217(m, hL+1375, O+16, hI+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	di = 0
	hE = m.G1
	hF = m.G0
	dj = 32
	N = hF - dj
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = di
	hG = m.G2
	eq = base.I64_extend_i32_u(hG+dj) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = eq | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = eq | base.I64_extend_i32_u(N+12)
	hH = m.G1
	Fn217(m, hH+1375, N+16, hE+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	hA = m.G1
	hB = m.G0
	dh = 32
	L = hB - dh
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bz
	hC = m.G2
	ep = base.I64_extend_i32_u(hC+dh) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = ep | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = ep | base.I64_extend_i32_u(L+12)
	hD = m.G1
	Fn217(m, hD+1375, L+16, hA+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2746(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aR) <= uint32(c5) {
		goto aN
	}
	if uint32(d) <= uint32(b) {
		goto aO
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(b) < uint32(bw) {
		goto aP
	}
	bx = b
aQ:
	hl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = b
	c6 = aR
aR:
	if bx == ax {
		goto aH
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+ax))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+hm))))
	by = c6 + hn
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c7) <= uint32(by) {
		goto aI
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ho+by<<2)))
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(hp) < uint32(ay) {
		goto aS
	}
	if ay == 0 {
		goto aT
	}
	if uint32(ay) <= uint32(c5) {
		goto aU
	}
aS:
	c8 = ax + 1
	if d != c8 {
		ax = c8
		c6 = ay
		goto aR
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aU:
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bA = int32(uint32(ay)>>(uint(hv)%32)) + -2
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(dd) <= uint32(bA) {
		goto aG
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	de = hw + bA*12
	hx = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if hx == 0 {
		goto aF
	}
	hy = *(*int32)(unsafe.Add(a, uint32(de)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(hy)))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(df) <= uint32(aT) {
		goto aE
	}
	bB = ax + 1
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(hz+aT<<2)))
	if uint32(bB) < uint32(dg) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB - dg
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aN:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bz = int32(uint32(aR)>>(uint(hq)%32)) + -2
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c9) <= uint32(bz) {
		goto aM
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	da = hr + bz*12
	hs = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if hs == 0 {
		goto aL
	}
	ht = *(*int32)(unsafe.Add(a, uint32(da)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ht)))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(db) <= uint32(aS) {
		goto aK
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(hu+aS<<2)))
	if uint32(b) < uint32(dc) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b - dc
	goto a
aP:
	bx = bw
	goto aQ
aV:
	i3 = m.G1
	i4 = m.G0
	d0 = 32
	af = i4 - d0
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bC
	i5 = m.G2
	eE = base.I64_extend_i32_u(i5+d0) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = eE | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = eE | base.I64_extend_i32_u(af+12)
	i6 = m.G1
	Fn217(m, i6+1375, af+16, i3+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dY = 0
	iZ = m.G1
	i0 = m.G0
	dZ = 32
	ae = i0 - dZ
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dY
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dY
	i1 = m.G2
	eD = base.I64_extend_i32_u(i1+dZ) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eD | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eD | base.I64_extend_i32_u(ae+12)
	i2 = m.G1
	Fn217(m, i2+1375, ae+16, iZ+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	iV = m.G1
	iW = m.G0
	dX = 32
	ad = iW - dX
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aU
	iX = m.G2
	eC = base.I64_extend_i32_u(iX+dX) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = eC | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = eC | base.I64_extend_i32_u(ad+12)
	iY = m.G1
	Fn217(m, iY+1375, ad+16, iV+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dW = m.G1
	iT = m.G0
	ac = iT - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dW + 206488
	iU = 1
	*(*uint16)(unsafe.Add(a, uint32(ac)+28)) = uint16(iU)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = dW + 527376
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ac + 12
	Fn2771(m, ac+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bC = int32(uint32(aA)>>(uint(ic)%32)) + -2
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(dt) <= uint32(bC) {
		goto aV
	}
	id = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	du = id + bC*12
	ie = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if ie == 0 {
		goto aW
	}
	ig = *(*int32)(unsafe.Add(a, uint32(du)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ig)))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(dv) <= uint32(aU) {
		goto aX
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(ih+aU<<2)))
	if uint32(b) < uint32(dw) {
		goto aY
	}
	dx = 1
	dy = b - dw
	dz = aU
	goto u
aZ:
	dE = b
	aW = aA
	dF = dx
	dG = dy
	e = ij
	dH = dz
d:
	if uint32(d) <= uint32(e) {
		goto n
	}
	if uint32(aV) <= uint32(e) {
		goto a0
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bD+e))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+il))))
	bE = aW + im
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(dI) <= uint32(bE) {
		goto a1
	}
	in = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(in+bE<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(io) < uint32(ag) {
		goto o
	}
	if ag == 0 {
		goto n
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(ip) < uint32(ag) {
		goto a2
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bF = int32(uint32(ag)>>(uint(iq)%32)) + -2
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(dJ) <= uint32(bF) {
		goto a3
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dK = ir + bF*12
	is = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if is == 0 {
		goto a4
	}
	it = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(it)))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(dL) <= uint32(aX) {
		goto a5
	}
	dM = 1
	aY = e + dM
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(iu+aX<<2)))
	if uint32(dN) <= uint32(aY) {
		dE = aY
		aW = ag
		dF = dM
		dG = aY - dN
		e = aY
		dH = aX
		goto d
	}
	dO = m.G1
	iv = m.G0
	W = iv - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dO + 206488
	iw = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+28)) = uint16(iw)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = dO + 527376
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = W + 12
	Fn2771(m, W+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ik
	i8 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i8
	goto x
w:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	goto aZ
a5:
	iP = m.G1
	iQ = m.G0
	dV = 32
	ab = iQ - dV
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aX
	iR = m.G2
	eB = base.I64_extend_i32_u(iR+dV) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = eB | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = eB | base.I64_extend_i32_u(ab+12)
	iS = m.G1
	Fn217(m, iS+1375, ab+16, iP+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dT = 0
	iL = m.G1
	iM = m.G0
	dU = 32
	aa = iM - dU
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dT
	iN = m.G2
	eA = base.I64_extend_i32_u(iN+dU) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = eA | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = eA | base.I64_extend_i32_u(aa+12)
	iO = m.G1
	Fn217(m, iO+1375, aa+16, iL+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	iH = m.G1
	iI = m.G0
	dS = 32
	Z = iI - dS
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bF
	iJ = m.G2
	ez = base.I64_extend_i32_u(iJ+dS) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = ez | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = ez | base.I64_extend_i32_u(Z+12)
	iK = m.G1
	Fn217(m, iK+1375, Z+16, iH+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aW = ag
	e = e + 1
	goto d
a0:
	iD = m.G1
	iE = m.G0
	dR = 32
	Y = iE - dR
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = e
	iF = m.G2
	ey = base.I64_extend_i32_u(iF+dR) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = ey | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = ey | base.I64_extend_i32_u(Y+12)
	iG = m.G1
	Fn217(m, iG+1375, Y+16, iD+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	iz = m.G1
	iA = m.G0
	dQ = 32
	X = iA - dQ
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bE
	iB = m.G2
	ex = base.I64_extend_i32_u(iB+dQ) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = ex | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = ex | base.I64_extend_i32_u(X+12)
	iC = m.G1
	Fn217(m, iC+1375, X+16, iz+532820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = dF
	goto a
a2:
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.T0[dC].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, ix+dB+8, bD, aV, e, d)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	if iy == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dP) <= uint32(e) {
		goto o
	}
	aW = ag
	e = dP
	goto d
}
func Fn2890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cl, em, en, eo, ep, eq, bg, bh, cm, F, Y, Z, aa, cn, co, cp int64
	var cq, au, cr, cs, ct, cu, cv, cw, cx, er, es, et, eu, ev, ew, cy int64
	var cz, cA, cB, ex, cC, cD, cE, av, cF, cG, cH, cI, cJ, cK, G, H int64
	var cL, ey, bi, cM, cN, cO, bj, bk, cP, bl, cQ, cR, cS, aw, bm, cT int64
	var ab, ax, cU, cV, bn, cW, bo, cX, cY, cZ, ay, bp, c0, bq, az, br int64
	var ac, bs, bt, bu, aA, bv, c1, c2, bw, c3, c4, bx, c5, by, c6, c7 int64
	var ez, eA, eB, eC, I, bz, bA, aB, aC, c8, bB, c9, da, db, ad, dc int64
	var bC, ae, i, n, bD, eD, eE, dd, aD, eF, de, df, aE, eG, bE, eH int64
	var eI, dg int64
	var eJ, b, dh, aF, x, af, eK, eL, aG, eM, bF, q, d, di, t, dj int32
	var aH, y, ag, eN, bG, bH, J, eO, bI, eP, bJ, eQ, bK, eR, bL, eS int32
	var bM, eT, bN, eU, dk, dl, o, p, eV, eW, aI, aJ, aK, f, eX, dm int32
	var eY, z, eZ, e0, e1, e2, e3, e4, e5, A, e6, e7, e8, e9, fa, fb int32
	var fc, dn, bO, do, bP, dp, fd, fe, dq, u, aL, K, L, dr, aM, bQ int32
	var ah, ff, fg, fh, ds, ai, fi, fj, fk, N, bR, aN, fl, fm, g, h int32
	var O, bS, fn, dt, aj, ak, du, dv, fo, bT, dw, bU, bV, bW, aO, fp int32
	var B, bX, dx, fq, dy, bY, fr, fs, ft, fu, fv, fw, bZ, dz, b0, fx int32
	var fy, b1, b2, b3, j, fz, k, e, b4, aP, dA, dB, dC, al, aQ, fA int32
	var dD, dE, v, P, l, fB, fC, aR, fD, c, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, am, dF, aS, dG, dH, dI, an, aT, fM, dJ, dK, aU, b5, dL int32
	var r, s, Q, aV, aW, dM, dN, aX, fN, aY, R, aZ, fO, dO, dP, b6 int32
	var b7, dQ, a0, C, dR, dS, dT, dU, dV, a1, dW, S, b8, b9, fP, dX int32
	var dY, a2, a3, a4, a5, fQ, dZ, D, d0, d1, d2, a6, a7, fR, E, fS int32
	var fT, d3, d4, fU, fV, fW, fX, T, U, a8, ca, fY, cb, cc, a9, d5 int32
	var ba, fZ, d6, V, cd, ao, bb, d7, d8, d9, ce, f0, f1, W, bc, cf int32
	var cg, ch, f2, bd, ap, aq, w, f3, ea, eb, f4, f5, X, ar, f6, ec int32
	var as, f7, ci, ed, ee, f8, cj, f9, ck, ga, ef, eg, be, bf, eh, ei int32
	var gb, gc, ej, gd, ge, at, ek, el float64
	_, _, _, _ = eK, eN, eU, ga
	cl = 0
	eJ = m.G0
	b = eJ - 128
	m.G0 = b
	dh = l4 & 255
	if dh == 45 {
		goto T
	}
	if dh != 78 {
		bF = l4
		q = 1
		d = l3
		goto x
	}
	if l5 != 0 {
		goto U
	}
	eh = l3
	ei = 11
	dg = cl
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eh
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
c:
	m.G0 = b + 128
	return
m:
	if uint32(x) < uint32(l2) {
		goto W
	}
	cj = x
X:
	if uint32(x) < uint32(l2) {
		goto Y
	}
	be = cj
	bf = 6
n:
	eh = be
	ei = bf
	dg = base.I64_extend_i32_u(aF)
	goto V
x:
	di = bF & 255
	if di == 48 {
		goto Z
	}
	if di == 73 {
		goto aa
	}
	if uint32((bF+-49)&255) < 9 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 60129542141
	goto c
T:
	aG = l3 + 1
	if uint32(aG) < uint32(l2) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = 30064771069
	goto c
U:
	aF = l3 + 3
	x = l3 + 1
	af = l3 + 2
	eK = base.B2i32(uint32(l2) <= uint32(af))
	if uint32(l2) <= uint32(af) {
		goto m
	}
	if uint32(aF) < uint32(x) {
		goto m
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	if eL != 20065 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9221120237041090560
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto c
ac:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aG))))
	bF = eM
	q = 0
	d = aG
	goto x
ad:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f8
	eH = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
b:
	if uint32(l2) < uint32(l3) {
		goto ae
	}
	j = l1 + l3
	if l2 == l3 {
		k = 0
		goto z
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch fz + -43 {
	case 0:
		goto d
	default:
		k = 0
	case 2:
		goto af
	}
z:
	e = l2 - l3
	if uint32(e) <= uint32(k) {
		goto d
	}
	b4 = e - k
	if uint32(b4) < 8 {
		al = k
		aw = 0
		goto A
	}
	aP = k
	dA = b4
	bk = 0
ag:
	cP = *(*int64)(unsafe.Add(a, uint32(j+aP)))
	bl = cP + -3472328296227680304
	if (cP+5063812098665367110|bl)&-9187201950435737472 != 0 {
		al = aP
		aw = bk
		goto A
	}
	cQ = bl*10 + int64(uint64(bl)>>8)
	cR = 1095216660735
	cS = int64(uint64(int64(uint64(cQ)>>16)&cR*42949672960001+cQ&cR*4294967296000100)>>32) + bk*100000000
	dB = aP + 8
	dC = dA + -8
	if 7 < uint32(dC) {
		aP = dB
		dA = dC
		bk = cS
		goto ag
	}
	al = dB
	aw = cS
A:
	if uint32(e) <= uint32(al) {
		v = al
		ab = aw
		goto B
	}
	aQ = al
	bm = aw
ah:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(j+aQ))))
	dD = fA + -48
	if 9 < uint32(dD&255) {
		v = aQ
		ab = bm
		goto B
	}
	cT = bm*10 + base.I64_extend_i32_u(dD)&255
	dE = aQ + 1
	if uint32(dE) < uint32(e) {
		aQ = dE
		bm = cT
		goto ah
	}
	v = e
	ab = cT
B:
	if v == k {
		goto d
	}
	P = j + k
	l = v - k
	if uint32(l) <= 1 {
		goto C
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if fB != 48 {
		goto C
	}
d:
	a7 = b + 24
	fR = m.G0
	E = fR - 32
	m.G0 = E
	if uint32(l2) <= uint32(l3) {
		goto ai
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	Fn2898(m, E+12, l1, l2, l3, fS, l5)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if fT != -1 {
		goto aj
	}
	d3 = m.G1
	Fn217(m, d3+202650, 207, d3+523908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if 4294967279 < uint32(d) {
		goto D
	}
	aK = d + 16
	if uint32(l2) < uint32(aK) {
		goto D
	}
	f = l1 + d
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 246 <= uint32((eX+-58)&255) {
		goto ak
	}
	g = 0
	h = 1
a:
	ev = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(f)))
	O = g + d
	if uint32(l2) <= uint32(O) {
		goto al
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	if bS == 46 {
		goto b
	}
	if bS == 69 {
		goto b
	}
	if bS == 101 {
		goto b
	}
al:
	cy = ew & 1085102592571150095
	if h == 0 {
		goto am
	}
	cz = cy << (uint(base.I64_extend_i32_u(g*56)) % 64) * 2561
	cA = 1095216660735
	cB = int64(uint64(int64(uint64(cz)>>8)&cA*4294967296000100+int64(uint64(cz)>>24)&cA*42949672960001) >> 32)
	if q == 0 {
		ak = O
		H = cB
		goto j
	}
	aj = O
	G = cB
o:
	if G < 0 {
		du = aj
		cL = G
		goto E
	}
	b1 = l3
	b2 = -1
	b3 = aj
	bj = G
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b2
	goto c
Z:
	aI = d + 1
	if uint32(l2) <= uint32(aI) {
		goto y
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aI))))
	if uint32((aJ+-48)&255) < 10 {
		goto an
	}
	if aJ == 46 {
		goto b
	}
	if aJ == 69 {
		goto b
	}
	if aJ != 101 {
		goto y
	}
	goto b
aa:
	t = b + 24
	if l5 != 0 {
		goto ao
	}
	if q != 0 {
		goto ap
	}
	dj = 13
aq:
	o = d
	p = dj
e:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
ar:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eV != 0 {
		goto ad
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eW
	gb = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto c
ao:
	aH = d + 8
	y = d + 1
	ag = d + 7
	eN = base.B2i32(uint32(l2) <= uint32(ag))
	if uint32(l2) <= uint32(ag) {
		goto p
	}
	if uint32(aH) < uint32(y) {
		goto p
	}
	bG = l1 + y
	em = int64(*(*uint32)(unsafe.Add(a, uint32(bG))))
	en = int64(*(*uint8)(unsafe.Add(a, uint32(bG+6))))
	eo = int64(*(*uint16)(unsafe.Add(a, uint32(bG+4))))
	if em|(en<<48|eo<<32) != 34186468354778734 {
		goto p
	}
	if q != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -4503599627370496
at:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto ar
ap:
	dj = 11
	goto aq
p:
	if uint32(y) < uint32(l2) {
		goto au
	}
	bH = y
av:
	if uint32(l2) <= uint32(y) {
		goto f
	}
	J = 10
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if eO == 110 {
		goto aw
	}
	o = y
	p = J
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 9218868437227405312
	goto at
au:
	bH = l2
	goto av
f:
	o = bH
	p = 6
	goto e
aw:
	bI = d + 2
	if uint32(l2) <= uint32(bI) {
		goto f
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bI))))
	if eP != 102 {
		o = bI
		p = J
		goto e
	}
	bJ = d + 3
	if uint32(l2) <= uint32(bJ) {
		goto f
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bJ))))
	if eQ != 105 {
		o = bJ
		p = J
		goto e
	}
	bK = d + 4
	if uint32(l2) <= uint32(bK) {
		goto f
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bK))))
	if eR != 110 {
		o = bK
		p = J
		goto e
	}
	bL = d + 5
	if uint32(l2) <= uint32(bL) {
		goto f
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bL))))
	if eS != 105 {
		o = bL
		p = J
		goto e
	}
	bM = d + 6
	if uint32(l2) <= uint32(bM) {
		goto f
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bM))))
	if eT != 116 {
		o = bM
		p = J
		goto e
	}
	if uint32(l2) <= uint32(ag) {
		o = bH
		p = 6
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	eU = base.B2i32(bN == 121)
	if bN == 121 {
		goto ax
	}
	dk = 10
ay:
	if bN == 121 {
		goto az
	}
	dl = ag
aA:
	o = dl
	p = dk
	goto e
ax:
	dk = 6
	goto ay
az:
	dl = aH
	goto aA
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = 60129542141
	goto c
E:
	dv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fo
	ey = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ey
	bT = 0
	dw = 4
	bU = bT
	bV = bT
	bW = bT
	bi = cL
aB:
	if bV != bW {
		bZ = dw
		dz = bW
		goto G
	}
	aO = b + 72
	fp = m.G0
	B = fp - 16
	m.G0 = B
	bX = 4
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	fq = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dy = dx << 1
	if uint32(bX) < uint32(dy) {
		goto aC
	}
	bY = bX
aD:
	Fn2992(m, B+bX, dx, fq, bY)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fr != 1 {
		goto aE
	}
	fs = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, fs, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 9223372036854775808 < uint64(H) {
		du = ak
		cL = H
		goto E
	}
	b1 = l3
	b2 = -1
	b3 = ak
	bj = 0 - H
	goto F
H:
	dr = d + 4300
	if uint32(dr) < uint32(d) {
		goto aF
	}
	aM = dr
aG:
	if uint32(aM) <= uint32(L) {
		ai = L
		goto I
	}
	if uint32(l2) < uint32(L) {
		goto aH
	}
	bQ = l2
aI:
	ah = L
aJ:
	if bQ != ah {
		goto aK
	}
	aN = bQ
J:
	Fn2892(m, b+48, l1, l2, d, aN, q, 0, cx)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if fl == 0 {
		goto aL
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fm
	er = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto c
h:
	cn = 1085102592571150095
	co = 2561
	cp = eq & cn * co
	cq = 8
	au = 1095216660735
	cr = 4294967296000100
	cs = 24
	ct = 42949672960001
	cu = 32
	cv = ep & cn * co
	cw = aa*(int64(uint64(int64(uint64(cp)>>(uint(cq)%64))&au*cr+int64(uint64(cp)>>(uint(cs)%64))&au*ct)>>(uint(cu)%64))*100000000+int64(uint64(int64(uint64(cv)>>(uint(cq)%64))&au*cr+int64(uint64(cv)>>(uint(cs)%64))&au*ct)>>(uint(cu)%64))) + Z
	if q == 0 {
		ak = K
		H = cw
		goto j
	}
	aj = K
	G = cw
	goto o
k:
	if uint32(l2) <= uint32(u) {
		K = u
		Z = F
		aa = Y
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if uint32((aL+-48)&255) < 10 {
		L = u
		cx = F
		goto H
	}
	if aL == 46 {
		goto b
	}
	if aL == 69 {
		goto b
	}
	if aL == 101 {
		goto b
	}
	K = u
	Z = F
	aa = Y
	goto h
aM:
	u = d + 19
	F = bh*10 + base.I64_extend_i32_u(dp)&15
	Y = 1000
	goto k
D:
	Fn2891(m, b+24, l1, l2, d)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch fd {
	default:
	case 1:
		goto b
	case 2:
		goto aN
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if q != 0 {
		aj = dq
		G = cm
		goto o
	}
	ak = dq
	H = cm
	goto j
ak:
	dm = 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((eY+-58)&255) < 246 {
		g = dm
		h = dm
		goto a
	}
	z = 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if !(246 <= uint32((eZ+-58)&255)) {
		g = 2
		h = z
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if !(246 <= uint32((e0+-58)&255)) {
		g = 3
		h = z
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if !(246 <= uint32((e1+-58)&255)) {
		g = 4
		h = z
		goto a
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if !(246 <= uint32((e2+-58)&255)) {
		g = 5
		h = z
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if !(246 <= uint32((e3+-58)&255)) {
		g = 6
		h = z
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if !(246 <= uint32((e4+-58)&255)) {
		g = 7
		h = z
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if !(246 <= uint32((e5+-58)&255)) {
		g = 8
		h = z
		goto a
	}
	A = 0
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if !(246 <= uint32((e6+-58)&255)) {
		g = 9
		h = A
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if !(246 <= uint32((e7+-58)&255)) {
		g = 10
		h = A
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if !(246 <= uint32((e8+-58)&255)) {
		g = 11
		h = A
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if !(246 <= uint32((e9+-58)&255)) {
		g = 12
		h = A
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if !(246 <= uint32((fa+-58)&255)) {
		g = 13
		h = A
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if !(246 <= uint32((fb+-58)&255)) {
		g = 14
		h = A
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if !(246 <= uint32((fc+-58)&255)) {
		g = 15
		h = A
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(f)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(f)))
	if !(uint32(aK) < uint32(l2)) {
		K = l2
		Z = 0
		aa = 1
		goto h
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aK))))
	if !(uint32((dn+-48)&255) <= 9) {
		u = aK
		F = 0
		Y = 1
		goto k
	}
	bg = base.I64_extend_i32_u(dn) & 15
	bO = d + 17
	if !(uint32(bO) < uint32(l2)) {
		K = l2
		Z = bg
		aa = 10
		goto h
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bO))))
	if !(uint32((do+-48)&255) <= 9) {
		u = bO
		F = bg
		Y = 10
		goto k
	}
	bh = bg*10 + base.I64_extend_i32_u(do)&15
	bP = d + 18
	if !(uint32(bP) < uint32(l2)) {
		K = l2
		Z = bh
		aa = 100
		goto h
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bP))))
	if uint32((dp+-48)&255) <= 9 {
		goto aM
	}
	u = bP
	F = bh
	Y = 100
	goto k
aN:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = fe
	cx = cl
	goto H
aL:
	et = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN
	goto c
aO:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509437
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4301
	goto c
q:
	if uint32(l2) <= uint32(N) {
		aN = N
		goto J
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	if bR == 46 {
		goto b
	}
	if bR == 69 {
		goto b
	}
	if bR == 101 {
		goto b
	}
	aN = N
	goto J
I:
	if uint32(l2) <= uint32(ai) {
		N = ai
		goto q
	}
	fi = m.G1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fi+201186+fj))))
	if fk != 0 {
		goto aO
	}
	N = ai
	goto q
aF:
	aM = -1
	goto aG
aH:
	bQ = L
	goto aI
aP:
	ai = aM
	goto I
aK:
	ff = m.G1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ah))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ff+201186+fg))))
	if fh != 1 {
		N = ah
		goto q
	}
	ds = ah + 1
	if uint32(ds) < uint32(aM) {
		ah = ds
		goto aJ
	}
	goto aP
am:
	fn = m.G1
	dt = g << 3
	ex = *(*int64)(unsafe.Add(a, uint32(fn+202936+dt+-64)))
	cC = 2561
	cD = cy * cC
	cE = 8
	av = 1095216660735
	cF = 4294967296000100
	cG = 24
	cH = 42949672960001
	cI = 32
	cJ = ev & 1085102592571150095 << (uint(base.I64_extend_i32_u(128-dt)) % 64) * cC
	cK = ex*int64(uint64(int64(uint64(cD)>>(uint(cE)%64))&av*cF+int64(uint64(cD)>>(uint(cG)%64))&av*cH)>>(uint(cI)%64)) + int64(uint64(int64(uint64(cJ)>>(uint(cE)%64))&av*cF+int64(uint64(cJ)>>(uint(cG)%64))&av*cH)>>(uint(cI)%64))
	if q == 0 {
		ak = O
		H = cK
		goto j
	}
	aj = O
	G = cK
	goto o
aQ:
	cN = base.I64_extend_i32_u(b0)
	if q != 0 {
		goto aR
	}
	cO = cN
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b1 = fx
	b2 = fy
	b3 = du
	bj = cO
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(bZ+bU))) = base.I32_wrap_i64(bi)
	b0 = bV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	cM = int64(uint64(bi) >> 32)
	if cM != 0 {
		dw = bZ
		bU = bU + 4
		bV = b0
		bW = dz
		bi = cM
		goto aB
	}
	goto aQ
aT:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bZ = fv
	dz = fw
	goto G
aC:
	bY = dy
	goto aD
aE:
	fu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bY
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = fu
	m.G0 = B + 16
	goto aT
aR:
	cO = cN | 8589934592
	goto aS
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ee
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ed
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = el
	ee = -2
	goto K
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+121)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	if i <= -23 {
		X = w
		goto g
	}
	if 37 < i {
		X = w
		goto g
	}
	if 9007199254740992 < uint64(n) {
		X = w
		goto g
	}
	if w != 0 {
		X = w
		goto g
	}
	if i < 23 {
		goto aU
	}
	bD = 0
	f3 = m.G1
	eD = *(*int64)(unsafe.Add(a, uint32(f3+463240+base.I32_wrap_i64(i)<<3+-176)))
	m.Env.X__multi3(m, b, n, bD, eD, bD)
	a = m.M
	ea = 0
	eE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if eE != bD {
		X = ea
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)))
	if 9007199254740992 < uint64(dd) {
		X = ea
		goto g
	}
	at = base.F64_mul(base.F64_convert_i64_u(dd), float64(1e+22))
s:
	if k != 0 {
		goto aV
	}
	ek = at
aW:
	ed = b7 + l3
	el = ek
	goto L
i:
	if uint32(l) <= uint32(T) {
		a9 = U
		aB = I
		goto M
	}
	a8 = T
	ca = U
	bz = I
aX:
	if ca != 0 {
		goto aY
	}
	ap = a8
	aq = l
	ae = bz
l:
	w = 1
	i = base.I64_extend_i32_u(aq) - base.I64_extend_i32_u(ap) + bv
	n = ae
	goto r
C:
	if uint32(e) <= uint32(v) {
		goto N
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(j+v))))
	if fL != 46 {
		goto N
	}
	am = v + 1
	dF = e - am
	if 8 <= uint32(dF) {
		goto aZ
	}
	an = am
	ay = ab
O:
	if uint32(e) <= uint32(an) {
		aU = an
		bq = ay
		goto P
	}
	aT = an
	bp = ay
a0:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(j+aT))))
	dJ = fM + -48
	if 9 < uint32(dJ&255) {
		aU = aT
		bq = bp
		goto P
	}
	c0 = bp*10 + base.I64_extend_i32_u(dJ)&255
	dK = aT + 1
	if uint32(dK) < uint32(e) {
		aT = dK
		bp = c0
		goto a0
	}
	aU = e
	bq = c0
P:
	b5 = aU - am
	if b5 == 0 {
		goto d
	}
	r = aU
	az = 0 - base.I64_extend_i32_u(b5)
	br = bq
	s = b5
	Q = j + am
a1:
	aV = s + l
	if uint32(e) <= uint32(r) {
		goto a2
	}
	if r == 0 {
		goto d
	}
	if aV == 0 {
		goto d
	}
	aW = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(j+r))))
	if uint32((dM+-65)&255) < 26 {
		goto a3
	}
	dN = aW
a4:
	if (dN|dM)&255 == 101 {
		goto a5
	}
	b7 = r
	aA = az
	bv = 0
Q:
	dQ = 0
	if uint32(aV) < 20 {
		w = dQ
		i = aA
		n = br
		goto r
	}
	a0 = aV + -19
	C = k
a6:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
	if dR != 48 {
		goto a7
	}
	dS = C + 1
	if uint32(dS) < uint32(e) {
		C = dS
		goto a6
	}
	dT = a0 - b4
	if uint32(a0) < uint32(dT) {
		goto a8
	}
	dU = dT
a9:
	a2 = e
	a3 = e
	a4 = dU
t:
	if uint32(a4) <= uint32(a3-a2) {
		w = dQ
		i = aA
		n = br
		goto r
	}
	a5 = 0
ba:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(P+a5))))
	if fQ != 48 {
		D = a5
		goto bb
	}
	dZ = a5 + 1
	if l != dZ {
		a5 = dZ
		goto ba
	}
	D = l
bb:
	d0 = 19
	if uint32(l-D) <= 7 {
		T = D
		U = d0
		I = 0
		goto i
	}
	c1 = 0
	c2 = *(*int64)(unsafe.Add(a, uint32(P+D)))
	bw = c2 + -3472328296227680304
	if (c2+5063812098665367110|bw)&-9187201950435737472 != c1 {
		T = D
		U = d0
		I = c1
		goto i
	}
	c3 = bw*10 + int64(uint64(bw)>>8)
	c4 = 1095216660735
	bx = int64(uint64(int64(uint64(c3)>>16)&c4*42949672960001+c3&c4*4294967296000100) >> 32)
	d1 = 11
	d2 = 8
	a6 = D + d2
	if uint32(d2) <= uint32(l-a6) {
		goto bc
	}
	T = a6
	U = d1
	I = bx
	goto i
ae:
	fC = m.G1
	aR = fC + 523956
	fD = m.G0
	c = fD - 32
	m.G0 = c
	if uint32(l2) < uint32(l3) {
		goto bd
	}
	if uint32(l2) < uint32(l2) {
		goto be
	}
	fE = m.G2
	ax = base.I64_extend_i32_u(fE+32) << 32
	if uint32(l3) <= uint32(l2) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ax | base.I64_extend_i32_u(c+8)
	fF = m.G1
	Fn217(m, fF+1206, c+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	k = 1
	goto z
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ax | base.I64_extend_i32_u(c+8)
	fK = m.G1
	Fn217(m, fK+1881, c+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	fI = m.G2
	cV = base.I64_extend_i32_u(fI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cV | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cV | base.I64_extend_i32_u(c+8)
	fJ = m.G1
	Fn217(m, fJ+1881, c+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	fG = m.G2
	cU = base.I64_extend_i32_u(fG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cU | base.I64_extend_i32_u(c+8)
	fH = m.G1
	Fn217(m, fH+1824, c+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dL = 0
	r = v
	az = 0
	br = ab
	s = dL
	Q = dL
	goto a1
aZ:
	aS = am
	bn = ab
	dG = dF
bg:
	cW = *(*int64)(unsafe.Add(a, uint32(j+aS)))
	bo = cW + -3472328296227680304
	if (cW+5063812098665367110|bo)&-9187201950435737472 != 0 {
		an = aS
		ay = bn
		goto O
	}
	cX = bo*10 + int64(uint64(bo)>>8)
	cY = 1095216660735
	cZ = int64(uint64(int64(uint64(cX)>>16)&cY*42949672960001+cX&cY*4294967296000100)>>32) + bn*100000000
	dH = aS + 8
	dI = dG + -8
	if 7 < uint32(dI) {
		aS = dH
		bn = cZ
		dG = dI
		goto bg
	}
	an = dH
	ay = cZ
	goto O
a5:
	aX = r + 1
	if uint32(e) <= uint32(aX) {
		aY = aW
		R = aX
		goto u
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(j+aX))))
	switch fN + -43 {
	case 0:
		goto bh
	default:
		aY = aW
		R = aX
	case 2:
		goto bi
	}
u:
	if uint32(e) <= uint32(R) {
		goto d
	}
	aZ = R
	ac = 0
bj:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(j+aZ))))
	dO = fO + -48
	if 9 < uint32(dO&255) {
		b6 = aZ
		bt = ac
		goto bk
	}
	if ac < 268435456 {
		goto bl
	}
	bs = ac
bm:
	dP = aZ + 1
	if uint32(dP) < uint32(e) {
		aZ = dP
		ac = bs
		goto bj
	}
	b6 = e
	bt = bs
bk:
	if b6 == R {
		goto d
	}
	if aY != 0 {
		goto bn
	}
	bu = bt
bo:
	b7 = b6
	aA = bu + az
	bv = bu
	goto Q
a2:
	if aV == 0 {
		goto d
	}
	b7 = r
	aA = az
	bv = 0
	goto Q
a3:
	dN = 32
	goto a4
bh:
	aY = aW
	R = r + 2
	goto u
bi:
	aY = 1
	R = r + 2
	goto u
bl:
	bs = ac*10 + base.I64_extend_i32_u(dO)&255
	goto bm
bn:
	bu = 0 - bt
	goto bo
a7:
	dV = a0 + (k - C)
	if uint32(a0) < uint32(dV) {
		goto bp
	}
	a1 = dV
bq:
	dW = base.B2i32(uint32(C) < uint32(e)) & base.B2i32(dR == 46)
	S = C + dW
	if uint32(S) < uint32(e) {
		goto br
	}
	a2 = S
	a3 = S
	a4 = a1
	goto t
a8:
	dU = 0
	goto a9
bp:
	a1 = 0
	goto bq
br:
	b8 = j + dW + C
	b9 = S
bs:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fP == 48 {
		goto bt
	}
	a2 = S
	a3 = b9
	a4 = a1
	goto t
bu:
	a2 = S
	a3 = e
	a4 = a1
	goto t
bt:
	dX = 1
	dY = b9 + dX
	if uint32(dY) < uint32(e) {
		b8 = b8 + dX
		b9 = dY
		goto bs
	}
	goto bu
bc:
	c5 = *(*int64)(unsafe.Add(a, uint32(P+a6)))
	by = c5 + -3472328296227680304
	if (c5+5063812098665367110|by)&-9187201950435737472 != 0 {
		T = a6
		U = d1
		I = bx
		goto i
	}
	c6 = by*10 + int64(uint64(by)>>8)
	c7 = 1095216660735
	T = D + 16
	U = 3
	I = int64(uint64(int64(uint64(c6)>>16)&c7*42949672960001+c6&c7*4294967296000100)>>32) + bx*100000000
	goto i
bv:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fV != 0 {
		goto bw
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gc = *(*float64)(unsafe.Add(a, uint32(b)+32))
	ed = fW
	el = gc
	goto L
aj:
	fU = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = fU
	ez = *(*int64)(unsafe.Add(a, uint32(E)+20))
	*(*int64)(unsafe.Add(a, uint32(a7)+12)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(E)+12))
	*(*int64)(unsafe.Add(a, uint32(a7)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(a7))) = 1
	m.G0 = E + 32
	goto bv
ai:
	d4 = m.G1
	Fn191(m, d4+202615, 35, d4+523892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fX
	eB = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eC
	ee = -3
	goto K
M:
	if Q == 0 {
		goto bx
	}
	d5 = 0
	if aB != 0 {
		V = d5
		goto v
	}
	if s == 0 {
		V = d5
		goto v
	}
	ba = 0
by:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ba))))
	if fZ != 48 {
		V = ba
		goto v
	}
	d6 = ba + 1
	if s != d6 {
		ba = d6
		goto by
	}
	V = s
v:
	if uint32(a9) < 9 {
		W = V
		bc = a9
		ad = aB
		goto w
	}
	cd = s - V
	ao = V
	bb = a9
	aC = aB
bz:
	if uint32(cd) < 8 {
		W = ao
		bc = bb
		ad = aC
		goto w
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(Q+ao)))
	bB = c8 + -3472328296227680304
	if (c8+5063812098665367110|bB)&-9187201950435737472 != 0 {
		W = ao
		bc = bb
		ad = aC
		goto w
	}
	c9 = bB*10 + int64(uint64(bB)>>8)
	da = 1095216660735
	db = int64(uint64(int64(uint64(c9)>>16)&da*42949672960001+c9&da*4294967296000100)>>32) + aC*100000000
	d7 = -8
	d8 = 8
	d9 = ao + d8
	ce = bb + d7
	if uint32(d8) < uint32(ce) {
		cd = cd + d7
		ao = d9
		bb = ce
		aC = db
		goto bz
	}
	W = d9
	bc = ce
	ad = db
w:
	cf = 0
	if uint32(s) <= uint32(W) {
		ap = W
		aq = cf
		ae = ad
		goto l
	}
	cg = bc + -1
	ch = W
	dc = ad
bA:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ch))))
	bC = dc*10 + base.I64_extend_i32_u(f2+-48)&255
	bd = ch + 1
	if uint32(s) <= uint32(bd) {
		ap = bd
		aq = cf
		ae = bC
		goto l
	}
	if cg != 0 {
		cg = cg + -1
		ch = bd
		dc = bC
		goto bA
	}
	ap = bd
	aq = cf
	ae = bC
	goto l
bB:
	if cb == 0 {
		ap = cc
		aq = l
		ae = bA
		goto l
	}
	a9 = cb
	aB = bA
	goto M
aY:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(P+a8))))
	bA = bz*10 + base.I64_extend_i32_u(fY+-48)&255
	cb = ca + -1
	cc = a8 + 1
	if uint32(cc) < uint32(l) {
		a8 = cc
		ca = cb
		bz = bA
		goto aX
	}
	goto bB
bx:
	f0 = m.G1
	f1 = m.G1
	Fn296(m, f1+76155, 43, f0+594860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2884(m, b+72, i, n)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		as = ar
		aE = aD
		goto R
	}
	if ar < 0 {
		as = ar
		aE = aD
		goto R
	}
	Fn2884(m, b+24, i, n+1)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ar != f6 {
		goto bC
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if aD == eF {
		ci = ar
		bE = aD
		goto S
	}
bC:
	de = base.I64_clz(n)
	Fn2894(m, b+24, i, n<<(uint(de)%64))
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ec = base.I32_wrap_i64(int64(uint64(df)>>63)) ^ 1
	as = base.I32_wrap_i64(i)*217706>>16 - (ec + base.I32_wrap_i64(de)) + -31692
	aE = df << (uint(base.I64_extend_i32_u(ec)) % 64)
R:
	if -1 < as {
		ci = as
		bE = aE
		goto S
	}
	Fn2885(m, b+24, b+88, aE, as+32768)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ci = f7
	bE = eG
S:
	at = base.F64_reinterpret_i64(base.I64_extend_i32_u(ci)<<52 | bE)
	goto s
aU:
	eb = base.I32_wrap_i64(i)
	ej = base.F64_convert_i64_u(n)
	if !(i < 0) {
		f4 = m.G1
		gd = *(*float64)(unsafe.Add(a, uint32(f4+473928+eb<<3)))
		at = base.F64_mul(gd, ej)
		goto s
	}
	f5 = m.G1
	ge = *(*float64)(unsafe.Add(a, uint32(f5+473928-eb<<3)))
	at = base.F64_div(ej, ge)
	goto s
aV:
	ek = base.F64_neg(at)
	goto aW
W:
	cj = l2
	goto X
Y:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if f9 != 97 {
		be = x
		bf = 10
		goto n
	}
	if uint32(l2) <= uint32(af) {
		be = cj
		bf = 6
		goto n
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1+af))))
	ga = base.B2i32(ck == 78)
	if ck == 78 {
		goto bD
	}
	ef = 10
bE:
	if ck == 78 {
		goto bF
	}
	eg = af
bG:
	be = eg
	bf = ef
	goto n
bD:
	ef = 6
	goto bE
bF:
	eg = aF
	goto bG
}
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b7, b, b8, aA, b9, ca, cb, aB, cc, aC, N, f, i, A, aD int32
	var cd, ce, cf, cg, ch, ci, aE, S, cj, ck, aF, cl, j, cm, cn, co int32
	var T, U, V, aG, aH, cp, cq, cr, cs, W, aI, X, aJ, aK, aL, aM int32
	var aN, aO, Y, B, ct, H, cu, I, aP, J, cv, aQ, cw, Z, aR, cx int32
	var aS, aT, cy, k, cz, cA, cB, cC, cD, cE, aU, cF, cG, cH, cI, cJ int32
	var cK, aV, cL, aW, E, e, g, l, aX, cM, cN, aa, aY, ab, ac, ad int32
	var ae, O, aZ, a0, a1, af, C, cO, P, cP, ag, a2, D, cQ, a3, cR int32
	var a4, a5, cS, K, a6, cT, n, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, a7, c4, c5, c6, c7, c8, ah, ai, aj, a8, a9, c9, ba, da, db int32
	var dc, bb, dd, de, df, dg, dh, di, dj, dk, Q, ak, al, dl, h, bc int32
	var bd, be, dm, bf, dn, do, bg, dp, F, dq, bh, dr, bi, ds, dt, du int32
	var dv, bj, bk, bl, dw, o, dx, bm, bn, dy, p, dz, dA, dB, bo, dC int32
	var dD, bp, bq, br, dE, q, dF, bs, bt, dG, r, dH, dI, dJ, bu, bv int32
	var bw, dK, s, dL, bx, by, dM, dN, dO, dP, am, bz, dQ, t, dR, bA int32
	var bB, bC, dS, u, dT, an, bD, dU, v, dV, bE, bF, bG, dW, w, dX int32
	var dY, dZ, bH, ao, d0, d1, d2, d3, ap, d4, aq, d5, R, bI, d6, d7 int32
	var bJ, d8, G, d9, bK, ea, eb, ec, bL, ed, ee, ef, bM, eg, x, eh int32
	var bN, bO, bP, ei, y, ej, ar, as, bQ, at, bR, bS, L, ek, au, av int32
	var aw, bT, bU, z, c, d int32
	var el, em, en, bV, eo, ep, bW, bX, eq, er, es, ax, ay, et, bY, bZ int64
	var eu, ev, b0, b1, b2, b3, b4, ew, ex, b5, b6 int64
	az = 0
	b7 = m.G0
	b = b7 - 224
	m.G0 = b
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b8 != 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+324))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	if uint32(ca<<1) < uint32(l5) {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	cc = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = cb + (cc+-1)&-8 + 8
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.T0[aD].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aC, N, f, i, A)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cd == 1 {
		goto s
	}
	ar = az
	as = az
g:
	bQ = l1
	at = 0
	bR = ar
	bS = as
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	L = at
e:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ek == 0 {
		z = L
		goto b
	}
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = av << (uint(au) % 32)
	bT = aw | au
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if uint32(l5) <= uint32(aw) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aw<<2))) = base.I32_wrap_i64(b6) + 1
u:
	if uint32(l5) <= uint32(bT) {
		c = au
		d = av
		goto a
	}
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(l4+bT<<2))) = base.I32_wrap_i64(int64(uint64(b6)>>32)) + bU
	c = bU
	d = av
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	m.G0 = b + 224
	return
b:
	c = 0
	d = z
	goto a
v:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if dY == 1 {
		goto w
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ew^2|ex == 0 {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if dZ == 2 {
		goto y
	}
	Fn3332(m, b+168, l1, l2+216, l3)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bH != 2 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 2 <= uint32(d0) {
		goto A
	}
	m.Env.Free(m, ao)
	a = m.M
	Fn3340(m, b+64, l1, l2, l3, l4, l5)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = d2
	d = d1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	bE = m.G2
	bF = 32
	b4 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(bE+bF)<<(uint(b4)%64) | base.I64_extend_i32_u(b+196)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(bE+358)<<(uint(b4)%64) | base.I64_extend_i32_u(b+208)
	bG = m.G1
	dW = m.G0
	w = dW - bF
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bG + 1606
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(dX)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = bG + 526604
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn2771(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	an = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	if uint32(f) < uint32(an) {
		goto c
	}
	if uint32(an+1) < uint32(i) {
		goto c
	}
	bD = m.G1
	dU = m.G0
	v = dU - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bD + 208085
	dV = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = bD + 531032
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn2771(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3334(m, b+92, l1, l2, l3)
	a = m.M
	L = l3
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	bA = m.G2
	bB = 32
	b3 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(bA+bB)<<(uint(b3)%64) | base.I64_extend_i32_u(b+92)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(bA+358)<<(uint(b3)%64) | base.I64_extend_i32_u(b+208)
	bC = m.G1
	dS = m.G0
	u = dS - bB
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bC + 1606
	dT = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(dT)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bC + 526604
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn2771(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	am = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	if uint32(e) < uint32(am) {
		goto d
	}
	if uint32(am+1) < uint32(g) {
		goto d
	}
	bz = m.G1
	dQ = m.G0
	t = dQ - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bz + 208085
	dR = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bz + 531032
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn2771(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3340(m, b+40, l1, l2, l3, l4, l5)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = dP
	d = dO
	goto a
D:
	dM = m.G1
	dN = m.G1
	Fn296(m, dN+76155, 43, dM+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	by = m.G1
	Fn217(m, by+211140, 81, by+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bx = m.G1
	Fn217(m, bx+211140, 81, bx+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	bu = m.G2
	bv = 32
	b2 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(bu+bv)<<(uint(b2)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(bu+358)<<(uint(b2)%64) | base.I64_extend_i32_u(b+136)
	bw = m.G1
	dK = m.G0
	s = dK - bv
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bw + 1606
	dL = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bw + 526604
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn2771(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dI = m.G1
	dJ = m.G1
	Fn296(m, dJ+76155, 43, dI+531000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bt = m.G1
	dG = m.G0
	r = dG - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bt + 208085
	dH = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bt + 530984
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn2771(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bs = m.G1
	Fn217(m, bs+211140, 81, bs+531016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	bp = m.G2
	bq = 32
	b1 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(bp+bq)<<(uint(b1)%64) | base.I64_extend_i32_u(b+196)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_extend_i32_u(bp+358)<<(uint(b1)%64) | base.I64_extend_i32_u(b+92)
	br = m.G1
	dE = m.G0
	q = dE - bq
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = br + 1606
	dF = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(dF)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = br + 526604
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn2771(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dC = m.G1
	dD = m.G1
	Fn296(m, dD+76155, 43, dC+531048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bo = m.G1
	Fn217(m, bo+211140, 81, bo+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dA = m.G1
	dB = m.G1
	Fn296(m, dB+76155, 43, dA+531000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bn = m.G1
	dy = m.G0
	p = dy - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bn + 208085
	dz = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bn + 530984
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2771(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bm = m.G1
	Fn217(m, bm+211140, 81, bm+531016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	bj = m.G2
	bk = 32
	b0 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(bj+bk)<<(uint(b0)%64) | base.I64_extend_i32_u(b+204)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_extend_i32_u(bj+358)<<(uint(b0)%64) | base.I64_extend_i32_u(b+196)
	bl = m.G1
	dw = m.G0
	o = dw - bk
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bl + 1606
	dx = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bl + 526604
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2771(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	du = m.G1
	dv = m.G1
	Fn296(m, dv+76155, 43, du+531048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ds = m.G1
	dt = m.G1
	Fn296(m, dt+76155, 43, ds+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bi = m.G1
	Fn217(m, bi+211140, 81, bi+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	cL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = cK + (cL+-1)&-8 + 8
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aW, E, e, g, l)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cM != 1 {
		z = l3
		goto b
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if cN&1 == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	if uint32(e) < uint32(aa) {
		goto d
	}
	if uint32(aa+1) < uint32(g) {
		goto d
	}
	aY = m.G1
	Fn217(m, aY+211140, 81, aY+531064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if cs&1 == 0 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	if uint32(f) < uint32(W) {
		goto c
	}
	if uint32(W+1) < uint32(i) {
		goto c
	}
	aI = m.G1
	Fn217(m, aI+211140, 81, aI+531064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+324))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if uint32(cg<<1) < uint32(l5) {
		goto T
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ch == 1 {
		goto Q
	}
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if el^2|em == 0 {
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ci == 2 {
		goto P
	}
	Fn3332(m, b+168, l1, l2+216, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE != 2 {
		goto V
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32(cj) < 2 {
		goto W
	}
	ck = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_extend_i32_u(ck+369)<<32 | base.I64_extend_i32_u(b+92)
	aF = m.G1
	cl = m.G0
	j = cl - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aF + 3000
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aF + 533916
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if cp == -1 {
		goto v
	}
	Fn3340(m, b+80, l1, l2, l3, l4, l5)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cr
	d = cq
	goto a
f:
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if co == 0 {
		z = l3
		goto b
	}
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+148))
	V = U << (uint(T) % 32)
	aG = V | T
	bV = *(*int64)(unsafe.Add(a, uint32(b)+140))
	if uint32(l5) <= uint32(V) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l4+V<<2))) = base.I32_wrap_i64(bV) + 1
X:
	if uint32(l5) <= uint32(aG) {
		c = T
		d = U
		goto a
	}
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l4+aG<<2))) = base.I32_wrap_i64(int64(uint64(bV)>>32)) + aH
	c = aH
	d = U
	goto a
V:
	en = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = en
	cn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	goto f
W:
	m.Env.Free(m, S)
	a = m.M
	Fn3334(m, b+136, l1, l2, l3)
	a = m.M
	goto f
U:
	Fn3334(m, b+136, l1, l2, l3)
	a = m.M
	goto f
S:
	X = l1 + 1712
	eo = *(*int64)(unsafe.Add(a, uint32(X)))
	ep = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if eo^2|ep == 0 {
		goto B
	}
	aJ = l2 + 216
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	aM = 0
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aN = aM
	aO = i
	Y = aM
Y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if uint32(B) < uint32(Y) {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = B
	if uint32(f) < uint32(B) {
		goto c
	}
	H = B + 1
	if uint32(H) < uint32(i) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if cu == 2 {
		goto O
	}
	Fn3330(m, b+168, X, l2+24, b+136, aN)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aP == 2 {
		goto Z
	}
	if aP != 1 {
		Z = aO
		aR = Y
		goto aa
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = A
	if uint32(f) < uint32(A) {
		goto l
	}
	if uint32(A+1) < uint32(J) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	if aK&1 != 0 {
		goto N
	}
	if bW^2|bX == 0 {
		goto M
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cv == 2 {
		goto L
	}
	Fn3331(m, b+208, l1, aJ, b+168)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aQ == 2 {
		goto h
	}
	if aQ != 1 {
		goto ab
	}
	if B == -1 {
		goto ac
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Z = H
	aR = cw
aa:
	if uint32(A) <= uint32(Z) {
		ar = Z
		as = I
		goto g
	}
	if B == -1 {
		goto ad
	}
	m.T0[aD].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aC, N, f, H, A)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cx == 0 {
		ar = H
		as = I
		goto g
	}
	aN = ct
	aO = H
	Y = aR
	goto Y
m:
	if aK&1 != 0 {
		goto K
	}
	if bW^2|bX == 0 {
		goto ae
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cE == 2 {
		goto af
	}
	Fn3332(m, b+168, l1, aJ, l3)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aU != 2 {
		goto ag
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn3336(m, cF)
	a = m.M
	Fn3334(m, b+92, l1, l2, l3)
	a = m.M
	L = l3
	goto e
Z:
	if I&1 != 0 {
		goto h
	}
	goto m
ah:
	bQ = aS
	at = 1
	bR = J
	bS = I
	goto t
ad:
	cC = m.G1
	cD = m.G1
	Fn296(m, cD+76155, 43, cC+530968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cA = m.G1
	cB = m.G1
	Fn296(m, cB+76155, 43, cA+530952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(J) <= uint32(aS) {
		goto ah
	}
	aT = m.G1
	cy = m.G0
	k = cy - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aT + 206488
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aT + 527360
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto ai
ag:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eq
	cI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	L = l3
	goto e
ae:
	Fn3334(m, b+92, l1, l2, l3)
	a = m.M
	L = l3
	goto e
af:
	cG = m.G1
	cH = m.G1
	Fn296(m, cH+76155, 43, cG+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ab = l1 + 1712
	er = *(*int64)(unsafe.Add(a, uint32(ab)))
	es = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if er^2|es == 0 {
		goto C
	}
	ac = b + 116
	ad = l2 + 216
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	aZ = 0
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = aZ
	a1 = g
	af = aZ
aj:
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if uint32(C) < uint32(af) {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	if uint32(e) < uint32(C) {
		goto d
	}
	P = C + 1
	if uint32(P) < uint32(g) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if cP == 2 {
		goto J
	}
	Fn3330(m, b+168, ab, l2+24, b+136, a0)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a2 == 2 {
		goto ak
	}
	if a2 != 1 {
		a4 = a1
		a5 = af
		goto al
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	if uint32(e) < uint32(l) {
		goto k
	}
	if uint32(l+1) < uint32(D) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	if ae&1 != 0 {
		goto I
	}
	if ax^2|ay == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cQ == 2 {
		goto G
	}
	Fn3331(m, b+208, l1, ad, b+168)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a3 == 2 {
		goto i
	}
	if a3 != 1 {
		goto am
	}
	if C == -1 {
		goto an
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a4 = P
	a5 = cR
al:
	if uint32(l) <= uint32(a4) {
		z = l3
		goto b
	}
	if C == -1 {
		goto ao
	}
	m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aW, E, e, P, l)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cS != 0 {
		a0 = cO
		a1 = P
		af = a5
		goto aj
	}
	z = l3
	goto b
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)+324))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	if uint32(c2<<1) < uint32(l5) {
		goto ap
	}
	if ae&1 != 0 {
		goto F
	}
	if ax^2|ay == 0 {
		goto aq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if c3 == 2 {
		goto ar
	}
	Fn3332(m, b+168, l1, ad, l3)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a7 != 2 {
		goto as
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn3336(m, c4)
	a = m.M
	Fn3334(m, b+136, l1, l2, l3)
	a = m.M
o:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c8 == 0 {
		z = l3
		goto b
	}
	ah = 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aj = ai << (uint(ah) % 32)
	a8 = aj | ah
	bY = *(*int64)(unsafe.Add(a, uint32(b)+140))
	if uint32(l5) <= uint32(aj) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aj<<2))) = base.I32_wrap_i64(bY) + 1
at:
	if uint32(l5) <= uint32(a8) {
		c = ah
		d = ai
		goto a
	}
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l4+a8<<2))) = base.I32_wrap_i64(int64(uint64(bY)>>32)) + a9
	c = a9
	d = ai
	goto a
ak:
	if ag&1 != 0 {
		goto i
	}
	goto n
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	if uint32(e) < uint32(K) {
		goto j
	}
	if uint32(K+1) < uint32(D) {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	Fn3340(m, b+48, l1, l2, b+168, l4, l5)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = c0
	d = cZ
	goto a
ao:
	cX = m.G1
	cY = m.G1
	Fn296(m, cY+76155, 43, cX+530968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cV = m.G1
	cW = m.G1
	Fn296(m, cW+76155, 43, cV+530952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	K = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(D) <= uint32(K) {
		goto au
	}
	a6 = m.G1
	cT = m.G0
	n = cT - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a6 + 206488
	cU = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = a6 + 527360
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	goto av
ap:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if c9 == -1 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	da = *(*int32)(unsafe.Add(a, uint32(ba)+304))
	db = *(*int32)(unsafe.Add(a, uint32(ba)+308))
	if da == db {
		goto ax
	}
aw:
	if ae&1 != 0 {
		goto E
	}
	if ax^2|ay == 0 {
		goto ay
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if dc == 2 {
		goto D
	}
	Fn3332(m, b+168, l1, ad, l3)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb != 2 {
		goto az
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn3336(m, dd)
	a = m.M
	Fn3340(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	df = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = df
	d = de
	goto a
as:
	et = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = et
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	goto o
aq:
	Fn3334(m, b+136, l1, l2, l3)
	a = m.M
	goto o
ar:
	c5 = m.G1
	c6 = m.G1
	Fn296(m, c6+76155, 43, c5+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if bb == 0 {
		z = l3
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	al = b + 108
	dl = m.G0
	h = dl - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uint32(Q+1) < uint32(ak) {
		goto aA
	}
	if uint32(Q) <= uint32(bc) {
		goto aB
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bc
	bd = m.G2
	bZ = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(bd+32)<<(uint(bZ)%64) | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(bd+358)<<(uint(bZ)%64) | base.I64_extend_i32_u(h+4)
	be = m.G1
	Fn217(m, be+1606, h+16, be+526604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn3340(m, b+8, l1, l2, l3, l4, l5)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = dj
	d = di
	goto a
ax:
	Fn3340(m, b+32, l1, l2, l3, l4, l5)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = dh
	d = dg
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	eu = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ev
	dm = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dm
	Fn3340(m, b+24, l1, l2, b+168, l4, l5)
	a = m.M
	bf = 1
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dn != bf {
		goto aD
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = bf
	d = do
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = ak
	m.G0 = h + 32
	goto aC
aD:
	bg = m.G1
	dp = m.G0
	F = dp - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 209061
	dq = m.G2
	bh = 8
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(dq+bh)<<32 | base.I64_extend_i32_u(F)
	dr = m.G1
	Fn217(m, dr+3861, F+bh, bg+533300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aq
	bN = m.G2
	bO = 32
	b5 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(bN+bO)<<(uint(b5)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(bN+358)<<(uint(b5)%64) | base.I64_extend_i32_u(b+136)
	bP = m.G1
	ei = m.G0
	y = ei - bO
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bP + 1606
	ej = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(ej)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bP + 526604
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = y + 12
	Fn2771(m, y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ef = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(ef+369)<<32 | base.I64_extend_i32_u(b+208)
	bM = m.G1
	eg = m.G0
	x = eg - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bM + 3000
	eh = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bM + 533916
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn2771(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ed = m.G1
	ee = m.G1
	Fn296(m, ee+76155, 43, ed+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bL = m.G1
	Fn217(m, bL+211140, 81, bL+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3340(m, b+56, l1, l2, l3, l4, l5)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = ec
	d = eb
	goto a
z:
	if bH == 0 {
		z = l3
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+172))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	if uint32(R+1) < uint32(ap) {
		goto p
	}
	if uint32(aq) < uint32(R) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	Fn3340(m, b+72, l1, l2, b+168, l4, l5)
	a = m.M
	bI = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d6 == bI {
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
		c = bI
		d = d7
		goto a
	}
	bJ = m.G1
	d8 = m.G0
	G = d8 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 209061
	d9 = m.G2
	bK = 8
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(d9+bK)<<32 | base.I64_extend_i32_u(G)
	ea = m.G1
	Fn217(m, ea+3861, G+bK, bJ+533300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bu, g, u, aq, ar, as, at, au, i, av, aw, ax, v, d, w, ay int32
	var az, j, k, b, L, bv, x, aA, N, aB, O, aC, P, y, aD, Q int32
	var aE, aF, aG, R, aH, S, z, aI, T, aJ, aK, f, aL, U, aM, V int32
	var W, aN, l, aO, aP, n, aQ, aR, bw, aS, aT, bx, aU, aV, o, aW int32
	var aX, aY, X, aZ, a0, A, a1, Y, Z, a2, p, aa, B, by, ab, a3 int32
	var c, e, C, h, a4, a5, ac, bz, a6, ad, ae, a7, D, q, r, s int32
	var a8, bA, bB, a9, ba, E, F, bb, af, G, bc, ag, ah, t, bd, ai int32
	var aj, be, bC, bD, bf, bg, H, I, bh, ak, al, am, an, J, bi, bj int32
	var ao, bk, bl, bm, ap, K, bn, bo int32
	var bp, bq, br, bs, bE, bF, bG, bH, bI, bt, bJ, bK, bL, bM, bN, bO int64
	_ = bz
	bu = m.G0
	g = bu - 336
	m.G0 = g
	bp = 4611686018427387904
	bq = base.I64_extend_i32_u(l1)
	br = base.I64_div_u_s(bp, bq)
	if uint32(l1) < 4097 {
		goto i
	}
	u = 1
	aq = base.I32_clz(l1|u) ^ 31
	ar = aq - int32(uint32(aq)>>(uint(u)%32))
	i = int32(uint32(int32(int64(u<<(uint(ar)%32))+int64(int32(uint32(l1)>>(uint(ar)%32))))) >> (uint(u) % 32))
j:
	bs = br + base.I64_extend_i32_u(base.B2i32(br*bq != bp))
	av = l0 + -24
	aw = l0 + 60
	ax = 0
	v = 1
	d = ax
	w = ax
k:
	ay = 0
	az = base.B2i32(uint32(d) < uint32(l1))
	if az == ay {
		Y = ay
		Z = 1
		goto l
	}
	j = d * 24
	k = l0 + j
	b = l1 - d
	if uint32(b) < uint32(i) {
		goto c
	}
	if 2 <= uint32(b) {
		goto m
	}
	o = b
a:
	aW = 1
	A = o<<(uint(aW)%32) | aW
d:
	a1 = 1
	bt = base.I64_extend_i32_u(d)
	Y = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(A)>>(uint(a1)%32))+d)+bt)*bs ^ (base.I64_extend_i32_u(d-int32(uint32(v)>>(uint(a1)%32)))+bt)*bs))
	Z = A
l:
	if uint32(w) < 2 {
		bl = v
		bm = w
		goto e
	}
	a2 = d * 24
	p = v
	aa = w
n:
	B = aa + -1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+B))))
	if uint32(by) < uint32(Y) {
		bl = p
		bm = aa
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+4+B<<2)))
	a3 = 1
	c = int32(uint32(ab) >> (uint(a3) % 32))
	e = int32(uint32(p) >> (uint(a3) % 32))
	C = c + e
	if uint32(l3) < uint32(C) {
		goto o
	}
	if (ab|p)&1 == 0 {
		goto p
	}
o:
	h = l0 + (d-C)*24
	if ab&1 == 0 {
		goto q
	}
r:
	if p&1 != 0 {
		goto s
	}
	a5 = 1
	Fn3680(m, h+c*24, e, l2, l3, base.I32_clz(e|a5)<<(uint(a5)%32)^62, 0)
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
	ac = e
u:
	if uint32(l3) < uint32(ac) {
		goto b
	}
	bz = base.B2i32(uint32(e) < uint32(c))
	a6 = 24
	ad = h + c*a6
	ae = ac * a6
	if ae == 0 {
		goto v
	}
	if uint32(e) < uint32(c) {
		goto w
	}
	a7 = h
x:
	base.MemoryCopy(m, l2, a7, ae)
v:
	D = l2 + ae
	if uint32(e) < uint32(c) {
		goto y
	}
	q = ad
	r = h
	s = l2
z:
	a8 = 12
	bA = *(*int32)(unsafe.Add(a, uint32(q+a8)))
	bB = *(*int32)(unsafe.Add(a, uint32(s+a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9 == ba {
		goto A
	}
	E = base.B2i32(uint32(a9) < uint32(ba))
B:
	if E != 0 {
		goto C
	}
	F = s
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bL
	bb = 24
	af = r + bb
	G = s + (E^1)*bb
	if G == D {
		am = af
		an = D
		J = G
		goto f
	}
	bc = q + E*24
	if bc != l0+a2 {
		q = bc
		r = af
		s = G
		goto z
	}
	am = af
	an = D
	J = G
f:
	bi = an - J
	if bi == 0 {
		goto b
	}
	base.MemoryCopy(m, am, J, bi)
b:
	bj = 1
	ao = C<<(uint(bj)%32) | bj
E:
	bk = 1
	if uint32(bk) < uint32(B) {
		p = ao
		aa = B
		goto n
	}
	ap = ao
	K = bk
F:
	*(*uint8)(unsafe.Add(a, uint32(g+270+K))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(g+4+K<<2))) = ap
	if az == 0 {
		goto g
	}
	bn = 1
	v = Z
	d = int32(uint32(Z)>>(uint(bn)%32)) + d
	w = K + bn
	goto k
i:
	as = l1 - int32(uint32(l1)>>1)
	at = 64
	if uint32(as) < uint32(at) {
		goto G
	}
	au = at
H:
	i = au
	goto j
G:
	au = as
	goto H
g:
	if ap&1 != 0 {
		goto I
	}
	bo = 1
	Fn3680(m, l0, l1, l2, l3, base.I32_clz(l1|bo)<<(uint(bo)%32)^62, 0)
	a = m.M
I:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto J
	}
	if uint32(i) < uint32(b) {
		goto K
	}
	aX = b
L:
	A = aX << 1
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(k+36)))
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if x == aA {
		goto M
	}
	N = base.B2i32(uint32(x) < uint32(aA))
N:
	if N != 0 {
		goto O
	}
	aB = 2
	if b == aB {
		o = aB
		goto a
	}
	O = 2
	aC = L
	P = x
	y = aw + j
P:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = *(*int32)(unsafe.Add(a, uint32(y+-12)))
	if Q == P {
		goto Q
	}
	aE = base.B2i32(uint32(Q) < uint32(P))
R:
	if aE != 0 {
		f = O
		goto h
	}
	aF = O + 1
	if b != aF {
		O = aF
		aC = aD
		P = Q
		y = y + 24
		goto P
	}
S:
	f = b
h:
	if uint32(f) < uint32(i) {
		goto c
	}
	if N == 0 {
		o = f
		goto a
	}
	aL = int32(uint32(f) >> 1)
	if aL == 0 {
		o = f
		goto a
	}
	U = f
	aM = aL
T:
	V = av + U*24
	W = l0
	aN = aM
U:
	l = W + j
	aO = 8
	aP = l + aO
	bE = *(*int64)(unsafe.Add(a, uint32(aP)))
	n = V + j
	aQ = n + aO
	bF = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = bF
	*(*int64)(unsafe.Add(a, uint32(aQ))) = bE
	aR = 20
	bw = *(*int32)(unsafe.Add(a, uint32(n+aR)))
	aS = 16
	aT = n + aS
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = l + aS
	bG = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l)))
	bI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bI
	*(*int64)(unsafe.Add(a, uint32(n))) = bH
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx
	*(*int32)(unsafe.Add(a, uint32(l+aR))) = bw
	aV = aN + -1
	if aV != 0 {
		V = V + -24
		W = W + 24
		aN = aV
		goto U
	}
	o = U
	goto a
O:
	aG = 2
	if b == aG {
		U = aG
		aM = 1
		goto T
	}
	R = 2
	aH = L
	S = x
	z = aw + j
V:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(z+-12)))
	if T == S {
		goto W
	}
	aJ = base.B2i32(uint32(T) < uint32(S))
X:
	if aJ != 1 {
		f = R
		goto h
	}
	aK = R + 1
	if b != aK {
		R = aK
		aH = aI
		S = T
		z = z + 24
		goto V
	}
	goto S
M:
	N = base.B2i32(uint32(L) < uint32(bv))
	goto N
Q:
	aE = base.B2i32(uint32(aD) < uint32(aC))
	goto R
W:
	aJ = base.B2i32(uint32(aI) < uint32(aH))
	goto X
J:
	aY = 32
	if uint32(b) < uint32(aY) {
		goto Y
	}
	X = aY
Z:
	aZ = 0
	Fn3680(m, k, X, l2, l3, aZ, aZ)
	a = m.M
	a0 = 1
	A = X<<(uint(a0)%32) | a0
	goto d
K:
	aX = i
	goto L
Y:
	X = b
	goto Z
e:
	ap = bl
	K = bm
	goto F
q:
	a4 = 1
	Fn3680(m, h, c, l2, l3, base.I32_clz(c|a4)<<(uint(a4)%32)^62, 0)
	a = m.M
	goto r
p:
	ao = C << 1
	goto E
t:
	ac = c
	goto u
w:
	a7 = ad
	goto x
y:
	ag = ad
	ah = D
	t = av + a2
aa:
	bd = -24
	ai = ag + bd
	aj = ah + bd
	be = -12
	bC = *(*int32)(unsafe.Add(a, uint32(ah+be)))
	bD = *(*int32)(unsafe.Add(a, uint32(ag+be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bf == bg {
		goto ab
	}
	H = base.B2i32(uint32(bf) < uint32(bg))
ac:
	if H != 0 {
		goto ad
	}
	I = aj
ae:
	bM = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bO
	bh = 24
	ak = aj + H*bh
	al = ai + (H^1)*bh
	if al == h {
		goto af
	}
	if ak != l2 {
		ag = al
		ah = ak
		t = t + -24
		goto aa
	}
af:
	am = al
	an = ak
	J = l2
	goto f
A:
	E = base.B2i32(uint32(bA) < uint32(bB))
	goto B
C:
	F = q
	goto D
ab:
	H = base.B2i32(uint32(bC) < uint32(bD))
	goto ac
ad:
	I = ai
	goto ae
	goto g
}
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dR, y, bS, e, b, ac, ad, ae, r, s, B, aT, aU, dS, dT, dU int32
	var af, ag, ah, bT, bU, bV, ai, aj, aV, bW, ak, bX, bY, bZ, b0, b1 int32
	var b2, b3, al, am, aW, b4, an, b5, b6, b7, f, aX, b8, b9, dV, dW int32
	var ca, cb, cc, cd, aY, aZ, ao, a0, a1, ce, cf, a2, t, cg, a3, ch int32
	var dX, dY, ci, a4, cj, ck, a5, cl, a6, g, C, cm, cn, co, a7, ap int32
	var a8, cp, D, k, a9, cq, ba, bb, bc, cr, bd, be, cs, bf, bg, aq int32
	var bh, bi, ct, cu, bj, u, cv, bk, cw, dZ, d0, cx, bl, cy, cz, bm int32
	var cA, bn, h, E, cB, cC, bo, bp, F, ar, l, bq, G, cD, br, bs int32
	var bt, cE, bu, bv, d1, as, d2, c, d3, d4, d5, d6, d7, d8, d9, cF int32
	var ea, n, eb, d, o, cG, v, ec, ed, cH, cI, bw, cJ, at, ee, ef int32
	var cK, cL, bx, H, cM, I, cN, eg, au, eh, cO, cP, av, cQ, cR, ei int32
	var ej, cS, cT, aw, J, ek, cU, K, el, cV, cW, ax, by, ay, az, aA int32
	var cX, i, em, en, cY, cZ, bz, c0, aB, eo, ep, c1, c2, bA, L, c3 int32
	var N, c4, eq, aC, er, c5, c6, aD, c7, c8, es, et, c9, da, aE, O int32
	var eu, db, P, ev, dc, dd, j, aF, bB, aG, aH, aI, de, bC, bD, w int32
	var df, bE, bF, dg, p, bG, bH, ew, Q, dh, di, aJ, z, bI, dj, ex int32
	var dk, dl, R, dm, dn, S, do, bJ, bK, bL, bM, dp, q, bN, bO, ey int32
	var T, dq, dr, bP, bQ, A, bR, ds, ez, dt, du, U, dv, dw, dx, V int32
	var dy, W, X, Y, Z, aa, dz, eA, eB, dA, dB, aK, aL, dC, eC, eD int32
	var dD, dE, aM, aN, ab, aO, x, dF, dG, dH, aP, dI, aQ, eE, aR, dJ int32
	var dK, dL, dM int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, aS, dN, dO, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, dP, fI, fJ, fK, fL, fM, fN, fO, dQ, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	dR = m.G0
	y = dR - 32
	m.G0 = y
	if 33 <= uint32(l1) {
		goto h
	}
	d = l0
	o = l1
b:
	if uint32(o) < 2 {
		goto a
	}
	cG = 1
	v = int32(uint32(o) >> (uint(cG) % 32))
	if uint32(o) < 8 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d+84)))
	ed = *(*int32)(unsafe.Add(a, uint32(d+60)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cH == cI {
		goto j
	}
	bw = base.B2i32(uint32(cH) < uint32(cI))
k:
	if bw != 0 {
		goto l
	}
	cJ = 72
m:
	at = d + cJ
	ee = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ef = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if cK == cL {
		goto n
	}
	bx = base.B2i32(uint32(cK) < uint32(cL))
o:
	H = d + (bx^1)*24
	if bw != 0 {
		goto p
	}
	cM = 48
q:
	I = d + cM
	cN = 12
	eg = *(*int32)(unsafe.Add(a, uint32(I+cN)))
	au = d + bx*24
	eh = *(*int32)(unsafe.Add(a, uint32(au+cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	cP = *(*int32)(unsafe.Add(a, uint32(au)))
	if cO == cP {
		goto r
	}
	av = base.B2i32(uint32(cO) < uint32(cP))
s:
	if av != 0 {
		goto t
	}
	cQ = I
u:
	cR = 12
	ei = *(*int32)(unsafe.Add(a, uint32(at+cR)))
	ej = *(*int32)(unsafe.Add(a, uint32(H+cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if cS == cT {
		goto v
	}
	aw = base.B2i32(uint32(cS) < uint32(cT))
w:
	if aw != 0 {
		goto x
	}
	J = cQ
y:
	ek = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if aw != 0 {
		goto z
	}
	cU = H
A:
	if av != 0 {
		goto B
	}
	K = cU
C:
	el = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if av != 0 {
		goto D
	}
	ax = au
E:
	fc = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fe
	if cV == cW {
		goto F
	}
	by = base.B2i32(uint32(cV) < uint32(cW))
G:
	if by != 0 {
		goto H
	}
	ay = K
I:
	ff = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fh
	if by != 0 {
		goto J
	}
	az = J
K:
	fi = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = fk
	if aw != 0 {
		goto L
	}
	aA = at
M:
	fl = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = fn
	cX = v * 24
	i = d + cX
	em = *(*int32)(unsafe.Add(a, uint32(i+84)))
	en = *(*int32)(unsafe.Add(a, uint32(i+60)))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+72))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if cY == cZ {
		goto N
	}
	bz = base.B2i32(uint32(cY) < uint32(cZ))
O:
	if bz != 0 {
		goto P
	}
	c0 = 72
Q:
	aB = i + c0
	eo = *(*int32)(unsafe.Add(a, uint32(i+36)))
	ep = *(*int32)(unsafe.Add(a, uint32(i+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c1 == c2 {
		goto R
	}
	bA = base.B2i32(uint32(c1) < uint32(c2))
S:
	L = i + (bA^1)*24
	if bz != 0 {
		goto T
	}
	c3 = 48
U:
	N = i + c3
	c4 = 12
	eq = *(*int32)(unsafe.Add(a, uint32(N+c4)))
	aC = i + bA*24
	er = *(*int32)(unsafe.Add(a, uint32(aC+c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if c5 == c6 {
		goto V
	}
	aD = base.B2i32(uint32(c5) < uint32(c6))
W:
	if aD != 0 {
		goto X
	}
	c7 = N
Y:
	c8 = 12
	es = *(*int32)(unsafe.Add(a, uint32(aB+c8)))
	et = *(*int32)(unsafe.Add(a, uint32(L+c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	da = *(*int32)(unsafe.Add(a, uint32(L)))
	if c9 == da {
		goto Z
	}
	aE = base.B2i32(uint32(c9) < uint32(da))
aa:
	if aE != 0 {
		goto ab
	}
	O = c7
ac:
	eu = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if aE != 0 {
		goto ad
	}
	db = L
ae:
	if aD != 0 {
		goto af
	}
	P = db
ag:
	ev = *(*int32)(unsafe.Add(a, uint32(P+12)))
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	j = l2 + cX
	if aD != 0 {
		goto ah
	}
	aF = aC
ai:
	fo = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fq
	if dc == dd {
		goto aj
	}
	bB = base.B2i32(uint32(dc) < uint32(dd))
ak:
	if bB != 0 {
		goto al
	}
	aG = P
am:
	fr = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ft
	if bB != 0 {
		goto an
	}
	aH = O
ao:
	fu = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = fw
	if aE != 0 {
		goto ap
	}
	aI = aB
aq:
	fx = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = fz
	w = 4
ar:
	df = o - v
	if uint32(v) <= uint32(w) {
		goto as
	}
	bE = w
	bF = w * 24
at:
	dg = bE * 24
	p = l2 + dg
	bG = d + dg
	fG = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fH
	dP = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dP
	bH = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ew = *(*int32)(unsafe.Add(a, uint32(p+-12)))
	Q = base.I32_wrap_i64(dP)
	dh = *(*int32)(unsafe.Add(a, uint32(p+-24)))
	if Q == dh {
		goto au
	}
	di = base.B2i32(uint32(Q) < uint32(dh))
av:
	if di != 1 {
		goto aw
	}
	fI = *(*int64)(unsafe.Add(a, uint32(p)+16))
	fJ = *(*int64)(unsafe.Add(a, uint32(p)+4))
	aJ = bF
ax:
	z = l2 + aJ
	bI = z + -24
	fK = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(z))) = fM
	if aJ != 24 {
		goto ay
	}
	R = l2
az:
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fI
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bH
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
aw:
	dm = bE + 1
	if dm != v {
		bE = dm
		bF = bF + 24
		goto at
	}
as:
	dn = v * 24
	S = l2 + dn
	if uint32(df) <= uint32(w) {
		goto aA
	}
	do = 24
	bJ = w * do
	bK = S
	bL = do
	bM = w
aB:
	dp = bM * 24
	q = S + dp
	bN = d + dn + dp
	fN = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fO
	dQ = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dQ
	bO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ey = *(*int32)(unsafe.Add(a, uint32(q+-12)))
	T = base.I32_wrap_i64(dQ)
	dq = *(*int32)(unsafe.Add(a, uint32(q+-24)))
	if T == dq {
		goto aC
	}
	dr = base.B2i32(uint32(T) < uint32(dq))
aD:
	if dr != 1 {
		goto aE
	}
	fP = *(*int64)(unsafe.Add(a, uint32(q)+16))
	fQ = *(*int64)(unsafe.Add(a, uint32(q)+4))
	bP = bK
	bQ = bL
aF:
	A = bP + bJ
	bR = A + -24
	fR = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(A))) = fT
	if bJ != bQ {
		goto aG
	}
	U = S
aH:
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fP
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(U))) = T
aE:
	dv = bM + 1
	if dv != df {
		bK = bK + 24
		bL = bL + -24
		bM = dv
		goto aB
	}
aA:
	dw = -24
	dx = o*24 + dw
	V = d
	dy = v
	W = l2
	X = l2 + dx
	Y = S + dw
	Z = d + dx
	aa = S
aI:
	dz = 12
	eA = *(*int32)(unsafe.Add(a, uint32(aa+dz)))
	eB = *(*int32)(unsafe.Add(a, uint32(W+dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(aa)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	if dA == dB {
		goto aJ
	}
	aK = base.B2i32(uint32(dA) < uint32(dB))
aK:
	if aK != 0 {
		goto aL
	}
	aL = W
aM:
	fU = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(V))) = fW
	dC = 12
	eC = *(*int32)(unsafe.Add(a, uint32(X+dC)))
	eD = *(*int32)(unsafe.Add(a, uint32(Y+dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(X)))
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dD == dE {
		goto aN
	}
	aM = base.B2i32(uint32(dD) < uint32(dE))
aO:
	if aM != 0 {
		goto aP
	}
	aN = X
aQ:
	fX = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = fZ
	ab = 24
	aO = aa + aK*ab
	x = W + (aK^1)*ab
	dF = Y + (0-aM)*ab
	dG = aM*ab + X
	dH = -24
	aP = V + ab
	dI = dy + -1
	if dI != 0 {
		V = aP
		dy = dI
		W = x
		X = dG + dH
		Y = dF
		Z = Z + dH
		aa = aO
		goto aI
	}
	aQ = dF + 24
	if o&1 == 0 {
		dK = x
		dL = aO
		goto aR
	}
	eE = base.B2i32(uint32(x) < uint32(aQ))
	if uint32(x) < uint32(aQ) {
		goto aS
	}
	aR = aO
aT:
	f0 = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = f2
	dJ = 24
	dK = x + eE*dJ
	dL = aO + base.B2i32(uint32(aQ) <= uint32(x))*dJ
aR:
	if dK != aQ {
		goto aU
	}
	if dL == dG+0 {
		goto a
	}
aU:
	dM = m.G1
	Fn217(m, dM+83910, 153, dM+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = y + 32
	return
h:
	bS = l2 + -24
	e = l0
	b = l1
	ac = l4
	ad = l5
c:
	if ac != 0 {
		goto aV
	}
	Fn3679(m, e, b, l2, l3, 1)
	a = m.M
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cF = m.G1
	ea = m.G0
	n = ea - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cF + 210882
	eb = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(eb)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cF + 534332
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	d1 = m.G1
	as = d1 + 534348
	d2 = m.G0
	c = d2 - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aY
	}
	if uint32(b) < uint32(b) {
		goto aZ
	}
	d3 = m.G2
	aS = base.I64_extend_i32_u(d3+32) << 32
	if uint32(h) <= uint32(b) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS | base.I64_extend_i32_u(c+8)
	d4 = m.G1
	Fn217(m, d4+1206, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ae = int32(uint32(b) >> 3)
	r = e + ae*168
	s = e + ae*96
	if uint32(b) < 64 {
		goto a1
	}
	if uint32(ae) < 8 {
		af = e
		ag = s
		ah = r
		goto a2
	}
	B = int32(uint32(ae) >> 3)
	aT = B * 96
	aU = B * 168
	dS = Fn3681(m, e, e+aT, e+aU, B)
	a = m.M
	dT = Fn3681(m, s, s+aT, s+aU, B)
	a = m.M
	dU = Fn3681(m, r, r+aT, r+aU, B)
	a = m.M
	af = dS
	ag = dT
	ah = dU
a2:
	bT = 12
	bU = *(*int32)(unsafe.Add(a, uint32(af+bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bT)))
	ai = *(*int32)(unsafe.Add(a, uint32(af)))
	aj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ai == aj {
		goto a3
	}
	aV = base.B2i32(uint32(ai) < uint32(aj))
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == ak {
		goto a5
	}
	bX = base.B2i32(uint32(ai) < uint32(ak))
a6:
	if aV != bX {
		b0 = af
		goto a7
	}
	if aj == ak {
		goto a8
	}
	bY = base.B2i32(uint32(aj) < uint32(ak))
a9:
	if aV^bY != 0 {
		goto ba
	}
	bZ = ag
bb:
	b0 = bZ
a7:
	f = b0
e:
	aX = ac + -1
	eF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = eH
	b8 = base.I32_div_u_s(f-e, int32(24))
	if ad == 0 {
		goto bc
	}
	b9 = 12
	dV = *(*int32)(unsafe.Add(a, uint32(ad+b9)))
	dW = *(*int32)(unsafe.Add(a, uint32(f+b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if ca == cb {
		goto bd
	}
	cc = base.B2i32(uint32(ca) < uint32(cb))
be:
	if cc != 1 {
		goto f
	}
bc:
	if uint32(l3) < uint32(b) {
		goto d
	}
	cd = b * 24
	aY = l2 + cd
	aZ = 0
	ao = e
	a0 = aY
	a1 = b8
bf:
	ce = e + a1*24
	if uint32(ce) <= uint32(ao) {
		g = aZ
		C = ao
		cm = a0
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = aZ
	t = ao
	cg = a0
bh:
	a3 = cg + -24
	ch = 12
	dX = *(*int32)(unsafe.Add(a, uint32(t+ch)))
	dY = *(*int32)(unsafe.Add(a, uint32(f+ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if ci == cf {
		goto bi
	}
	a4 = base.B2i32(uint32(ci) < uint32(cf))
bj:
	if a4 != 0 {
		goto bk
	}
	cj = a3
bl:
	ck = 24
	a5 = cj + a2*ck
	eI = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = eK
	cl = a2 + a4
	a6 = t + ck
	if uint32(a6) < uint32(ce) {
		a2 = cl
		t = a6
		cg = a3
		goto bh
	}
	g = cl
	C = a6
	cm = a3
bg:
	if a1 == b {
		goto bm
	}
	cn = cm + -24
	co = 24
	a7 = cn + g*co
	eL = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = eN
	aZ = g
	ao = C + co
	a0 = cn
	a1 = b
	goto bf
a1:
	b1 = 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e+b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s+b1)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == am {
		goto bn
	}
	aW = base.B2i32(uint32(al) < uint32(am))
bo:
	b4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == an {
		goto bp
	}
	b5 = base.B2i32(uint32(al) < uint32(an))
bq:
	if aW != b5 {
		f = e
		goto e
	}
	if am == an {
		goto br
	}
	b6 = base.B2i32(uint32(am) < uint32(an))
bs:
	if aW^b6 != 0 {
		goto bt
	}
	b7 = s
bu:
	f = b7
	goto e
a3:
	aV = base.B2i32(uint32(bU) < uint32(bV))
	goto a4
a5:
	bX = base.B2i32(uint32(bU) < uint32(bW))
	goto a6
a8:
	bY = base.B2i32(uint32(bV) < uint32(bW))
	goto a9
ba:
	bZ = ah
	goto bb
bn:
	aW = base.B2i32(uint32(b2) < uint32(b3))
	goto bo
bp:
	b5 = base.B2i32(uint32(b2) < uint32(b4))
	goto bq
br:
	b6 = base.B2i32(uint32(b3) < uint32(b4))
	goto bs
bt:
	b7 = r
	goto bu
f:
	if uint32(l3) < uint32(b) {
		goto d
	}
	cs = b * 24
	bf = l2 + cs
	bg = 0
	aq = e
	bh = bf
	bi = b8
bv:
	ct = e + bi*24
	if uint32(ct) <= uint32(aq) {
		h = bg
		E = aq
		cB = bh
		goto bw
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = bg
	u = aq
	cv = bh
bx:
	bk = cv + -24
	cw = 12
	dZ = *(*int32)(unsafe.Add(a, uint32(f+cw)))
	d0 = *(*int32)(unsafe.Add(a, uint32(u+cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if cu == cx {
		goto by
	}
	bl = base.B2i32(uint32(cx) <= uint32(cu))
bz:
	if bl != 0 {
		goto bA
	}
	cy = bk
bB:
	cz = 24
	bm = cy + bj*cz
	eX = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = eZ
	cA = bj + bl
	bn = u + cz
	if uint32(bn) < uint32(ct) {
		bj = cA
		u = bn
		cv = bk
		goto bx
	}
	h = cA
	E = bn
	cB = bk
bw:
	if bi == b {
		goto bC
	}
	cC = 24
	bo = l2 + h*cC
	e0 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = e2
	bg = h + 1
	aq = E + cC
	bh = cB + -24
	bi = b
	goto bv
bd:
	cc = base.B2i32(uint32(dV) < uint32(dW))
	goto be
bm:
	ap = g * 24
	if ap == 0 {
		goto bD
	}
	base.MemoryCopy(m, e, l2, ap)
bD:
	a8 = b - g
	if b == g {
		goto g
	}
	cp = e + ap
	if b == g+1 {
		bc = 0
		goto bE
	}
	D = bS + cd
	k = cp
	a9 = 0
bF:
	eO = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(k))) = eQ
	cq = 24
	ba = aY + (a9^536870910)*cq
	eR = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(k+cq))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(ba+16)))
	*(*int64)(unsafe.Add(a, uint32(k+40))) = eT
	bb = a9 + 2
	if a8&-2 != bb {
		D = D + -48
		k = k + 48
		a9 = bb
		goto bF
	}
	if a8&1 == 0 {
		goto g
	}
	bc = bb
bE:
	cr = 24
	bd = cp + bc*cr
	be = aY + (bc^-1)*cr
	eU = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eW
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto aW
	}
	Fn3680(m, e+ap, a8, l2, l3, aX, y+8)
	a = m.M
	if uint32(g) < 33 {
		d = e
		o = g
		goto b
	}
	b = g
	ac = aX
	goto c
bi:
	a4 = base.B2i32(uint32(dX) < uint32(dY))
	goto bj
bk:
	cj = l2
	goto bl
bC:
	bp = h * 24
	if bp == 0 {
		goto bG
	}
	base.MemoryCopy(m, e, l2, bp)
bG:
	if b == h {
		goto a
	}
	F = b - h
	ar = e + bp
	if b == h+1 {
		bt = 0
		goto bH
	}
	l = ar
	bq = 0
	G = bS + cs
bI:
	e3 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l))) = e5
	cD = 24
	br = bf + (bq^536870910)*cD
	e6 = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(l+cD))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(l+32))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(br+16)))
	*(*int64)(unsafe.Add(a, uint32(l+40))) = e8
	bs = bq + 2
	if F&-2 != bs {
		l = l + 48
		bq = bs
		G = G + -48
		goto bI
	}
	if F&1 == 0 {
		goto bJ
	}
	bt = bs
bH:
	cE = 24
	bu = ar + bt*cE
	bv = bf + (bt^-1)*cE
	e9 = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = fb
bJ:
	if uint32(b) < uint32(h) {
		goto aX
	}
	if uint32(F) < 33 {
		d = ar
		o = F
		goto b
	}
	e = ar
	b = F
	ac = aX
	ad = 0
	goto c
by:
	bl = base.B2i32(uint32(d0) <= uint32(dZ))
	goto bz
bA:
	cy = l2
	goto bB
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS | base.I64_extend_i32_u(c+8)
	d9 = m.G1
	Fn217(m, d9+1881, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d7 = m.G2
	dO = base.I64_extend_i32_u(d7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dO | base.I64_extend_i32_u(c+8)
	d8 = m.G1
	Fn217(m, d8+1881, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d5 = m.G2
	dN = base.I64_extend_i32_u(d5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dN | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dN | base.I64_extend_i32_u(c+8)
	d6 = m.G1
	Fn217(m, d6+1824, c+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fC
	de = v * 24
	bC = l2 + de
	bD = d + de
	fD = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = fF
	w = cG
	goto ar
j:
	bw = base.B2i32(uint32(ec) < uint32(ed))
	goto k
l:
	cJ = 48
	goto m
n:
	bx = base.B2i32(uint32(ee) < uint32(ef))
	goto o
p:
	cM = 72
	goto q
r:
	av = base.B2i32(uint32(eg) < uint32(eh))
	goto s
t:
	cQ = H
	goto u
v:
	aw = base.B2i32(uint32(ei) < uint32(ej))
	goto w
x:
	J = at
	goto y
z:
	cU = I
	goto A
B:
	K = au
	goto C
D:
	ax = I
	goto E
F:
	by = base.B2i32(uint32(ek) < uint32(el))
	goto G
H:
	ay = J
	goto I
J:
	az = K
	goto K
L:
	aA = H
	goto M
N:
	bz = base.B2i32(uint32(em) < uint32(en))
	goto O
P:
	c0 = 48
	goto Q
R:
	bA = base.B2i32(uint32(eo) < uint32(ep))
	goto S
T:
	c3 = 72
	goto U
V:
	aD = base.B2i32(uint32(eq) < uint32(er))
	goto W
X:
	c7 = L
	goto Y
Z:
	aE = base.B2i32(uint32(es) < uint32(et))
	goto aa
ab:
	O = aB
	goto ac
ad:
	db = N
	goto ae
af:
	P = aC
	goto ag
ah:
	aF = N
	goto ai
aj:
	bB = base.B2i32(uint32(eu) < uint32(ev))
	goto ak
al:
	aG = O
	goto am
an:
	aH = P
	goto ao
ap:
	aI = L
	goto aq
au:
	di = base.B2i32(uint32(bH) < uint32(ew))
	goto av
bK:
	R = l2 + dj
	goto az
ay:
	dj = aJ + -24
	ex = *(*int32)(unsafe.Add(a, uint32(z+-36)))
	dk = *(*int32)(unsafe.Add(a, uint32(z+-48)))
	if Q == dk {
		goto bL
	}
	dl = base.B2i32(uint32(Q) < uint32(dk))
bM:
	if dl != 0 {
		aJ = dj
		goto ax
	}
	goto bK
bL:
	dl = base.B2i32(uint32(bH) < uint32(ex))
	goto bM
aC:
	dr = base.B2i32(uint32(bO) < uint32(ey))
	goto aD
bN:
	U = ds + bJ
	goto aH
aG:
	ds = bP + -24
	ez = *(*int32)(unsafe.Add(a, uint32(A+-36)))
	dt = *(*int32)(unsafe.Add(a, uint32(A+-48)))
	if T == dt {
		goto bO
	}
	du = base.B2i32(uint32(T) < uint32(dt))
bP:
	if du != 0 {
		bP = ds
		bQ = bQ + 24
		goto aF
	}
	goto bN
bO:
	du = base.B2i32(uint32(bO) < uint32(ez))
	goto bP
aJ:
	aK = base.B2i32(uint32(eA) < uint32(eB))
	goto aK
aL:
	aL = aa
	goto aM
aN:
	aM = base.B2i32(uint32(eC) < uint32(eD))
	goto aO
aP:
	aN = Y
	goto aQ
aS:
	aR = x
	goto aT
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bA, h, q, at, au, av, aw, ax, k, ay, az, r, d, s, aA, aB int32
	var l, g, b, H, bB, t, aC, I, aD, J, aE, aF, u, aG, aH, aI int32
	var K, aJ, aK, L, aL, aM, v, aN, aO, aP, N, aQ, aR, e, w, aS int32
	var aT, O, P, Q, R, aU, bC, S, bD, aV, aW, bE, aX, bF, T, U int32
	var x, V, aY, aZ, bG, a0, bH, i, a1, a2, a3, W, a4, a5, y, a6 int32
	var X, Y, a7, n, Z, z, bI, aa, a8, c, f, A, a9, j, ba, ab int32
	var ac, bJ, bb, ad, ae, bc, B, o, p, af, bd, bK, bL, be, bf, C int32
	var bg, bM, ag, bh, D, bi, ah, ai, aj, bj, ak, al, bk, bN, bO, bl int32
	var bm, E, bn, bP, am, an, ao, F, ap, aq, bo, bp, ar, bq, br, bs int32
	var as, G, bt, bu int32
	var bv, bw, bx, by, bz int64
	_ = bJ
	bA = m.G0
	h = bA - 336
	m.G0 = h
	bv = 4611686018427387904
	bw = base.I64_extend_i32_u(l1)
	bx = base.I64_div_u_s(bv, bw)
	if uint32(l1) < 4097 {
		goto j
	}
	q = 1
	at = base.I32_clz(l1|q) ^ 31
	au = at - int32(uint32(at)>>(uint(q)%32))
	k = int32(uint32(int32(int64(q<<(uint(au)%32))+int64(int32(uint32(l1)>>(uint(au)%32))))) >> (uint(q) % 32))
k:
	by = bx + base.I64_extend_i32_u(base.B2i32(bx*bw != bv))
	ay = l0 + 5
	az = 0
	r = 1
	d = az
	s = az
l:
	aA = 0
	aB = base.B2i32(uint32(d) < uint32(l1))
	if aB == aA {
		X = aA
		Y = 1
		goto m
	}
	l = d << 1
	g = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	a1 = 1
	y = i<<(uint(a1)%32) | a1
d:
	a6 = 1
	bz = base.I64_extend_i32_u(d)
	X = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(y)>>(uint(a6)%32))+d)+bz)*by ^ (base.I64_extend_i32_u(d-int32(uint32(r)>>(uint(a6)%32)))+bz)*by))
	Y = y
m:
	if uint32(s) < 2 {
		br = r
		bs = s
		goto e
	}
	a7 = d << 1
	n = r
	Z = s
o:
	z = Z + -1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+z))))
	if uint32(bI) < uint32(X) {
		br = n
		bs = Z
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h+4+z<<2)))
	a8 = 1
	c = int32(uint32(aa) >> (uint(a8) % 32))
	f = int32(uint32(n) >> (uint(a8) % 32))
	A = c + f
	if uint32(l3) < uint32(A) {
		goto p
	}
	if (aa|n)&1 == 0 {
		goto q
	}
p:
	a9 = 1
	j = l0 + (d-A)<<(uint(a9)%32)
	if aa&a9 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	ab = 1
	Fn3683(m, j+c<<(uint(ab)%32), f, l2, l3, base.I32_clz(f|ab)<<(uint(ab)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	ac = f
v:
	if uint32(l3) < uint32(ac) {
		goto b
	}
	bJ = base.B2i32(uint32(f) < uint32(c))
	bb = 1
	ad = j + c<<(uint(bb)%32)
	ae = ac << (uint(bb) % 32)
	if ae == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	bc = j
y:
	base.MemoryCopy(m, l2, bc, ae)
w:
	B = l2 + ae
	if uint32(f) < uint32(c) {
		goto z
	}
	o = ad
	p = l2
	af = j
A:
	bd = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o+bd))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(p+bd))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if be == bf {
		goto B
	}
	C = base.B2i32(uint32(be) < uint32(bf))
C:
	if C != 0 {
		goto D
	}
	bg = p
E:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bM)
	ag = af + 2
	bh = 1
	D = p + (C^bh)<<(uint(bh)%32)
	if D == B {
		F = D
		ap = ag
		aq = B
		goto f
	}
	bi = o + C<<1
	if bi != l0+a7 {
		o = bi
		p = D
		af = ag
		goto A
	}
	F = D
	ap = ag
	aq = B
f:
	bo = aq - F
	if bo == 0 {
		goto b
	}
	base.MemoryCopy(m, ap, F, bo)
b:
	bp = 1
	ar = A<<(uint(bp)%32) | bp
F:
	bq = 1
	if uint32(bq) < uint32(z) {
		n = ar
		Z = z
		goto o
	}
	as = ar
	G = bq
G:
	*(*uint8)(unsafe.Add(a, uint32(h+270+G))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(h+4+G<<2))) = as
	if aB == 0 {
		goto g
	}
	bt = 1
	r = Y
	d = int32(uint32(Y)>>(uint(bt)%32)) + d
	s = G + bt
	goto l
j:
	av = l1 - int32(uint32(l1)>>1)
	aw = 64
	if uint32(av) < uint32(aw) {
		goto H
	}
	ax = aw
I:
	k = ax
	goto k
H:
	ax = av
	goto I
g:
	if as&1 != 0 {
		goto J
	}
	bu = 1
	Fn3683(m, l0, l1, l2, l3, base.I32_clz(l1|bu)<<(uint(bu)%32)^62, 0)
	a = m.M
J:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto K
	}
	if uint32(k) < uint32(b) {
		goto L
	}
	a2 = b
M:
	y = a2 << 1
	goto d
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == aC {
		goto N
	}
	I = base.B2i32(uint32(t) < uint32(aC))
O:
	if I != 0 {
		goto P
	}
	aD = 2
	if b == aD {
		i = aD
		goto a
	}
	J = 2
	aE = H
	aF = t
	u = ay + l
Q:
	aG = 255
	aH = aF & aG
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u+-1))))
	if K == aH {
		goto R
	}
	aJ = base.B2i32(uint32(K) < uint32(aH))
S:
	if aJ != 0 {
		e = J
		goto h
	}
	aK = J + 1
	if b != aK {
		J = aK
		aE = aI
		aF = K
		u = u + 2
		goto Q
	}
T:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if I == 0 {
		i = e
		goto a
	}
	w = int32(uint32(e) >> 1)
	if w == 0 {
		i = e
		goto a
	}
	aS = 1
	aT = e << (uint(aS) % 32)
	O = g + aT
	if w == aS {
		U = e
		x = 0
		V = O
		goto i
	}
	P = l0 + aT
	Q = l0
	R = 0
U:
	aU = P + l + -2
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	S = Q + l
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(bD)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bC)
	aV = 2
	aW = S + aV
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	aX = O + (R^2147483646)<<1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(bE)
	T = R + aV
	if w&2147483646 != T {
		P = P + -4
		Q = Q + 4
		R = T
		goto U
	}
	if w&1 == 0 {
		i = e
		goto a
	}
	U = e
	x = T
	V = O
i:
	aY = 1
	aZ = g + x<<(uint(aY)%32)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	a0 = V + (x^-1)<<(uint(aY)%32)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(bH)
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(bG)
	i = U
	goto a
V:
	U = 2
	x = 0
	V = g + 4
	goto i
P:
	if b == 2 {
		goto V
	}
	L = 2
	aL = H
	aM = t
	v = ay + l
W:
	aN = 255
	aO = aM & aN
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v+-1))))
	if N == aO {
		goto X
	}
	aQ = base.B2i32(uint32(N) < uint32(aO))
Y:
	if aQ != 1 {
		e = L
		goto h
	}
	aR = L + 1
	if b != aR {
		L = aR
		aL = aP
		aM = N
		v = v + 2
		goto W
	}
	goto T
N:
	I = base.B2i32(uint32(H) < uint32(bB))
	goto O
R:
	aJ = base.B2i32(uint32(aI) < uint32(aE&aG))
	goto S
X:
	aQ = base.B2i32(uint32(aP) < uint32(aL&aN))
	goto Y
K:
	a3 = 32
	if uint32(b) < uint32(a3) {
		goto Z
	}
	W = a3
aa:
	a4 = 0
	Fn3683(m, g, W, l2, l3, a4, a4)
	a = m.M
	a5 = 1
	y = W<<(uint(a5)%32) | a5
	goto d
L:
	a2 = k
	goto M
Z:
	W = b
	goto aa
e:
	as = br
	G = bs
	goto G
r:
	ba = 1
	Fn3683(m, j, c, l2, l3, base.I32_clz(c|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
	goto s
q:
	ar = A << 1
	goto F
u:
	ac = c
	goto v
x:
	bc = ad
	goto y
z:
	ah = ad
	ai = l0 + -2 + a7
	aj = B
ab:
	bj = -2
	ak = ah + bj
	al = aj + bj
	bk = -1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aj+bk))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bk))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bl == bm {
		goto ac
	}
	E = base.B2i32(uint32(bl) < uint32(bm))
ad:
	if E != 0 {
		goto ae
	}
	bn = al
af:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bP)
	am = 1
	an = al + E<<(uint(am)%32)
	ao = ak + (E^am)<<(uint(am)%32)
	if ao == j {
		goto ag
	}
	if an != l2 {
		ah = ao
		ai = ai + -2
		aj = an
		goto ab
	}
ag:
	F = l2
	ap = ao
	aq = an
	goto f
B:
	C = base.B2i32(uint32(bK) < uint32(bL))
	goto C
D:
	bg = o
	goto E
ac:
	E = base.B2i32(uint32(bN) < uint32(bO))
	goto ad
ae:
	bn = ak
	goto af
	goto g
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eV, x, W, d, b, X, Y, s, Z, t, aR, aa, aS, eW, eX, eY int32
	var ab, ac, ad, b1, b2, b3, ae, af, aT, b4, ag, b5, b6, b7, b8, b9 int32
	var ca, cb, ah, ai, aU, cc, aj, cd, ce, cf, l, aV, ak, al, cg, eZ int32
	var ch, ci, cj, ck, aW, am, aX, an, aY, y, cl, cm, cn, aZ, i, z int32
	var e0, co, ao, cp, n, a0, cq, e1, e2, cr, cs, a1, ct, cu, e3, e4 int32
	var cv, cw, a2, cx, cy, e5, a3, e6, cz, cA, a4, cB, cC, e7, cD, a5 int32
	var a6, ap, a7, cE, a8, A, cF, a9, e8, cG, cH, cI, ba, cJ, e9, cK int32
	var bb, f, bc, cL, cM, fa, B, bd, cN, v, C, be, fb, bf, fc, cO int32
	var fd, fe, bg, cP, cQ, bh, cR, bi, ff, cS, bj, aq, ar, bk, bl, D int32
	var cT, cU, cV, fg, cW, as, fh, o, j, E, bm, fi, cX, bn, cY, fj int32
	var fk, cZ, c0, bo, c1, c2, fl, fm, c3, c4, bp, c5, c6, fn, bq, fo int32
	var c7, c8, br, c9, da, fp, db, bs, at, bt, bu, dc, fq, dd, fr, de int32
	var F, df, bv, bw, fs, dg, bx, dh, ft, di, by, bz, dj, g, dk, fu int32
	var au, G, dl, bA, w, H, bB, fv, bC, fw, dm, fx, fy, bD, dn, do int32
	var bE, dp, bF, fz, dq, fA, av, fB, c, fC, fD, fE, fF, fG, fH, fI int32
	var dr, fJ, p, fK, e, k, q, ds, fL, fM, dt, du, bG, dv, aw, fN int32
	var fO, dw, dx, bH, dy, I, dz, J, bI, fP, ax, fQ, dA, dB, ay, dC int32
	var dD, fR, fS, dE, dF, az, K, fT, dG, L, fU, dH, dI, dJ, fV, dK int32
	var fW, bJ, dL, fX, dM, fY, dN, h, fZ, f0, dO, dP, bK, dQ, aA, f1 int32
	var f2, dR, dS, bL, dT, N, dU, O, bM, f3, aB, f4, dV, dW, aC, dX int32
	var dY, f5, f6, dZ, d0, aD, P, f7, d1, Q, f8, d2, d3, aE, d4, f9 int32
	var d5, ga, bN, d6, gb, d7, gc, gd, d8, d9, ge, ea, eb, ec, r, ed int32
	var bO, bP, ee, bQ, aF, gf, ef, eg, aG, eh, aH, aI, gg, ei, gh, ej int32
	var ek, el, em, en, R, bR, bS, bT, bU, eo, bV, aJ, gi, ep, eq, aK int32
	var er, bW, bX, aL, gj, es, gk, et, eu, ev, ew, ex, ey, S, bY, T int32
	var bZ, U, V, ez, eA, gl, gm, eB, eC, aM, eD, gn, eE, gp, gq, eF int32
	var eG, b0, eH, gr, aN, eI, eJ, aO, eK, eL, u, eM, eN, aP, gs, eO int32
	var gt, eP, eQ, eR, eS int32
	var aQ, eT, eU int64
	eV = m.G0
	x = eV - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto i
	}
	e = l0
	k = l1
b:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if 15 < uint32(k) {
		goto j
	}
	if uint32(k) <= 7 {
		goto k
	}
	ds = 4
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dt == du {
		goto l
	}
	bG = base.B2i32(uint32(dt) < uint32(du))
m:
	if bG != 0 {
		goto n
	}
	dv = 6
o:
	aw = e + dv
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dw == dx {
		goto p
	}
	bH = base.B2i32(uint32(dw) < uint32(dx))
q:
	dy = 1
	I = e + (bH^dy)<<(uint(dy)%32)
	if bG != 0 {
		goto r
	}
	dz = 4
s:
	J = e + dz
	bI = 1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(J+bI))))
	ax = e + bH<<(uint(bI)%32)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax+bI))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dA == dB {
		goto t
	}
	ay = base.B2i32(uint32(dA) < uint32(dB))
u:
	if ay != 0 {
		goto v
	}
	dC = J
w:
	dD = 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aw+dD))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(I+dD))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dE == dF {
		goto x
	}
	az = base.B2i32(uint32(dE) < uint32(dF))
y:
	if az != 0 {
		goto z
	}
	K = dC
A:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if az != 0 {
		goto B
	}
	dG = I
C:
	if ay != 0 {
		goto D
	}
	L = dG
E:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ay != 0 {
		goto F
	}
	dJ = ax
G:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(fV)
	if az != 0 {
		goto H
	}
	dK = aw
I:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(fW)
	if dH == dI {
		goto J
	}
	bJ = base.B2i32(uint32(dH) < uint32(dI))
K:
	if bJ != 0 {
		goto L
	}
	dL = L
M:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(fX)
	if bJ != 0 {
		goto N
	}
	dM = K
O:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(fY)
	dN = q << 1
	h = e + dN
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dO == dP {
		goto P
	}
	bK = base.B2i32(uint32(dO) < uint32(dP))
Q:
	if bK != 0 {
		goto R
	}
	dQ = 6
S:
	aA = h + dQ
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dR == dS {
		goto T
	}
	bL = base.B2i32(uint32(dR) < uint32(dS))
U:
	dT = 1
	N = h + (bL^dT)<<(uint(dT)%32)
	if bK != 0 {
		goto V
	}
	dU = 4
W:
	O = h + dU
	bM = 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(O+bM))))
	aB = h + bL<<(uint(bM)%32)
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+bM))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dV == dW {
		goto X
	}
	aC = base.B2i32(uint32(dV) < uint32(dW))
Y:
	if aC != 0 {
		goto Z
	}
	dX = O
aa:
	dY = 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+dY))))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(N+dY))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dZ == d0 {
		goto ab
	}
	aD = base.B2i32(uint32(dZ) < uint32(d0))
ac:
	if aD != 0 {
		goto ad
	}
	P = dX
ae:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	if aD != 0 {
		goto af
	}
	d1 = N
ag:
	if aC != 0 {
		goto ah
	}
	Q = d1
ai:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aE = l2 + dN
	if aC != 0 {
		goto aj
	}
	d4 = aB
ak:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(f9)
	if aD != 0 {
		goto al
	}
	d5 = aA
am:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	*(*uint16)(unsafe.Add(a, uint32(aE)+6)) = uint16(ga)
	if d2 == d3 {
		goto an
	}
	bN = base.B2i32(uint32(d2) < uint32(d3))
ao:
	if bN != 0 {
		goto ap
	}
	d6 = Q
aq:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	*(*uint16)(unsafe.Add(a, uint32(aE)+2)) = uint16(gb)
	if bN != 0 {
		goto ar
	}
	d7 = P
as:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	*(*uint16)(unsafe.Add(a, uint32(aE)+4)) = uint16(gc)
	r = ds
c:
	ed = k - q
	if uint32(q) <= uint32(r) {
		goto at
	}
	bO = r
	bP = r << 1
au:
	ee = bO << 1
	bQ = l2 + ee
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(e+ee))))
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(aF)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+-1))))
	ef = int32(uint32(aF) >> 8)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+-2))))
	aG = aF & 255
	if eg == aG {
		goto av
	}
	eh = base.B2i32(uint32(aG) < uint32(eg))
aw:
	if eh != 1 {
		goto ax
	}
	aH = bP
ay:
	aI = l2 + aH
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(aI+-2))))
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(gg)
	if aH != 2 {
		goto az
	}
	el = l2
aA:
	*(*uint16)(unsafe.Add(a, uint32(el))) = uint16(aF)
ax:
	em = bO + 1
	if em != q {
		bO = em
		bP = bP + 2
		goto au
	}
at:
	en = q << 1
	R = l2 + en
	if uint32(ed) <= uint32(r) {
		goto aB
	}
	bR = r << 1
	bS = R
	bT = 2
	bU = r
aC:
	eo = bU << 1
	bV = R + eo
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+en+eo))))
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(aJ)
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bV+-1))))
	ep = int32(uint32(aJ) >> 8)
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bV+-2))))
	aK = aJ & 255
	if eq == aK {
		goto aD
	}
	er = base.B2i32(uint32(aK) < uint32(eq))
aE:
	if er != 1 {
		goto aF
	}
	bW = bT
	bX = bS
aG:
	aL = bX + bR
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(aL+-2))))
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(gj)
	if bR != bW {
		goto aH
	}
	ev = R
aI:
	*(*uint16)(unsafe.Add(a, uint32(ev))) = uint16(aJ)
aF:
	ew = bU + 1
	if ew != ed {
		bS = bS + 2
		bT = bT + -2
		bU = ew
		goto aC
	}
aB:
	ex = -2
	ey = k<<1 + ex
	S = l2
	bY = e
	T = R + ex
	bZ = e + ey
	U = l2 + ey
	V = R
	ez = q
aJ:
	eA = 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(V+eA))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(S+eA))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if eB == eC {
		goto aK
	}
	aM = base.B2i32(uint32(eB) < uint32(eC))
aL:
	if aM != 0 {
		goto aM
	}
	eD = S
aN:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(gn)
	eE = 1
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(U+eE))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(T+eE))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eF == eG {
		goto aO
	}
	b0 = base.B2i32(uint32(eF) < uint32(eG))
aP:
	if b0 != 0 {
		goto aQ
	}
	eH = U
aR:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(gr)
	aN = 1
	eI = b0 << (uint(aN) % 32)
	eJ = T - eI
	aO = V + aM<<(uint(aN)%32)
	eK = eI + U
	eL = -2
	u = S + (aM^aN)<<(uint(aN)%32)
	eM = bY + 2
	eN = ez + -1
	if eN != 0 {
		S = u
		bY = eM
		T = eJ
		bZ = bZ + eL
		U = eK + eL
		V = aO
		ez = eN
		goto aJ
	}
	aP = eJ + 2
	if k&1 == 0 {
		eQ = u
		eR = aO
		goto aS
	}
	gs = base.B2i32(uint32(u) < uint32(aP))
	if uint32(u) < uint32(aP) {
		goto aT
	}
	eO = aO
aU:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	*(*uint16)(unsafe.Add(a, uint32(eM))) = uint16(gt)
	eP = 1
	eQ = u + gs<<(uint(eP)%32)
	eR = aO + base.B2i32(uint32(aP) <= uint32(u))<<(uint(eP)%32)
aS:
	if eQ != aP {
		goto aV
	}
	if eR == eK+0 {
		goto a
	}
aV:
	eS = m.G1
	Fn217(m, eS+83910, 153, eS+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
i:
	W = l2 + -2
	d = l0
	b = l1
	X = l4
	Y = l5
d:
	if X != 0 {
		goto aW
	}
	Fn3682(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dr = m.G1
	fJ = m.G0
	p = fJ - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dr + 210882
	fK = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(fK)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dr + 534332
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2771(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	fA = m.G1
	av = fA + 534348
	fB = m.G0
	c = fB - 32
	m.G0 = c
	if uint32(b) < uint32(g) {
		goto aZ
	}
	if uint32(b) < uint32(b) {
		goto a0
	}
	fC = m.G2
	aQ = base.I64_extend_i32_u(fC+32) << 32
	if uint32(g) <= uint32(b) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ | base.I64_extend_i32_u(c+8)
	fD = m.G1
	Fn217(m, fD+1206, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	s = d + b&1073741816
	Z = int32(uint32(b) >> 3)
	t = d + Z*14
	if uint32(b) < 64 {
		goto a2
	}
	if uint32(Z) < 8 {
		ab = d
		ac = s
		ad = t
		goto a3
	}
	aR = Z & -8
	aa = int32(uint32(Z) >> 3)
	aS = aa * 14
	eW = Fn3684(m, d, d+aR, d+aS, aa)
	a = m.M
	eX = Fn3684(m, s, s+aR, s+aS, aa)
	a = m.M
	eY = Fn3684(m, t, t+aR, t+aS, aa)
	a = m.M
	ab = eW
	ac = eX
	ad = eY
a3:
	b1 = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+b1))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+b1))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ae == af {
		goto a4
	}
	aT = base.B2i32(uint32(ae) < uint32(af))
a5:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == ag {
		goto a6
	}
	b5 = base.B2i32(uint32(ae) < uint32(ag))
a7:
	if aT != b5 {
		b8 = ab
		goto a8
	}
	if af == ag {
		goto a9
	}
	b6 = base.B2i32(uint32(af) < uint32(ag))
ba:
	if aT^b6 != 0 {
		goto bb
	}
	b7 = ac
bc:
	b8 = b7
a8:
	l = b8
f:
	aV = X + -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(al)
	cg = int32(uint32(l-d) >> 1)
	if Y == 0 {
		goto bd
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	ch = 255
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cj = al & ch
	if ci == cj {
		goto be
	}
	ck = base.B2i32(uint32(ci) < uint32(cj))
bf:
	if ck != 1 {
		goto g
	}
bd:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 1
	am = l2 + aW
	aX = 0
	an = d
	aY = am
	y = cg
bg:
	cl = y + -3
	if uint32(y) < uint32(cl) {
		goto bh
	}
	cm = cl
bi:
	cn = d + cm<<1
	if uint32(cn) <= uint32(an) {
		a6 = aX
		ap = an
		a7 = aY
		goto bj
	}
	aZ = aX
	i = an
	z = aY
bk:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	co = 255
	ao = ak & co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = al & co
	if cp == n {
		goto bl
	}
	a0 = base.B2i32(uint32(cp) < uint32(n))
bm:
	if a0 != 0 {
		goto bn
	}
	cq = z + -2
bo:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(cq+aZ<<1))) = uint16(e1)
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cr = i + 2
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs == n {
		goto bp
	}
	a1 = base.B2i32(uint32(cs) < uint32(n))
bq:
	if a1 != 0 {
		goto br
	}
	ct = z + -4
bs:
	cu = aZ + a0
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	*(*uint16)(unsafe.Add(a, uint32(ct+cu<<1))) = uint16(e3)
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cv = i + 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if cw == n {
		goto bt
	}
	a2 = base.B2i32(uint32(cw) < uint32(n))
bu:
	if a2 != 0 {
		goto bv
	}
	cx = z + -6
bw:
	cy = cu + a1
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	*(*uint16)(unsafe.Add(a, uint32(cx+cy<<1))) = uint16(e5)
	a3 = z + -8
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	cz = i + 6
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if cA == n {
		goto bx
	}
	a4 = base.B2i32(uint32(cA) < uint32(n))
by:
	if a4 != 0 {
		goto bz
	}
	cB = a3
bA:
	cC = cy + a2
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	*(*uint16)(unsafe.Add(a, uint32(cB+cC<<1))) = uint16(e7)
	cD = cC + a4
	a5 = i + 8
	if uint32(a5) < uint32(cn) {
		aZ = cD
		i = a5
		z = a3
		goto bk
	}
	a6 = cD
	ap = a5
	a7 = a3
bj:
	cE = d + y<<1
	if uint32(cE) <= uint32(ap) {
		f = a6
		bc = ap
		cL = a7
		goto bB
	}
	a8 = a6
	A = ap
	cF = a7
bC:
	a9 = cF + -2
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	cG = 255
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cI = al & cG
	if cH == cI {
		goto bD
	}
	ba = base.B2i32(uint32(cH) < uint32(cI))
bE:
	if ba != 0 {
		goto bF
	}
	cJ = a9
bG:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(cJ+a8<<1))) = uint16(e9)
	cK = a8 + ba
	bb = A + 2
	if uint32(bb) < uint32(cE) {
		a8 = cK
		A = bb
		cF = a9
		goto bC
	}
	f = cK
	bc = bb
	cL = a9
bB:
	if y == b {
		goto bH
	}
	cM = cL + -2
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*uint16)(unsafe.Add(a, uint32(cM+f<<1))) = uint16(fa)
	aX = f
	an = bc + 2
	aY = cM
	y = b
	goto bg
a2:
	b9 = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d+b9))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(s+b9))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah == ai {
		goto bI
	}
	aU = base.B2i32(uint32(ah) < uint32(ai))
bJ:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah == aj {
		goto bK
	}
	cd = base.B2i32(uint32(ah) < uint32(aj))
bL:
	if aU != cd {
		l = d
		goto f
	}
	if ai == aj {
		goto bM
	}
	ce = base.B2i32(uint32(ai) < uint32(aj))
bN:
	if aU^ce != 0 {
		goto bO
	}
	cf = s
bP:
	l = cf
	goto f
a4:
	aT = base.B2i32(uint32(b2) < uint32(b3))
	goto a5
a6:
	b5 = base.B2i32(uint32(b2) < uint32(b4))
	goto a7
a9:
	b6 = base.B2i32(uint32(b3) < uint32(b4))
	goto ba
bb:
	b7 = ad
	goto bc
bI:
	aU = base.B2i32(uint32(ca) < uint32(cb))
	goto bJ
bK:
	cd = base.B2i32(uint32(ca) < uint32(cc))
	goto bL
bM:
	ce = base.B2i32(uint32(cb) < uint32(cc))
	goto bN
bO:
	cf = t
	goto bP
g:
	if uint32(l3) < uint32(b) {
		goto e
	}
	bj = b << 1
	aq = l2 + bj
	ar = d
	bk = aq
	bl = 0
	D = cg
bQ:
	cT = D + -3
	if uint32(D) < uint32(cT) {
		goto bR
	}
	cU = cT
bS:
	cV = d + cU<<1
	if uint32(cV) <= uint32(ar) {
		at = ar
		bt = bk
		bu = bl
		goto bT
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cW = 255
	as = fg & cW
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = fh & cW
	j = ar
	E = bk
	bm = bl
bU:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o == cX {
		goto bV
	}
	bn = base.B2i32(uint32(cX) <= uint32(o))
bW:
	if bn != 0 {
		goto bX
	}
	cY = E + -2
bY:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(cY+bm<<1))) = uint16(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	cZ = j + 2
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if o == c0 {
		goto bZ
	}
	bo = base.B2i32(uint32(c0) <= uint32(o))
b0:
	if bo != 0 {
		goto b1
	}
	c1 = E + -4
b2:
	c2 = bm + bn
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	*(*uint16)(unsafe.Add(a, uint32(c1+c2<<1))) = uint16(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	c3 = j + 4
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if o == c4 {
		goto b3
	}
	bp = base.B2i32(uint32(c4) <= uint32(o))
b4:
	if bp != 0 {
		goto b5
	}
	c5 = E + -6
b6:
	c6 = c2 + bo
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	*(*uint16)(unsafe.Add(a, uint32(c5+c6<<1))) = uint16(fn)
	bq = E + -8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	c7 = j + 6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if o == c8 {
		goto b7
	}
	br = base.B2i32(uint32(c8) <= uint32(o))
b8:
	if br != 0 {
		goto b9
	}
	c9 = bq
ca:
	da = c6 + bp
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	*(*uint16)(unsafe.Add(a, uint32(c9+da<<1))) = uint16(fp)
	db = da + br
	bs = j + 8
	if uint32(bs) < uint32(cV) {
		j = bs
		E = bq
		bm = db
		goto bU
	}
	at = bs
	bt = bq
	bu = db
bT:
	dc = d + D<<1
	if uint32(dc) <= uint32(at) {
		bz = at
		dj = bt
		g = bu
		goto cb
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dd = 255
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	de = fr & dd
	F = at
	df = bt
	bv = bu
cc:
	bw = df + -2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if de == dg {
		goto cd
	}
	bx = base.B2i32(uint32(dg) <= uint32(de))
ce:
	if bx != 0 {
		goto cf
	}
	dh = bw
cg:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(dh+bv<<1))) = uint16(ft)
	di = bv + bx
	by = F + 2
	if uint32(by) < uint32(dc) {
		F = by
		df = bw
		bv = di
		goto cc
	}
	bz = by
	dj = bw
	g = di
cb:
	if D == b {
		goto ch
	}
	dk = 1
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	*(*uint16)(unsafe.Add(a, uint32(l2+g<<(uint(dk)%32)))) = uint16(fu)
	ar = bz + 2
	bk = dj + -2
	bl = g + dk
	D = b
	goto bQ
be:
	ck = base.B2i32(uint32(eZ) < uint32(ak&ch))
	goto bf
bH:
	B = f << 1
	if B == 0 {
		goto ci
	}
	base.MemoryCopy(m, d, l2, B)
ci:
	bd = b - f
	if b == f {
		goto h
	}
	cN = bd & 3
	if 4294967292 < uint32(f-b) {
		cP = 0
		goto cj
	}
	v = d + B
	C = 0
	be = W + aW
ck:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(fb)
	bf = 1
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(am+(C^2147483646)<<(uint(bf)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+2))) = uint16(fc)
	cO = 4
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(am+(C^2147483645)<<(uint(bf)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+cO))) = uint16(fd)
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(am+(C^2147483644)<<(uint(bf)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+6))) = uint16(fe)
	bg = C + cO
	if bd&-4 != bg {
		v = v + 8
		C = bg
		be = be + -8
		goto ck
	}
	if cN == 0 {
		goto h
	}
	cP = bg
cj:
	cQ = cP << 1
	bh = W + (aW - cQ)
	cR = cN
	bi = d + cQ + B
cl:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(ff)
	cS = cR + -1
	if cS != 0 {
		bh = bh + -2
		cR = cS
		bi = bi + 2
		goto cl
	}
h:
	if f == 0 {
		goto g
	}
	if uint32(b) < uint32(f) {
		goto aX
	}
	Fn3683(m, d+B, bd, l2, l3, aV, x+14)
	a = m.M
	if 33 <= uint32(f) {
		b = f
		X = aV
		goto d
	}
	e = d
	k = f
	goto b
bh:
	cm = 0
	goto bi
bl:
	a0 = base.B2i32(uint32(e0) < uint32(ao))
	goto bm
bn:
	cq = l2
	goto bo
bp:
	a1 = base.B2i32(uint32(e2) < uint32(ao))
	goto bq
br:
	ct = l2
	goto bs
bt:
	a2 = base.B2i32(uint32(e4) < uint32(ao))
	goto bu
bv:
	cx = l2
	goto bw
bx:
	a4 = base.B2i32(uint32(e6) < uint32(ao))
	goto by
bz:
	cB = l2
	goto bA
bD:
	ba = base.B2i32(uint32(e8) < uint32(ak&cG))
	goto bE
bF:
	cJ = l2
	goto bG
ch:
	au = g << 1
	if au == 0 {
		goto cm
	}
	base.MemoryCopy(m, d, l2, au)
cm:
	if b == g {
		goto a
	}
	G = b - g
	dl = G & 3
	bA = d + au
	if 4294967292 < uint32(g-b) {
		dn = 0
		goto cn
	}
	w = bA
	H = 0
	bB = W + bj
co:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(fv)
	bC = 1
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(aq+(H^2147483646)<<(uint(bC)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+2))) = uint16(fw)
	dm = 4
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(aq+(H^2147483645)<<(uint(bC)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+dm))) = uint16(fx)
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(aq+(H^2147483644)<<(uint(bC)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+6))) = uint16(fy)
	bD = H + dm
	if G&-4 != bD {
		w = w + 8
		H = bD
		bB = bB + -8
		goto co
	}
	if dl == 0 {
		goto cp
	}
	dn = bD
cn:
	do = dn << 1
	bE = W - do + bj
	dp = dl
	bF = d + do + au
cq:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(fz)
	dq = dp + -1
	if dq != 0 {
		bE = bE + -2
		dp = dq
		bF = bF + 2
		goto cq
	}
cp:
	if uint32(b) < uint32(g) {
		goto aY
	}
	if uint32(G) < 33 {
		e = bA
		k = G
		goto b
	}
	d = bA
	b = G
	X = aV
	Y = 0
	goto d
bR:
	cU = 0
	goto bS
bV:
	bn = base.B2i32(uint32(fi) <= uint32(as))
	goto bW
bX:
	cY = l2
	goto bY
bZ:
	bo = base.B2i32(uint32(fk) <= uint32(as))
	goto b0
b1:
	c1 = l2
	goto b2
b3:
	bp = base.B2i32(uint32(fm) <= uint32(as))
	goto b4
b5:
	c5 = l2
	goto b6
b7:
	br = base.B2i32(uint32(fo) <= uint32(as))
	goto b8
b9:
	c9 = l2
	goto ca
cd:
	bx = base.B2i32(uint32(fs) <= uint32(fq&dd))
	goto ce
cf:
	dh = l2
	goto cg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ | base.I64_extend_i32_u(c+8)
	fI = m.G1
	Fn217(m, fI+1881, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	fG = m.G2
	eU = base.I64_extend_i32_u(fG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eU | base.I64_extend_i32_u(c+8)
	fH = m.G1
	Fn217(m, fH+1881, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	fE = m.G2
	eT = base.I64_extend_i32_u(fE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT | base.I64_extend_i32_u(c+8)
	fF = m.G1
	Fn217(m, fF+1824, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = 1
	eb = l2 + k<<(uint(ea)%32)
	Fn3685(m, e, l2, eb)
	a = m.M
	ec = q << (uint(ea) % 32)
	Fn3685(m, e+ec, l2+ec, eb+16)
	a = m.M
	r = 8
	goto c
k:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(gd)
	d8 = 1
	d9 = q << (uint(d8) % 32)
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(e+d9))))
	*(*uint16)(unsafe.Add(a, uint32(l2+d9))) = uint16(ge)
	r = d8
	goto c
l:
	bG = base.B2i32(uint32(fL) < uint32(fM))
	goto m
n:
	dv = ds
	goto o
p:
	bH = base.B2i32(uint32(fN) < uint32(fO))
	goto q
r:
	dz = 6
	goto s
t:
	ay = base.B2i32(uint32(fP) < uint32(fQ))
	goto u
v:
	dC = I
	goto w
x:
	az = base.B2i32(uint32(fR) < uint32(fS))
	goto y
z:
	K = aw
	goto A
B:
	dG = J
	goto C
D:
	L = ax
	goto E
F:
	dJ = J
	goto G
H:
	dK = I
	goto I
J:
	bJ = base.B2i32(uint32(fT) < uint32(fU))
	goto K
L:
	dL = K
	goto M
N:
	dM = L
	goto O
P:
	bK = base.B2i32(uint32(fZ) < uint32(f0))
	goto Q
R:
	dQ = 4
	goto S
T:
	bL = base.B2i32(uint32(f1) < uint32(f2))
	goto U
V:
	dU = 6
	goto W
X:
	aC = base.B2i32(uint32(f3) < uint32(f4))
	goto Y
Z:
	dX = N
	goto aa
ab:
	aD = base.B2i32(uint32(f5) < uint32(f6))
	goto ac
ad:
	P = aA
	goto ae
af:
	d1 = O
	goto ag
ah:
	Q = aB
	goto ai
aj:
	d4 = O
	goto ak
al:
	d5 = N
	goto am
an:
	bN = base.B2i32(uint32(f7) < uint32(f8))
	goto ao
ap:
	d6 = P
	goto aq
ar:
	d7 = Q
	goto as
av:
	eh = base.B2i32(uint32(ef) < uint32(gf))
	goto aw
cr:
	el = l2 + ei
	goto aA
az:
	ei = aH + -2
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-3))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-4))))
	if ej == aG {
		goto cs
	}
	ek = base.B2i32(uint32(aG) < uint32(ej))
ct:
	if ek != 0 {
		aH = ei
		goto ay
	}
	goto cr
cs:
	ek = base.B2i32(uint32(ef) < uint32(gh))
	goto ct
aD:
	er = base.B2i32(uint32(ep) < uint32(gi))
	goto aE
cu:
	ev = es + bR
	goto aI
aH:
	es = bX + -2
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-3))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-4))))
	if et == aK {
		goto cv
	}
	eu = base.B2i32(uint32(aK) < uint32(et))
cw:
	if eu != 0 {
		bW = bW + 2
		bX = es
		goto aG
	}
	goto cu
cv:
	eu = base.B2i32(uint32(ep) < uint32(gk))
	goto cw
aK:
	aM = base.B2i32(uint32(gl) < uint32(gm))
	goto aL
aM:
	eD = V
	goto aN
aO:
	b0 = base.B2i32(uint32(gp) < uint32(gq))
	goto aP
aQ:
	eH = T
	goto aR
aT:
	eO = u
	goto aU
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bs, h, q, at, au, av, aw, ax, k, ay, az, r, d, s, aA, aB int32
	var l, g, b, H, bt, t, aC, I, aD, J, aE, K, u, aF, L, aG int32
	var aH, N, aI, O, v, aJ, P, aK, aL, e, w, aM, Q, R, S, T int32
	var aN, U, aO, aP, V, W, X, x, aQ, aR, aS, i, aT, aU, aV, Y int32
	var aW, aX, y, aY, Z, aa, aZ, n, ab, z, bu, ac, a0, c, f, A int32
	var j, a1, a2, ad, bv, a3, ae, af, a4, B, o, p, ag, a5, bw, bx int32
	var a6, a7, C, a8, ah, D, a9, ai, aj, ak, ba, al, am, bb, by, bz int32
	var bc, bd, E, be, bf, an, ao, F, ap, aq, bg, bh, ar, bi, bj, bk int32
	var as, G, bl, bm int32
	var bn, bo, bp, bq, bA, bB, bC, bD, bE, bF, br, bG, bH int64
	_ = bv
	bs = m.G0
	h = bs - 336
	m.G0 = h
	bn = 4611686018427387904
	bo = base.I64_extend_i32_u(l1)
	bp = base.I64_div_u_s(bn, bo)
	if uint32(l1) < 4097 {
		goto j
	}
	q = 1
	at = base.I32_clz(l1|q) ^ 31
	au = at - int32(uint32(at)>>(uint(q)%32))
	k = int32(uint32(int32(int64(q<<(uint(au)%32))+int64(int32(uint32(l1)>>(uint(au)%32))))) >> (uint(q) % 32))
k:
	bq = bp + base.I64_extend_i32_u(base.B2i32(bp*bo != bn))
	ay = l0 + 20
	az = 0
	r = 1
	d = az
	s = az
l:
	aA = 0
	aB = base.B2i32(uint32(d) < uint32(l1))
	if aB == aA {
		Z = aA
		aa = 1
		goto m
	}
	l = d << 3
	g = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aT = 1
	y = i<<(uint(aT)%32) | aT
d:
	aY = 1
	br = base.I64_extend_i32_u(d)
	Z = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(y)>>(uint(aY)%32))+d)+br)*bq ^ (base.I64_extend_i32_u(d-int32(uint32(r)>>(uint(aY)%32)))+br)*bq))
	aa = y
m:
	if uint32(s) < 2 {
		bj = r
		bk = s
		goto e
	}
	aZ = d << 3
	n = r
	ab = s
o:
	z = ab + -1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+z))))
	if uint32(bu) < uint32(Z) {
		bj = n
		bk = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+4+z<<2)))
	a0 = 1
	c = int32(uint32(ac) >> (uint(a0) % 32))
	f = int32(uint32(n) >> (uint(a0) % 32))
	A = c + f
	if uint32(l3) < uint32(A) {
		goto p
	}
	if (ac|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-A)<<3
	if ac&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	a2 = 1
	Fn3688(m, j+c<<3, f, l2, l3, base.I32_clz(f|a2)<<(uint(a2)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	ad = f
v:
	if uint32(l3) < uint32(ad) {
		goto b
	}
	bv = base.B2i32(uint32(f) < uint32(c))
	a3 = 3
	ae = j + c<<(uint(a3)%32)
	af = ad << (uint(a3) % 32)
	if af == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	a4 = j
y:
	base.MemoryCopy(m, l2, a4, af)
w:
	B = l2 + af
	if uint32(f) < uint32(c) {
		goto z
	}
	o = ae
	p = l2
	ag = j
A:
	a5 = 4
	bw = *(*int32)(unsafe.Add(a, uint32(o+a5)))
	bx = *(*int32)(unsafe.Add(a, uint32(p+a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == a7 {
		goto B
	}
	C = base.B2i32(uint32(a6) < uint32(a7))
C:
	if C != 0 {
		goto D
	}
	a8 = p
E:
	bG = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = bG
	ah = ag + 8
	D = p + (C^1)<<3
	if D == B {
		F = D
		ap = ah
		aq = B
		goto f
	}
	a9 = o + C<<3
	if a9 != l0+aZ {
		o = a9
		p = D
		ag = ah
		goto A
	}
	F = D
	ap = ah
	aq = B
f:
	bg = aq - F
	if bg == 0 {
		goto b
	}
	base.MemoryCopy(m, ap, F, bg)
b:
	bh = 1
	ar = A<<(uint(bh)%32) | bh
F:
	bi = 1
	if uint32(bi) < uint32(z) {
		n = ar
		ab = z
		goto o
	}
	as = ar
	G = bi
G:
	*(*uint8)(unsafe.Add(a, uint32(h+270+G))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(h+4+G<<2))) = as
	if aB == 0 {
		goto g
	}
	bl = 1
	r = aa
	d = int32(uint32(aa)>>(uint(bl)%32)) + d
	s = G + bl
	goto l
j:
	av = l1 - int32(uint32(l1)>>1)
	aw = 64
	if uint32(av) < uint32(aw) {
		goto H
	}
	ax = aw
I:
	k = ax
	goto k
H:
	ax = av
	goto I
g:
	if as&1 != 0 {
		goto J
	}
	bm = 1
	Fn3688(m, l0, l1, l2, l3, base.I32_clz(l1|bm)<<(uint(bm)%32)^62, 0)
	a = m.M
J:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto K
	}
	if uint32(k) < uint32(b) {
		goto L
	}
	aU = b
M:
	y = aU << 1
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == aC {
		goto N
	}
	I = base.B2i32(uint32(t) < uint32(aC))
O:
	if I != 0 {
		goto P
	}
	aD = 2
	if b == aD {
		i = aD
		goto a
	}
	J = 2
	aE = H
	K = t
	u = ay + l
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	L = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	if L == K {
		goto R
	}
	aG = base.B2i32(uint32(L) < uint32(K))
S:
	if aG != 0 {
		e = J
		goto h
	}
	aH = J + 1
	if b != aH {
		J = aH
		aE = aF
		K = L
		u = u + 8
		goto Q
	}
T:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if I == 0 {
		i = e
		goto a
	}
	w = int32(uint32(e) >> 1)
	if w == 0 {
		i = e
		goto a
	}
	aM = e << 3
	Q = g + aM
	if w == 1 {
		W = Q
		X = e
		x = 0
		goto i
	}
	R = l0 + aM
	S = l0
	T = 0
U:
	aN = R + l + -8
	bA = *(*int64)(unsafe.Add(a, uint32(aN)))
	U = S + l
	bB = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = bB
	*(*int64)(unsafe.Add(a, uint32(U))) = bA
	aO = U + 8
	bC = *(*int64)(unsafe.Add(a, uint32(aO)))
	aP = Q + (T^536870910)<<3
	bD = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = bD
	*(*int64)(unsafe.Add(a, uint32(aP))) = bC
	V = T + 2
	if w&2147483646 != V {
		R = R + -16
		S = S + 16
		T = V
		goto U
	}
	if w&1 == 0 {
		i = e
		goto a
	}
	W = Q
	X = e
	x = V
i:
	aQ = 3
	aR = g + x<<(uint(aQ)%32)
	bE = *(*int64)(unsafe.Add(a, uint32(aR)))
	aS = W + (x^-1)<<(uint(aQ)%32)
	bF = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = bF
	*(*int64)(unsafe.Add(a, uint32(aS))) = bE
	i = X
	goto a
V:
	W = g + 16
	X = 2
	x = 0
	goto i
P:
	if b == 2 {
		goto V
	}
	N = 2
	aI = H
	O = t
	v = ay + l
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(v+-4)))
	if P == O {
		goto X
	}
	aK = base.B2i32(uint32(P) < uint32(O))
Y:
	if aK != 1 {
		e = N
		goto h
	}
	aL = N + 1
	if b != aL {
		N = aL
		aI = aJ
		O = P
		v = v + 8
		goto W
	}
	goto T
N:
	I = base.B2i32(uint32(H) < uint32(bt))
	goto O
R:
	aG = base.B2i32(uint32(aF) < uint32(aE))
	goto S
X:
	aK = base.B2i32(uint32(aJ) < uint32(aI))
	goto Y
K:
	aV = 32
	if uint32(b) < uint32(aV) {
		goto Z
	}
	Y = aV
aa:
	aW = 0
	Fn3688(m, g, Y, l2, l3, aW, aW)
	a = m.M
	aX = 1
	y = Y<<(uint(aX)%32) | aX
	goto d
L:
	aU = k
	goto M
Z:
	Y = b
	goto aa
e:
	as = bj
	G = bk
	goto G
r:
	a1 = 1
	Fn3688(m, j, c, l2, l3, base.I32_clz(c|a1)<<(uint(a1)%32)^62, 0)
	a = m.M
	goto s
q:
	ar = A << 1
	goto F
u:
	ad = c
	goto v
x:
	a4 = ae
	goto y
z:
	ai = ae
	aj = l0 + -8 + aZ
	ak = B
ab:
	ba = -8
	al = ai + ba
	am = ak + ba
	bb = -4
	by = *(*int32)(unsafe.Add(a, uint32(ak+bb)))
	bz = *(*int32)(unsafe.Add(a, uint32(ai+bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if bc == bd {
		goto ac
	}
	E = base.B2i32(uint32(bc) < uint32(bd))
ad:
	if E != 0 {
		goto ae
	}
	be = am
af:
	bH = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bH
	bf = 3
	an = am + E<<(uint(bf)%32)
	ao = al + (E^1)<<(uint(bf)%32)
	if ao == j {
		goto ag
	}
	if an != l2 {
		ai = ao
		aj = aj + -8
		ak = an
		goto ab
	}
ag:
	F = l2
	ap = ao
	aq = an
	goto f
B:
	C = base.B2i32(uint32(bw) < uint32(bx))
	goto C
D:
	a8 = o
	goto E
ac:
	E = base.B2i32(uint32(by) < uint32(bz))
	goto ad
ae:
	be = al
	goto af
	goto g
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eF, y, Y, d, b, Z, aa, ab, s, t, z, aO, aP, eG, eH, eI int32
	var ac, ad, ae, bX, bY, bZ, af, ag, aQ, b0, ah, b1, b2, b3, b4, b5 int32
	var b6, b7, ai, aj, aR, b8, ak, b9, ca, cb, n, aS, u, f, cc, eJ int32
	var cd, ce, aT, al, aU, aV, am, A, cf, cg, ch, aW, B, j, eK, ci int32
	var aX, cj, eL, ck, cl, aY, cm, cn, eM, co, cp, aZ, cq, cr, a0, eN int32
	var cs, ct, a1, cu, cv, cw, a2, a3, a4, an, cx, a5, cy, C, a6, eO int32
	var cz, a7, cA, cB, a8, g, cC, a9, cD, D, ba, cE, w, E, bb, bc int32
	var bd, cF, cG, cH, be, bf, cI, bg, ao, bh, ap, bi, F, cJ, cK, cL int32
	var aq, o, G, k, bj, eP, cM, bk, cN, eQ, cO, cP, bl, cQ, cR, eR int32
	var cS, cT, bm, cU, cV, bn, eS, cW, cX, bo, cY, cZ, c0, bp, bq, ar int32
	var br, c1, eT, c2, c3, H, bs, bt, eU, c4, bu, c5, c6, bv, c7, bw int32
	var h, as, I, c8, bx, x, J, by, bz, bA, c9, da, db, bB, bC, dc int32
	var eV, at, eW, c, eX, eY, eZ, e0, e1, e2, e3, dd, e4, p, e5, e int32
	var l, q, e6, e7, de, df, bD, dg, au, e8, e9, dh, di, bE, K, dj int32
	var L, dk, fa, av, fb, dl, dm, aw, dn, do, fc, fd, dp, dq, ax, N int32
	var fe, dr, O, ff, ds, dt, du, dv, bF, dw, dx, dy, i, fg, fh, dz int32
	var dA, bG, dB, ay, fi, fj, dC, dD, bH, P, dE, Q, dF, fk, az, fl int32
	var dG, dH, aA, dI, dJ, fm, fn, dK, dL, aB, R, fo, dM, S, fp, dN int32
	var dO, aC, dP, dQ, bI, dR, dS, dT, dU, dV, dW, r, dX, bJ, bK, dY int32
	var bL, fq, dZ, d0, aD, d1, aE, aF, d2, fr, d3, d4, d5, d6, d7, T int32
	var bM, bN, bO, bP, d8, bQ, fs, d9, ea, aG, eb, bR, bS, aH, ec, ft int32
	var ed, ee, ef, eg, eh, ei, U, bT, bU, V, W, X, ej, ek, fu, fv int32
	var el, em, aI, en, eo, fw, fx, ep, eq, bV, er, bW, es, et, aJ, eu int32
	var ev, v, ew, ex, aK, fy, ey, ez, eA, eB, eC int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, aL, eD, eE, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, aM, f5, aN, f6, f7, f8, f9 int64
	eF = m.G0
	y = eF - 16
	m.G0 = y
	if 33 <= uint32(l1) {
		goto i
	}
	e = l0
	l = l1
b:
	if uint32(l) < 2 {
		goto a
	}
	q = int32(uint32(l) >> 1)
	if 15 < uint32(l) {
		goto j
	}
	if uint32(l) <= 7 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	de = *(*int32)(unsafe.Add(a, uint32(e)+24))
	df = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if de == df {
		goto l
	}
	bD = base.B2i32(uint32(de) < uint32(df))
m:
	if bD != 0 {
		goto n
	}
	dg = 24
o:
	au = e + dg
	e8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if dh == di {
		goto p
	}
	bE = base.B2i32(uint32(dh) < uint32(di))
q:
	K = e + (bE^1)<<3
	if bD != 0 {
		goto r
	}
	dj = 16
s:
	L = e + dj
	dk = 4
	fa = *(*int32)(unsafe.Add(a, uint32(L+dk)))
	av = e + bE<<3
	fb = *(*int32)(unsafe.Add(a, uint32(av+dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if dl == dm {
		goto t
	}
	aw = base.B2i32(uint32(dl) < uint32(dm))
u:
	if aw != 0 {
		goto v
	}
	dn = L
w:
	do = 4
	fc = *(*int32)(unsafe.Add(a, uint32(au+do)))
	fd = *(*int32)(unsafe.Add(a, uint32(K+do)))
	dp = *(*int32)(unsafe.Add(a, uint32(au)))
	dq = *(*int32)(unsafe.Add(a, uint32(K)))
	if dp == dq {
		goto x
	}
	ax = base.B2i32(uint32(dp) < uint32(dq))
y:
	if ax != 0 {
		goto z
	}
	N = dn
A:
	fe = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if ax != 0 {
		goto B
	}
	dr = K
C:
	if aw != 0 {
		goto D
	}
	O = dr
E:
	ff = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(N)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw != 0 {
		goto F
	}
	du = av
G:
	fV = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fV
	if ax != 0 {
		goto H
	}
	dv = au
I:
	fW = *(*int64)(unsafe.Add(a, uint32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fW
	if ds == dt {
		goto J
	}
	bF = base.B2i32(uint32(ds) < uint32(dt))
K:
	if bF != 0 {
		goto L
	}
	dw = O
M:
	fX = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fX
	if bF != 0 {
		goto N
	}
	dx = N
O:
	fY = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fY
	dy = q << 3
	i = e + dy
	fg = *(*int32)(unsafe.Add(a, uint32(i+28)))
	fh = *(*int32)(unsafe.Add(a, uint32(i+20)))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dz == dA {
		goto P
	}
	bG = base.B2i32(uint32(dz) < uint32(dA))
Q:
	if bG != 0 {
		goto R
	}
	dB = 24
S:
	ay = i + dB
	fi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	fj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if dC == dD {
		goto T
	}
	bH = base.B2i32(uint32(dC) < uint32(dD))
U:
	P = i + (bH^1)<<3
	if bG != 0 {
		goto V
	}
	dE = 16
W:
	Q = i + dE
	dF = 4
	fk = *(*int32)(unsafe.Add(a, uint32(Q+dF)))
	az = i + bH<<3
	fl = *(*int32)(unsafe.Add(a, uint32(az+dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if dG == dH {
		goto X
	}
	aA = base.B2i32(uint32(dG) < uint32(dH))
Y:
	if aA != 0 {
		goto Z
	}
	dI = Q
aa:
	dJ = 4
	fm = *(*int32)(unsafe.Add(a, uint32(ay+dJ)))
	fn = *(*int32)(unsafe.Add(a, uint32(P+dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	dL = *(*int32)(unsafe.Add(a, uint32(P)))
	if dK == dL {
		goto ab
	}
	aB = base.B2i32(uint32(dK) < uint32(dL))
ac:
	if aB != 0 {
		goto ad
	}
	R = dI
ae:
	fo = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aB != 0 {
		goto af
	}
	dM = P
ag:
	if aA != 0 {
		goto ah
	}
	S = dM
ai:
	fp = *(*int32)(unsafe.Add(a, uint32(S+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	dO = *(*int32)(unsafe.Add(a, uint32(S)))
	aC = l2 + dy
	if aA != 0 {
		goto aj
	}
	dP = az
ak:
	fZ = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = fZ
	if aB != 0 {
		goto al
	}
	dQ = ay
am:
	f0 = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = f0
	if dN == dO {
		goto an
	}
	bI = base.B2i32(uint32(dN) < uint32(dO))
ao:
	if bI != 0 {
		goto ap
	}
	dR = S
aq:
	f1 = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = f1
	if bI != 0 {
		goto ar
	}
	dS = R
as:
	f2 = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = f2
	r = 4
c:
	dX = l - q
	if uint32(q) <= uint32(r) {
		goto at
	}
	bJ = r
	bK = r << 3
au:
	dY = bJ << 3
	bL = l2 + dY
	aM = *(*int64)(unsafe.Add(a, uint32(e+dY)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = aM
	fq = *(*int32)(unsafe.Add(a, uint32(bL+-4)))
	dZ = base.I32_wrap_i64(int64(uint64(aM) >> 32))
	d0 = *(*int32)(unsafe.Add(a, uint32(bL+-8)))
	aD = base.I32_wrap_i64(aM)
	if d0 == aD {
		goto av
	}
	d1 = base.B2i32(uint32(aD) < uint32(d0))
aw:
	if d1 != 1 {
		goto ax
	}
	aE = bK
ay:
	aF = l2 + aE
	f5 = *(*int64)(unsafe.Add(a, uint32(aF+-8)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = f5
	if aE != 8 {
		goto az
	}
	d5 = l2
aA:
	*(*int64)(unsafe.Add(a, uint32(d5))) = aM
ax:
	d6 = bJ + 1
	if d6 != q {
		bJ = d6
		bK = bK + 8
		goto au
	}
at:
	d7 = q << 3
	T = l2 + d7
	if uint32(dX) <= uint32(r) {
		goto aB
	}
	bM = r << 3
	bN = r
	bO = 8
	bP = T
aC:
	d8 = bN << 3
	bQ = T + d8
	aN = *(*int64)(unsafe.Add(a, uint32(e+d7+d8)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = aN
	fs = *(*int32)(unsafe.Add(a, uint32(bQ+-4)))
	d9 = base.I32_wrap_i64(int64(uint64(aN) >> 32))
	ea = *(*int32)(unsafe.Add(a, uint32(bQ+-8)))
	aG = base.I32_wrap_i64(aN)
	if ea == aG {
		goto aD
	}
	eb = base.B2i32(uint32(aG) < uint32(ea))
aE:
	if eb != 1 {
		goto aF
	}
	bR = bO
	bS = bP
aG:
	aH = bS + bM
	f6 = *(*int64)(unsafe.Add(a, uint32(aH+-8)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = f6
	if bM != bR {
		goto aH
	}
	ef = T
aI:
	*(*int64)(unsafe.Add(a, uint32(ef))) = aN
aF:
	eg = bN + 1
	if eg != dX {
		bN = eg
		bO = bO + -8
		bP = bP + 8
		goto aC
	}
aB:
	eh = -8
	ei = l<<3 + eh
	U = l2
	bT = e
	bU = e + ei
	V = T + eh
	W = l2 + ei
	X = T
	ej = q
aJ:
	ek = 4
	fu = *(*int32)(unsafe.Add(a, uint32(X+ek)))
	fv = *(*int32)(unsafe.Add(a, uint32(U+ek)))
	el = *(*int32)(unsafe.Add(a, uint32(X)))
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if el == em {
		goto aK
	}
	aI = base.B2i32(uint32(el) < uint32(em))
aL:
	if aI != 0 {
		goto aM
	}
	en = U
aN:
	f7 = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = f7
	eo = 4
	fw = *(*int32)(unsafe.Add(a, uint32(W+eo)))
	fx = *(*int32)(unsafe.Add(a, uint32(V+eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(W)))
	eq = *(*int32)(unsafe.Add(a, uint32(V)))
	if ep == eq {
		goto aO
	}
	bV = base.B2i32(uint32(ep) < uint32(eq))
aP:
	if bV != 0 {
		goto aQ
	}
	er = W
aR:
	f8 = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = f8
	bW = 3
	es = bV << (uint(bW) % 32)
	et = V - es
	aJ = X + aI<<(uint(bW)%32)
	eu = es + W
	ev = -8
	v = U + (aI^1)<<(uint(bW)%32)
	ew = bT + 8
	ex = ej + -1
	if ex != 0 {
		U = v
		bT = ew
		bU = bU + ev
		V = et
		W = eu + ev
		X = aJ
		ej = ex
		goto aJ
	}
	aK = et + 8
	if l&1 == 0 {
		eA = v
		eB = aJ
		goto aS
	}
	fy = base.B2i32(uint32(v) < uint32(aK))
	if uint32(v) < uint32(aK) {
		goto aT
	}
	ey = aJ
aU:
	f9 = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(ew))) = f9
	ez = 3
	eA = v + fy<<(uint(ez)%32)
	eB = aJ + base.B2i32(uint32(aK) <= uint32(v))<<(uint(ez)%32)
aS:
	if eA != aK {
		goto aV
	}
	if eB == eu+0 {
		goto a
	}
aV:
	eC = m.G1
	Fn217(m, eC+83910, 153, eC+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = y + 16
	return
i:
	Y = l2 + -8
	d = l0
	b = l1
	Z = l4
	aa = l5
d:
	if Z != 0 {
		goto aW
	}
	Fn3687(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dd = m.G1
	e4 = m.G0
	p = e4 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dd + 210882
	e5 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(e5)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dd + 534332
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2771(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	eV = m.G1
	at = eV + 534348
	eW = m.G0
	c = eW - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aZ
	}
	if uint32(b) < uint32(b) {
		goto a0
	}
	eX = m.G2
	aL = base.I64_extend_i32_u(eX+32) << 32
	if uint32(h) <= uint32(b) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL | base.I64_extend_i32_u(c+8)
	eY = m.G1
	Fn217(m, eY+1206, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ab = int32(uint32(b) >> 3)
	s = d + ab*56
	t = d + ab<<5
	if uint32(b) < 64 {
		goto a2
	}
	if uint32(ab) < 8 {
		ac = d
		ad = t
		ae = s
		goto a3
	}
	z = int32(uint32(ab) >> 3)
	aO = z << 5
	aP = z * 56
	eG = Fn3689(m, d, d+aO, d+aP, z)
	a = m.M
	eH = Fn3689(m, t, t+aO, t+aP, z)
	a = m.M
	eI = Fn3689(m, s, s+aO, s+aP, z)
	a = m.M
	ac = eG
	ad = eH
	ae = eI
a3:
	bX = 4
	bY = *(*int32)(unsafe.Add(a, uint32(ac+bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ad+bX)))
	af = *(*int32)(unsafe.Add(a, uint32(ac)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	if af == ag {
		goto a4
	}
	aQ = base.B2i32(uint32(af) < uint32(ag))
a5:
	b0 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == ah {
		goto a6
	}
	b1 = base.B2i32(uint32(af) < uint32(ah))
a7:
	if aQ != b1 {
		b4 = ac
		goto a8
	}
	if ag == ah {
		goto a9
	}
	b2 = base.B2i32(uint32(ag) < uint32(ah))
ba:
	if aQ^b2 != 0 {
		goto bb
	}
	b3 = ad
bc:
	b4 = b3
a8:
	n = b4
f:
	aS = Z + -1
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	cc = int32(uint32(n-d) >> 3)
	if aa == 0 {
		goto bd
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cd == f {
		goto be
	}
	ce = base.B2i32(uint32(cd) < uint32(f))
bf:
	if ce != 1 {
		goto g
	}
bd:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aT = b << 3
	al = l2 + aT
	aU = 0
	aV = al
	am = d
	A = cc
bg:
	cf = A + -3
	if uint32(A) < uint32(cf) {
		goto bh
	}
	cg = cf
bi:
	ch = d + cg<<3
	if uint32(ch) <= uint32(am) {
		a3 = aU
		a4 = aV
		an = am
		goto bj
	}
	aW = aU
	B = aV
	j = am
bk:
	eK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if ci == f {
		goto bl
	}
	aX = base.B2i32(uint32(ci) < uint32(f))
bm:
	if aX != 0 {
		goto bn
	}
	cj = B + -8
bo:
	fz = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(cj+aW<<3))) = fz
	eL = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ck = j + 8
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl == f {
		goto bp
	}
	aY = base.B2i32(uint32(cl) < uint32(f))
bq:
	if aY != 0 {
		goto br
	}
	cm = B + -16
bs:
	cn = aW + aX
	fA = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(cm+cn<<3))) = fA
	eM = *(*int32)(unsafe.Add(a, uint32(j+20)))
	co = j + 16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp == f {
		goto bt
	}
	aZ = base.B2i32(uint32(cp) < uint32(f))
bu:
	if aZ != 0 {
		goto bv
	}
	cq = B + -24
bw:
	cr = cn + aY
	fB = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(cq+cr<<3))) = fB
	a0 = B + -32
	eN = *(*int32)(unsafe.Add(a, uint32(j+28)))
	cs = j + 24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == f {
		goto bx
	}
	a1 = base.B2i32(uint32(ct) < uint32(f))
by:
	if a1 != 0 {
		goto bz
	}
	cu = a0
bA:
	cv = cr + aZ
	fC = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = fC
	cw = cv + a1
	a2 = j + 32
	if uint32(a2) < uint32(ch) {
		aW = cw
		B = a0
		j = a2
		goto bk
	}
	a3 = cw
	a4 = a0
	an = a2
bj:
	cx = d + A<<3
	if uint32(cx) <= uint32(an) {
		g = a3
		cC = a4
		a9 = an
		goto bB
	}
	a5 = a3
	cy = a4
	C = an
bC:
	a6 = cy + -8
	eO = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if cz == f {
		goto bD
	}
	a7 = base.B2i32(uint32(cz) < uint32(f))
bE:
	if a7 != 0 {
		goto bF
	}
	cA = a6
bG:
	fD = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(cA+a5<<3))) = fD
	cB = a5 + a7
	a8 = C + 8
	if uint32(a8) < uint32(cx) {
		a5 = cB
		cy = a6
		C = a8
		goto bC
	}
	g = cB
	cC = a6
	a9 = a8
bB:
	if A == b {
		goto bH
	}
	cD = cC + -8
	fE = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(cD+g<<3))) = fE
	aU = g
	aV = cD
	am = a9 + 8
	A = b
	goto bg
a2:
	b5 = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(d+b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(t+b5)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if ai == aj {
		goto bI
	}
	aR = base.B2i32(uint32(ai) < uint32(aj))
bJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai == ak {
		goto bK
	}
	b9 = base.B2i32(uint32(ai) < uint32(ak))
bL:
	if aR != b9 {
		n = d
		goto f
	}
	if aj == ak {
		goto bM
	}
	ca = base.B2i32(uint32(aj) < uint32(ak))
bN:
	if aR^ca != 0 {
		goto bO
	}
	cb = t
bP:
	n = cb
	goto f
a4:
	aQ = base.B2i32(uint32(bY) < uint32(bZ))
	goto a5
a6:
	b1 = base.B2i32(uint32(bY) < uint32(b0))
	goto a7
a9:
	b2 = base.B2i32(uint32(bZ) < uint32(b0))
	goto ba
bb:
	b3 = ae
	goto bc
bI:
	aR = base.B2i32(uint32(b6) < uint32(b7))
	goto bJ
bK:
	b9 = base.B2i32(uint32(b6) < uint32(b8))
	goto bL
bM:
	ca = base.B2i32(uint32(b7) < uint32(b8))
	goto bN
bO:
	cb = s
	goto bP
g:
	if uint32(l3) < uint32(b) {
		goto e
	}
	bg = b << 3
	ao = l2 + bg
	bh = ao
	ap = d
	bi = 0
	F = cc
bQ:
	cJ = F + -3
	if uint32(F) < uint32(cJ) {
		goto bR
	}
	cK = cJ
bS:
	cL = d + cK<<3
	if uint32(cL) <= uint32(ap) {
		bq = bh
		ar = ap
		br = bi
		goto bT
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	G = bh
	k = ap
	bj = bi
bU:
	eP = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == cM {
		goto bV
	}
	bk = base.B2i32(uint32(cM) <= uint32(o))
bW:
	if bk != 0 {
		goto bX
	}
	cN = G + -8
bY:
	fK = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(cN+bj<<3))) = fK
	eQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cO = k + 8
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if o == cP {
		goto bZ
	}
	bl = base.B2i32(uint32(cP) <= uint32(o))
b0:
	if bl != 0 {
		goto b1
	}
	cQ = G + -16
b2:
	cR = bj + bk
	fL = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(cQ+cR<<3))) = fL
	eR = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cS = k + 16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if o == cT {
		goto b3
	}
	bm = base.B2i32(uint32(cT) <= uint32(o))
b4:
	if bm != 0 {
		goto b5
	}
	cU = G + -24
b6:
	cV = cR + bl
	fM = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(cU+cV<<3))) = fM
	bn = G + -32
	eS = *(*int32)(unsafe.Add(a, uint32(k+28)))
	cW = k + 24
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if o == cX {
		goto b7
	}
	bo = base.B2i32(uint32(cX) <= uint32(o))
b8:
	if bo != 0 {
		goto b9
	}
	cY = bn
ca:
	cZ = cV + bm
	fN = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(cY+cZ<<3))) = fN
	c0 = cZ + bo
	bp = k + 32
	if uint32(bp) < uint32(cL) {
		G = bn
		k = bp
		bj = c0
		goto bU
	}
	bq = bn
	ar = bp
	br = c0
bT:
	c1 = d + F<<3
	if uint32(c1) <= uint32(ar) {
		c7 = bq
		bw = ar
		h = br
		goto cb
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	c3 = bq
	H = ar
	bs = br
cc:
	bt = c3 + -8
	eU = *(*int32)(unsafe.Add(a, uint32(H+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if c2 == c4 {
		goto cd
	}
	bu = base.B2i32(uint32(c4) <= uint32(c2))
ce:
	if bu != 0 {
		goto cf
	}
	c5 = bt
cg:
	fO = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c5+bs<<3))) = fO
	c6 = bs + bu
	bv = H + 8
	if uint32(bv) < uint32(c1) {
		c3 = bt
		H = bv
		bs = c6
		goto cc
	}
	c7 = bt
	bw = bv
	h = c6
cb:
	if F == b {
		goto ch
	}
	fP = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fP
	bh = c7 + -8
	ap = bw + 8
	bi = h + 1
	F = b
	goto bQ
be:
	ce = base.B2i32(uint32(eJ) < uint32(u))
	goto bf
bH:
	D = g << 3
	if D == 0 {
		goto ci
	}
	base.MemoryCopy(m, d, l2, D)
ci:
	ba = b - g
	if b == g {
		goto h
	}
	cE = ba & 3
	if 4294967292 < uint32(g-b) {
		cF = 0
		goto cj
	}
	w = d + D
	E = 0
	bb = Y + aT
ck:
	fF = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(w))) = fF
	bc = 3
	fG = *(*int64)(unsafe.Add(a, uint32(al+(E^536870910)<<(uint(bc)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(al+(E^536870909)<<(uint(bc)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(al+(E^536870908)<<(uint(bc)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = fI
	bd = E + 4
	if ba&-4 != bd {
		w = w + 32
		E = bd
		bb = bb + -32
		goto ck
	}
	if cE == 0 {
		goto h
	}
	cF = bd
cj:
	cG = cF << 3
	cH = cE
	be = Y + (aT - cG)
	bf = d + cG + D
cl:
	fJ = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = fJ
	cI = cH + -1
	if cI != 0 {
		cH = cI
		be = be + -8
		bf = bf + 8
		goto cl
	}
h:
	if g == 0 {
		goto g
	}
	if uint32(b) < uint32(g) {
		goto aX
	}
	Fn3688(m, d+D, ba, l2, l3, aS, y+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		Z = aS
		goto d
	}
	e = d
	l = g
	goto b
bh:
	cg = 0
	goto bi
bl:
	aX = base.B2i32(uint32(eK) < uint32(u))
	goto bm
bn:
	cj = l2
	goto bo
bp:
	aY = base.B2i32(uint32(eL) < uint32(u))
	goto bq
br:
	cm = l2
	goto bs
bt:
	aZ = base.B2i32(uint32(eM) < uint32(u))
	goto bu
bv:
	cq = l2
	goto bw
bx:
	a1 = base.B2i32(uint32(eN) < uint32(u))
	goto by
bz:
	cu = l2
	goto bA
bD:
	a7 = base.B2i32(uint32(eO) < uint32(u))
	goto bE
bF:
	cA = l2
	goto bG
ch:
	as = h << 3
	if as == 0 {
		goto cm
	}
	base.MemoryCopy(m, d, l2, as)
cm:
	if b == h {
		goto a
	}
	I = b - h
	c8 = I & 3
	bx = d + as
	if 4294967292 < uint32(h-b) {
		c9 = 0
		goto cn
	}
	x = bx
	J = 0
	by = Y + bg
co:
	fQ = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fQ
	bz = 3
	fR = *(*int64)(unsafe.Add(a, uint32(ao+(J^536870910)<<(uint(bz)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(ao+(J^536870909)<<(uint(bz)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(ao+(J^536870908)<<(uint(bz)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fT
	bA = J + 4
	if I&-4 != bA {
		x = x + 32
		J = bA
		by = by + -32
		goto co
	}
	if c8 == 0 {
		goto cp
	}
	c9 = bA
cn:
	da = c9 << 3
	db = c8
	bB = Y - da + bg
	bC = d + da + as
cq:
	fU = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = fU
	dc = db + -1
	if dc != 0 {
		db = dc
		bB = bB + -8
		bC = bC + 8
		goto cq
	}
cp:
	if uint32(b) < uint32(h) {
		goto aY
	}
	if uint32(I) < 33 {
		e = bx
		l = I
		goto b
	}
	d = bx
	b = I
	Z = aS
	aa = 0
	goto d
bR:
	cK = 0
	goto bS
bV:
	bk = base.B2i32(uint32(eP) <= uint32(aq))
	goto bW
bX:
	cN = l2
	goto bY
bZ:
	bl = base.B2i32(uint32(eQ) <= uint32(aq))
	goto b0
b1:
	cQ = l2
	goto b2
b3:
	bm = base.B2i32(uint32(eR) <= uint32(aq))
	goto b4
b5:
	cU = l2
	goto b6
b7:
	bo = base.B2i32(uint32(eS) <= uint32(aq))
	goto b8
b9:
	cY = l2
	goto ca
cd:
	bu = base.B2i32(uint32(eU) <= uint32(eT))
	goto ce
cf:
	c5 = l2
	goto cg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL | base.I64_extend_i32_u(c+8)
	e3 = m.G1
	Fn217(m, e3+1881, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e1 = m.G2
	eE = base.I64_extend_i32_u(e1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eE | base.I64_extend_i32_u(c+8)
	e2 = m.G1
	Fn217(m, e2+1881, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eZ = m.G2
	eD = base.I64_extend_i32_u(eZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eD | base.I64_extend_i32_u(c+8)
	e0 = m.G1
	Fn217(m, e0+1824, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dU = 3
	dV = l2 + l<<(uint(dU)%32)
	Fn3690(m, e, l2, dV)
	a = m.M
	dW = q << (uint(dU) % 32)
	Fn3690(m, e+dW, l2+dW, dV+64)
	a = m.M
	r = 8
	goto c
k:
	f3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f3
	dT = q << 3
	f4 = *(*int64)(unsafe.Add(a, uint32(e+dT)))
	*(*int64)(unsafe.Add(a, uint32(l2+dT))) = f4
	r = 1
	goto c
l:
	bD = base.B2i32(uint32(e6) < uint32(e7))
	goto m
n:
	dg = 16
	goto o
p:
	bE = base.B2i32(uint32(e8) < uint32(e9))
	goto q
r:
	dj = 24
	goto s
t:
	aw = base.B2i32(uint32(fa) < uint32(fb))
	goto u
v:
	dn = K
	goto w
x:
	ax = base.B2i32(uint32(fc) < uint32(fd))
	goto y
z:
	N = au
	goto A
B:
	dr = L
	goto C
D:
	O = av
	goto E
F:
	du = L
	goto G
H:
	dv = K
	goto I
J:
	bF = base.B2i32(uint32(fe) < uint32(ff))
	goto K
L:
	dw = N
	goto M
N:
	dx = O
	goto O
P:
	bG = base.B2i32(uint32(fg) < uint32(fh))
	goto Q
R:
	dB = 16
	goto S
T:
	bH = base.B2i32(uint32(fi) < uint32(fj))
	goto U
V:
	dE = 24
	goto W
X:
	aA = base.B2i32(uint32(fk) < uint32(fl))
	goto Y
Z:
	dI = P
	goto aa
ab:
	aB = base.B2i32(uint32(fm) < uint32(fn))
	goto ac
ad:
	R = ay
	goto ae
af:
	dM = Q
	goto ag
ah:
	S = az
	goto ai
aj:
	dP = Q
	goto ak
al:
	dQ = P
	goto am
an:
	bI = base.B2i32(uint32(fo) < uint32(fp))
	goto ao
ap:
	dR = R
	goto aq
ar:
	dS = S
	goto as
av:
	d1 = base.B2i32(uint32(dZ) < uint32(fq))
	goto aw
cr:
	d5 = l2 + d2
	goto aA
az:
	d2 = aE + -8
	fr = *(*int32)(unsafe.Add(a, uint32(aF+-12)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aF+-16)))
	if d3 == aD {
		goto cs
	}
	d4 = base.B2i32(uint32(aD) < uint32(d3))
ct:
	if d4 != 0 {
		aE = d2
		goto ay
	}
	goto cr
cs:
	d4 = base.B2i32(uint32(dZ) < uint32(fr))
	goto ct
aD:
	eb = base.B2i32(uint32(d9) < uint32(fs))
	goto aE
cu:
	ef = ec + bM
	goto aI
aH:
	ec = bS + -8
	ft = *(*int32)(unsafe.Add(a, uint32(aH+-12)))
	ed = *(*int32)(unsafe.Add(a, uint32(aH+-16)))
	if ed == aG {
		goto cv
	}
	ee = base.B2i32(uint32(aG) < uint32(ed))
cw:
	if ee != 0 {
		bR = bR + 8
		bS = ec
		goto aG
	}
	goto cu
cv:
	ee = base.B2i32(uint32(d9) < uint32(ft))
	goto cw
aK:
	aI = base.B2i32(uint32(fu) < uint32(fv))
	goto aL
aM:
	en = X
	goto aN
aO:
	bV = base.B2i32(uint32(fw) < uint32(fx))
	goto aP
aQ:
	er = V
	goto aR
aT:
	ey = v
	goto aU
}
