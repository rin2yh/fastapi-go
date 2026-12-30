//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p88"
	"unsafe"
)

func Fn266(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, c, D, d, E, F, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	j = m.G5
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	D = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d {
		goto c
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	return c
b:
	g = m.G1
	Fn269(m, g+80803, 945, g+2151)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, v, cG, ae, af, aG, ag, cH, cI, aH, cJ, aI, cK, aJ, ah int32
	var aK, cL, aL, cM, aM, ai, aN, cN, aO, cO, aP, aj, aQ, cP, aR, cQ int32
	var aS, ak, aT, cR, aU, cS, aV, al, aW, cT, aX, cU, aY, am, aZ, cV int32
	var a0, cW, a1, an, cX, F, cY, cZ, c0, G, a2, a3, ao, a4, c1, H int32
	var c2, a5, c3, c4, c5, a6, c6, c7, c8, a7, c9, da, db, n, dc, a8 int32
	var dd, a9, de, w, ap, h, c, aq, ar, as, at, au, f, ba, df, I int32
	var dg, dh, di, J, bb, bc, K, bd, be, L, bf, bg, N, bh, bi, O int32
	var bj, bk, P, bl, bm, Q, bn, bo, bp, bq, dj, av, dk, x, br, bs int32
	var dl, dm, dn, aw, k, do, bt, dp, bu, dq, dr, d, bv, bw, bx, ds int32
	var by, dt, bz, du, dv, g, dw, bA, dx, bB, dy, dz, e, bC, bD, ax int32
	var dA, bE, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, R, bF, bG int32
	var dM, dN, y, ay, bH, bI, dO, dP, az, aA, bJ, bK, bL, bM, o, z int32
	var bN, bO, dQ, dR, bP, S, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, l, aB, b1, aC, dS, dT, A, b2, dU, b3, dV, dW, B, b4, b5 int32
	var aD, b6, b7, b8, b9, dX, ca, cb, cc, cd, ce, cf, aE, aF, p, q int32
	var r, T, cg, ch, s, t, C, u, ci, cj, ck, cl, i, j, cm, D int32
	var U, cn, co, V, cp, cq, W, cr, cs, X, ct, cu, Y, cv, cw, Z int32
	var cx, cy, aa, cz, cA, ab, cB, cC, ac, cD, cE, E int32
	var ad, dY, dZ, d0, d1 int64
	_, _ = c0, di
	cF = m.G0
	b = cF - 160
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	v = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	dY = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto f
	}
	if ae == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 10330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 104833
	dg = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, I+104287, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bp = m.G1
	Fn269(m, bp+10271, 450, bp+2151)
	a = m.M
	E = 0
d:
	m.G0 = b + 160
	return E
B:
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab == 0 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ac == 0 {
		E = D
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cD {
		E = D
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE
	if cE != 0 {
		E = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	E = D
	goto d
a:
	cm = m.G1
	Fn269(m, cm+10271, j, cm+2151)
	a = m.M
	D = 0
	U = i
	goto B
D:
	i = l
	j = 473
	goto a
u:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if s == 0 {
		i = t
		j = u
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		i = t
		j = u
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		i = t
		j = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	j = u
	goto a
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if q == 0 {
		i = p
		j = r
		goto a
	}
	s = 0
	t = p
	C = q
	u = r
	goto u
e:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		aC = aB
		goto W
	}
	b1 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	aC = b1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	dS = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dT = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	if A == 0 {
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		b3 = A
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b2 + 1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b3 = dU
Y:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[11])))
	B = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto F
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	if B == b8 {
		goto D
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	dX = m.G11
	ca = Fn255(m, dX, b+68, -2147483647, b9)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if ca == 0 {
		goto Z
	}
	D = ca
	U = l
	goto B
aa:
	bq = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[12])))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[13])))
	dk = *(*int32)(unsafe.Add(a, uint32(av)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dj, av, dk)
	a = m.M
	if x == 0 {
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = br + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	k = x
ad:
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[14])))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bu == 0 {
		goto ae
	}
	dq = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, k, bt)
	a = m.M
	d = dq
af:
	bv = 466
	if d != 0 {
		goto ag
	}
	p = c
	q = 0
	r = bv
	goto b
w:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ah:
	df = m.G5
	if h != df {
		goto aa
	}
	l = c
	goto e
z:
	if l2 != 1 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	c1 = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(c1)))
	if H < 1073741824 {
		goto aj
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
I:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < a6 {
		goto ak
	}
	c6 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c6))) = a6 + 1
ak:
	c7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c7
	c8 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < a7 {
		goto al
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = a7 + 1
al:
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	db = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	if n < 1073741824 {
		goto am
	}
	dc = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
an:
	dd = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
J:
	w = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	ap = m.G5
	h = ap
	c = w
	aq = ap
	ar = ap
	as = w
	at = w
	au = w
	goto w
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
A:
	ag = 0
	cH = m.G1
	cI = Fn401(m, l3, l1+l2<<2, b+64, ag, b+112, l2, ae, cH+10330, ag)
	a = m.M
	if cI < ag {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH != 0 {
		ah = aH
		goto ao
	}
	cJ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aI {
		goto ap
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI + 1
ap:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	ah = aJ
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK != 0 {
		ai = aK
		goto aq
	}
	cL = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aL {
		goto ar
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aL + 1
ar:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	ai = aM
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN != 0 {
		aj = aN
		goto as
	}
	cN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aO {
		goto at
	}
	cO = m.G10
	*(*int32)(unsafe.Add(a, uint32(cO))) = aO + 1
at:
	aP = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	aj = aP
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aQ != 0 {
		ak = aQ
		goto au
	}
	cP = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aR {
		goto av
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aR + 1
av:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	ak = aS
au:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aT != 0 {
		al = aT
		goto aw
	}
	cR = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aU {
		goto ax
	}
	cS = m.G10
	*(*int32)(unsafe.Add(a, uint32(cS))) = aU + 1
ax:
	aV = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	al = aV
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW != 0 {
		am = aW
		goto ay
	}
	cT = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aX {
		goto az
	}
	cU = m.G10
	*(*int32)(unsafe.Add(a, uint32(cU))) = aX + 1
az:
	aY = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	am = aY
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ != 0 {
		an = aZ
		goto aA
	}
	cV = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a0 {
		goto aB
	}
	cW = m.G10
	*(*int32)(unsafe.Add(a, uint32(cW))) = a0 + 1
aB:
	a1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	an = a1
aA:
	if l2 != 0 {
		h = ak
		c = al
		aq = ah
		ar = ai
		as = aj
		at = am
		au = an
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cX != 0 {
		h = ak
		c = al
		aq = ah
		ar = ai
		as = aj
		at = am
		au = an
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 10330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104833
	cY = m.G12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, F+104287, b+32)
	a = m.M
	goto f
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto A
aj:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if H == 1073741823 {
		goto I
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = H + 2
	goto I
aD:
	a9 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a9))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if 1073741821 < n {
		goto J
	}
	de = m.G10
	*(*int32)(unsafe.Add(a, uint32(de))) = n + 3
	goto J
am:
	a8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a8))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if n != 1073741823 {
		goto aD
	}
	goto an
ab:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto K
	}
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bs, dm)
	a = m.M
	if dn != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	i = c
	j = 466
	goto a
K:
	aw = Fn272(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	if aw != 0 {
		k = aw
		goto ad
	}
	i = c
	j = 466
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ae:
	dr = m.Env.PyObject_GetAttr(m, k, bt)
	a = m.M
	d = dr
	goto af
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[15])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == 0 {
		goto aF
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	g = du
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if g != 0 {
		goto aH
	}
	s = 0
	t = c
	C = d
	u = 467
	goto u
aF:
	dv = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	g = dv
	goto aG
aH:
	dw = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[16])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bB == 0 {
		goto aI
	}
	dy = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, g, bA)
	a = m.M
	e = dy
aJ:
	if e != 0 {
		goto aK
	}
	p = c
	q = d
	r = 467
	goto b
aI:
	dz = m.Env.PyObject_GetAttr(m, g, bA)
	a = m.M
	e = dz
	goto aJ
aK:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G27
	if ax != dA {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bE + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto N
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[17])))
	y = Fn402(m, b+156, dN)
	a = m.M
	if y != 0 {
		goto aO
	}
	p = c
	q = d
	r = 467
	goto b
aL:
	dB = m.G28
	if ax != dB {
		goto aP
	}
	dC = m.G28
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	dE = m.T0[dD].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	R = dE
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	if R != 0 {
		goto aN
	}
	s = e
	t = c
	C = d
	u = 467
	goto u
aP:
	dF = m.G29
	if ax == dF {
		dG = m.G29
		dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
		dI = m.T0[dH].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		R = dI
		goto O
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	dL = m.Env.PyObject_Format(m, e, dK)
	a = m.M
	R = dL
	goto O
aO:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = m.G21
	if dO == dP {
		goto aQ
	}
	o = 0
	z = d
	bN = b + 68
	bO = -2147483646
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	dQ = m.G42
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	bP = 0
	S = Fn255(m, z, bN, bO, bP)
	a = m.M
	if o == bP {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if S != 0 {
		goto aS
	}
	p = c
	q = 0
	r = bv
	goto b
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bK + 1
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	o = aA
	z = az
	bN = b + 64
	bO = 3
	goto aR
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bY + 1
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		l = h
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = h
	goto e
y:
	p = l
	q = aE
	r = aF
	goto b
X:
	if 1073741823 < aC {
		goto D
	}
	cd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	ce = 0
	cf = 473
	if cd != 0 {
		aE = ce
		aF = cf
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = ce
	aF = cf
	goto y
Z:
	aE = 0
	aF = 472
	goto y
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, aY, dc, aj, aZ, aA, a0, aB, a1, dd, de, aC, a2, aD, a3 int32
	var ak, df, dg, dh, di, dj, a4, aE, aF, a5, dk, a6, a7, aG, y, z int32
	var dl, dm, dn, do, a8, c, e, a9, dp, ba, dq, bb, dr, ds, h, aH int32
	var dt, du, dv, dw, bc, bd, be, bf, bg, bh, q, dx, bi, dy, bj, dz int32
	var dA, r, bk, bl, bm, bn, bo, bp, dB, bq, dC, br, dD, dE, n, bs int32
	var aI, dF, bt, aJ, bu, F, dG, bv, bw, bx, by, bz, bA, bB, d, dH int32
	var bC, dI, bD, dJ, dK, i, dL, dM, dN, dO, bE, bF, dP, dQ, dR, dS int32
	var dT, bG, bH, bI, bJ, dU, aK, dV, G, bK, bL, dW, dX, dY, bM, o int32
	var dZ, bN, d0, bO, d1, d2, k, bP, bQ, bR, d3, bS, d4, bT, d5, d6 int32
	var A, d7, d8, aL, aM, bU, bV, bW, bX, bY, B, H, bZ, b0, l, b1 int32
	var b2, b3, b4, b5, b6, d9, ea, eb, ec, b7, b8, b9, ca, cb, ed, ee int32
	var p, ef, cc, eg, cd, eh, ei, j, ce, cf, cg, ch, ej, ci, ek, cj int32
	var el, em, C, ck, cl, en, eo, D, cm, cn, co, cp, ep, eq, aN, aO int32
	var cq, cr, cs, ct, cu, E, al, cv, er, s, cw, I, cx, cy, cz, cA int32
	var cB, cC, aP, cD, cE, cF, cG, cH, cI, cJ, cK, cL, am, an, ao, ap int32
	var cM, J, t, K, L, cN, cO, aQ, aR, aS, aT, aU, aV, N, O, P int32
	var Q, R, S, cP, cQ, T, U, V, W, X, Y, Z, aa, ab, ac, cR int32
	var cS, ad, ae, af, ag, aq, ar, as, at, cT, cU, u, v, w, cV, cW int32
	var cX, cY, cZ, f, g, c0, es, aW, au, aX, c1, x, av, c2, c3, aw int32
	var c4, c5, ah, ax, et, eu, ev, ay, c6, c7, az, c8, c9, da, ai int32
	var ew int64
	_, _, _ = dh, dT, ev
	db = m.G0
	b = db - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aY = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	ew = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	if l3 == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto c
	}
	if aj == 0 {
		goto q
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto r
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 21920
	df = m.G12
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ak+104287, b+16)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	da = m.G1
	Fn1222(m, da+52475, 433, da+1806)
	a = m.M
	ai = 0
e:
	m.G0 = b + 96
	return ai
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 21920
	et = m.G12
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ax+104287, b+48)
	a = m.M
	goto c
aa:
	ah = y + 2
	goto b
ab:
	ah = y + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
ac:
	dp = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[21])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bb == 0 {
		goto ad
	}
	dr = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = dr
ae:
	aH = 435
	if h == 0 {
		f = e
		g = aH
		goto a
	}
	dt = m.G9
	if h == dt {
		goto s
	}
	du = m.G10
	if h == du {
		goto s
	}
	dv = m.G5
	if h != dv {
		goto af
	}
s:
	dw = m.G9
	be = base.B2i32(h == dw)
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if be == 0 {
		d = e
		goto j
	}
	bh = m.Env.PyObject_Size(m, e)
	a = m.M
	if bh == -1 {
		f = e
		g = aH
		goto a
	}
	q = m.Env.PyLong_FromSsize_t(m, bh)
	a = m.M
	if q == 0 {
		f = e
		g = aH
		goto a
	}
	dx = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[21])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bj == 0 {
		goto ah
	}
	dz = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	r = dz
ai:
	bk = 435
	if r != 0 {
		goto aj
	}
	J = 0
	t = q
	K = e
	L = bk
g:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aQ = J
	aR = K
	aS = 0
	aT = 0
	aU = L
ak:
	aV = 0
	if aQ == aV {
		T = aV
		U = aR
		V = aS
		W = aT
		X = aU
		goto k
	}
	N = aV
	O = aQ
	P = aR
	Q = aS
	R = aT
	S = aU
v:
	cP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cP {
		T = N
		U = P
		V = Q
		W = R
		X = S
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cQ
	if cQ != 0 {
		T = N
		U = P
		V = Q
		W = R
		X = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = N
	U = P
	V = Q
	W = R
	X = S
k:
	if V == 0 {
		ad = T
		ae = U
		af = W
		ag = X
		goto l
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
w:
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		ad = Y
		ae = Z
		af = ab
		ag = ac
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cS
	if cS != 0 {
		ad = Y
		ae = Z
		af = ab
		ag = ac
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ad = Y
	ae = Z
	af = ab
	ag = ac
l:
	if af == 0 {
		u = ad
		v = ae
		w = ag
		goto m
	}
	aq = ad
	ar = ae
	as = af
	at = ag
al:
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		u = aq
		v = ar
		w = at
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cU
	if cU != 0 {
		u = aq
		v = ar
		w = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	u = aq
	v = ar
	w = at
m:
	if u == 0 {
		f = v
		g = w
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		f = v
		g = w
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		f = v
		g = w
		goto a
	}
	cX = u
	cY = v
	cZ = w
am:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	f = cY
	g = cZ
a:
	c0 = m.G1
	Fn1222(m, c0+52475, g, c0+1806)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = es
	au = 0
	aX = f
an:
	if 1073741823 < aW {
		x = au
		goto n
	}
	c1 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c1
	if c1 != 0 {
		x = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	x = au
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		ai = x
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c4 {
		ai = x
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c5
	if c5 != 0 {
		ai = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = x
	goto e
x:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aG = l2
		goto ao
	}
	aE = l2
	aF = b + 72 + l2<<2
	a5 = a4
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dk == 0 {
		ah = aE
		goto b
	}
	a6 = aE + 1
	a7 = a5 + -1
	if a7 != 0 {
		aE = a6
		aF = aF + 4
		a5 = a7
		goto ap
	}
	aG = a6
ao:
	if uint32(l2+1) < 3 {
		goto f
	}
	y = aG
	z = b + 72 + aG<<2
aq:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if dl == 0 {
		ah = y
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dm != 0 {
		goto ar
	}
	ah = y + 1
	goto b
X:
	di = m.G1
	dj = Fn1434(m, l3, aZ, b+80, b+72, l2, aj, di+52982)
	a = m.M
	if dj < 0 {
		goto c
	}
	goto x
q:
	if l2 != 2 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto f
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	dd = m.G1
	de = Fn1434(m, l3, aZ, b+80, b+72, l2, aj, dd+52982)
	a = m.M
	if de < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto r
ar:
	dn = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dn == 0 {
		goto aa
	}
	do = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if do == 0 {
		goto ab
	}
	a8 = y + 4
	if a8 != 2 {
		y = a8
		z = z + 16
		goto aq
	}
	goto f
ad:
	ds = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = ds
	goto ae
af:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bc <= bd {
		be = bd
		goto ag
	}
	J = bc
	t = h
	K = e
	L = 435
	goto g
h:
	cM = 0
	N = cM
	O = am
	P = an
	Q = cM
	R = ao
	S = ap
	goto v
y:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if bG == 0 {
		goto A
	}
	bJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[23])))
	dV = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aK, dV)
	a = m.M
	if G == 0 {
		goto aw
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		o = G
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bK + 1
	o = G
B:
	dZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[24])))
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bO == 0 {
		goto ax
	}
	d1 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, o, bN)
	a = m.M
	k = d1
ay:
	if k != 0 {
		goto az
	}
	bP = 0
	Y = bP
	Z = d
	aa = o
	ab = bP
	ac = 439
	goto w
C:
	dP = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	dQ = m.G1
	dR = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, dQ+61493, b)
	a = m.M
	am = n
	an = e
	ao = 0
	ap = 436
	goto h
j:
	dH = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[25])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bD == 0 {
		goto aA
	}
	dJ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	i = dJ
aB:
	if i != 0 {
		goto aC
	}
	f = d
	g = 438
	goto a
ah:
	dA = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	r = dA
	goto ai
aj:
	bl = Fn1471(m, q, r)
	a = m.M
	if bl < 0 {
		J = r
		t = q
		K = e
		L = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if bl == 0 {
		d = e
		goto j
	}
	dB = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if br == 0 {
		goto aD
	}
	dD = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	n = dD
aE:
	if n != 0 {
		goto aF
	}
	f = e
	g = 436
	goto a
aD:
	dE = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	n = dE
	goto aE
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if aI == 0 {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if dF == 0 {
		goto C
	}
	bt = 436
	aJ = 0
	bu = m.G5
	F = m.Env.PySlice_New(m, bu, n, bu)
	a = m.M
	if F == aJ {
		am = n
		an = e
		ao = aJ
		ap = bt
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bv = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	if bv == 0 {
		am = n
		an = e
		ao = aJ
		ap = bt
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	d = bv
	goto j
aA:
	dK = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	i = dK
	goto aB
aC:
	dL = m.G9
	if i == dL {
		goto I
	}
	dM = m.G10
	if i == dM {
		goto I
	}
	dN = m.G5
	if i != dN {
		goto aG
	}
I:
	dO = m.G9
	bG = base.B2i32(i == dO)
	goto y
aG:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bE <= bF {
		bG = bF
		goto y
	}
	J = bE
	t = i
	K = d
	L = 438
	goto g
A:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if cK <= 1073741823 {
		goto aH
	}
	x = d
	goto n
aw:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto J
	}
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bL, dX)
	a = m.M
	if dY != 0 {
		goto aI
	}
	f = d
	g = 439
	goto a
J:
	bM = Fn1225(m, aK)
	a = m.M
	if bM != 0 {
		o = bM
		goto B
	}
	f = d
	g = 439
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ax:
	d2 = m.Env.PyObject_GetAttr(m, o, bN)
	a = m.M
	k = d2
	goto ay
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	d3 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[25])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bT == 0 {
		goto aJ
	}
	d5 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	A = d5
aK:
	if A != 0 {
		goto aL
	}
	aq = 0
	ar = d
	as = k
	at = 439
	goto al
aJ:
	d6 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	A = d6
	goto aK
aL:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d8 = m.G21
	if d7 == d8 {
		goto aM
	}
	bY = b + 84
	B = 0
	H = k
	bZ = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	b0 = 0
	l = Fn1211(m, H, bY, bZ, b0)
	a = m.M
	if B == b0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if l != 0 {
		goto aO
	}
	f = d
	g = 439
	goto a
aM:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bV {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV + 1
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	bY = b + 80
	B = aM
	H = aL
	bZ = 3
	goto aN
aO:
	d9 = m.G9
	if l == d9 {
		goto O
	}
	ea = m.G10
	if l == ea {
		goto O
	}
	eb = m.G5
	if l != eb {
		goto aR
	}
O:
	ec = m.G9
	b9 = base.B2i32(l == ec)
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if b9 != 0 {
		goto A
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[26])))
	p = Fn1209(m, ee)
	a = m.M
	if p != 0 {
		goto aT
	}
	f = d
	g = 440
	goto a
aR:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if b7 <= b8 {
		b9 = b8
		goto aS
	}
	J = b7
	t = l
	K = d
	L = 439
	goto g
aT:
	ef = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[27])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if cd == 0 {
		goto aU
	}
	eh = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, p, cc)
	a = m.M
	j = eh
aV:
	if j != 0 {
		goto aW
	}
	ce = 0
	Y = ce
	Z = d
	aa = p
	ab = ce
	ac = 440
	goto w
aU:
	ei = m.Env.PyObject_GetAttr(m, p, cc)
	a = m.M
	j = ei
	goto aV
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
aX:
	ej = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[25])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cj == 0 {
		goto aY
	}
	el = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	C = el
aZ:
	ck = 440
	if C != 0 {
		goto a0
	}
	cl = 0
	N = c
	O = j
	P = d
	Q = cl
	R = cl
	S = ck
	goto v
aY:
	em = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	C = em
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	D = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	if D == 0 {
		am = j
		an = d
		ao = 0
		ap = ck
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = m.G21
	if ep == eq {
		goto a1
	}
	cu = b + 84
	E = j
	al = 0
	cv = -2147483648
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	er = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[29])))
	if s == 0 {
		cD = E
		cE = D
		cF = al
		goto a3
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cw + 1
a4:
	I = m.Env.PyObject_Vectorcall(m, E, cu, cv, s)
	a = m.M
	Fn1174(m, al)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto T
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if I != 0 {
		goto a5
	}
	aP = 0
	cD = aP
	cE = aP
	cF = aP
a3:
	aQ = cD
	aR = d
	aS = cE
	aT = cF
	aU = 440
	goto ak
a1:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cq {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cq + 1
a6:
	cr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cr + 1
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	cu = b + 80
	E = aN
	al = aO
	cv = 1
	goto a2
a5:
	cG = 0
	Fn1263(m, I, cG, cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(cH <= 1073741823) {
		f = d
		g = 440
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	cJ = 440
	if cI != 0 {
		f = d
		g = cJ
		goto a
	}
	cX = I
	cY = d
	cZ = cJ
	goto am
aH:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	aW = cL
	au = d
	aX = d
	goto an
}
func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 29051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 21920
	dh = m.G12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+104287, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn1222(m, dc+29012, 545, dc+1806)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 29051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 21920
	ek = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+104287, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn1434(m, l3, a0, b+56, b+72, l2, ae, dk+29051)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn1434(m, l3, a0, b+56, b+72, l2, ae, df+29051)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn1222(m, c2+29012, f, c2+1806)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 550
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 554
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 554
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[32])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G21
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn1211(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 551
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn1225(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[33])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 553
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[33])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 553
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 556
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[34])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 556
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn1479(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[26])))
	l = Fn1209(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 554
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[35])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 554
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[33])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 554
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G21
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[36])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn1174(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 554
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn1263(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 554
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[36])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn1471(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[26])))
	n = Fn1209(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 557
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[37])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 557
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[34])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 557
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G21
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[36])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 557
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn1263(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 557
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn1174(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 557
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 28990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 21920
	dh = m.G12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+104287, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn1222(m, dc+28956, 598, dc+1806)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 28990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 21920
	ek = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+104287, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn1434(m, l3, a0, b+56, b+72, l2, ae, dk+28990)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn1434(m, l3, a0, b+56, b+72, l2, ae, df+28990)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn1222(m, c2+28956, f, c2+1806)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 603
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 607
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 607
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[38])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G21
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn1211(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 604
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn1225(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[33])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 606
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[33])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 606
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 609
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[34])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 609
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn1479(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[26])))
	l = Fn1209(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 607
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[39])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 607
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[33])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 607
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G21
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[36])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn1174(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 607
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn1263(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 607
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[36])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn1471(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[26])))
	n = Fn1209(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 610
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[40])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 610
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[34])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 610
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G21
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[36])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 610
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn1263(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 610
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn1174(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 610
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cW, b, cX, az, aA, aN, cY, aO, cZ, w, V, c0, c1, c2, W int32
	var aP, aB, X, c3, c4, e, aQ, c5, aR, c6, aS, c7, Y, c8, c9, da int32
	var aT, aU, db, x, aC, dc, y, aV, dd, de, c, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, Z, df, dg, d, a7, a8, dh, a9, di, ba int32
	var dj, dk, h, aD, l, bb, dl, dm, dn, bc, do, dp, dq, dr, bd, ds int32
	var be, aE, dt, du, bf, dv, dw, dx, dy, bg, aa, bh, bi, bj, bk, bl int32
	var bm, dz, bn, dA, bo, dB, dC, f, ab, g, bp, dD, dE, dF, dG, bq int32
	var br, dH, dI, dJ, D, bs, dK, dL, dM, dN, bt, dO, bu, aF, dP, dQ int32
	var bv, dR, dS, dT, dU, bw, ac, bx, by, bz, bA, bB, bC, dV, bD, dW int32
	var bE, dX, dY, o, ad, n, dZ, d0, d1, d2, bF, d3, d4, d5, bG, d6 int32
	var d7, d8, d9, ea, ae, bH, bI, bJ, bK, bL, bM, bN, eb, bO, ec, bP int32
	var ed, ee, z, ef, af, eg, eh, ei, A, bQ, ej, ek, ag, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, ah, el, em, en, B, b0, eo, ep, ai, b1 int32
	var b2, b3, b4, b5, aG, aH, aI, aJ, aK, aj, ak, al, am, an, b6, b7 int32
	var Q, R, S, T, b8, b9, ca, cb, cc, cd, ce, cf, eq, er, C, cg int32
	var ch, ci, cj, es, et, aL, ck, cl, ao, cm, i, j, k, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, p, q, r, s, t, u, cw, cx, cy, cz int32
	var cA, cB, cC, cD, E, F, G, H, I, ap, aq, ar, as, at, cE, cF int32
	var au, av, aw, ax, cG, J, K, cH, cI, cJ, cK, L, N, O, P, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, v, ay, cT, cU, cV, U int32
	var eu int64
	_, _ = c2, da
	aM = 0
	cW = m.G0
	b = cW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	cX = m.G1
	eu = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == aM {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 17475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 104833
	c8 = m.G12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, Y+104287, b)
	a = m.M
c:
	cV = m.G1
	Fn3622(m, cV+17468, 1020, cV+2194)
	a = m.M
	U = 0
g:
	m.G0 = b + 96
	return U
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		U = v
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		U = v
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		U = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	U = v
	goto g
i:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if L == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	if P == 0 {
		v = O
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		v = O
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		v = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	v = O
	goto e
q:
	L = cI
	N = cJ
	O = 0
	P = cK
	goto i
d:
	cH = m.G1
	Fn3622(m, cH+17468, J, cH+2194)
	a = m.M
	cI = c
	cJ = d
	cK = K
	goto q
h:
	cG = m.G1
	Fn3622(m, cG+17468, ax, cG+2194)
	a = m.M
	cI = au
	cJ = av
	cK = aw
	goto q
r:
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	au = ap
	av = aq
	aw = as
	ax = at
	goto h
f:
	if G == 0 {
		au = E
		av = F
		aw = H
		ax = I
		goto h
	}
	ap = E
	aq = F
	ar = G
	as = H
	at = I
	goto r
s:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	E = cy
	F = cA
	G = cB
	H = cC
	I = cD
	goto f
b:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cy = p
	cz = q
	cA = r
	cB = s
	cC = t
	cD = u
	goto s
t:
	cu = m.G1
	Fn3622(m, cu+17468, ct, cu+2194)
	a = m.M
	cv = 0
	L = cr
	N = cs
	O = cv
	P = cv
	goto i
V:
	cq = m.G1
	Fn3622(m, cq+17468, 1021, cq+2194)
	a = m.M
	v = X
	goto e
u:
	if x != 0 {
		goto W
	}
	aC = 0
	aj = aC
	ak = aC
	al = aC
	am = e
	an = 1023
X:
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = aj
	R = ak
	S = al
	T = an
l:
	if R == 0 {
		cr = Q
		cs = S
		ct = T
		goto t
	}
	b8 = Q
	b9 = R
	ca = S
	cb = T
Y:
	cc = 0
	p = b8
	q = b9
	r = ca
	s = cc
	t = cc
	u = cb
	goto b
Z:
	db = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	x = db
	goto u
aa:
	if w == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	X = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[42])))
	e = Fn3604(m, c4, X, X)
	a = m.M
	if e == X {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
ab:
	c5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[43])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aS == 0 {
		goto Z
	}
	c7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	x = c7
	goto u
n:
	if l2 != 1 {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	aB = W
	goto m
o:
	cY = m.G1
	aO = 0
	cZ = Fn3708(m, l3, l1+l2<<2, b+64, b+60, l2, az, cY+17475, aO)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cZ < aO {
		goto aa
	}
	if l2 != 0 {
		aB = w
		goto m
	}
	if w != 0 {
		aB = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 17475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 104833
	c0 = m.G12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, V+104287, b+32)
	a = m.M
	goto c
T:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto o
a:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if cn <= 1073741823 {
		goto ae
	}
	E = c
	F = d
	G = j
	H = 0
	I = k
	goto f
af:
	i = z
	j = d
	k = 1034
	goto a
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cf + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if C != 0 {
		goto ai
	}
	J = 1043
	K = 0
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dc = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[44])))
	if y != 0 {
		goto aj
	}
	a3 = x
	a4 = e
ak:
	a5 = 0
	aG = a5
	aH = a3
	aI = a5
	aJ = a4
	aK = 1022
al:
	if aJ == 0 {
		Q = aG
		R = aH
		S = aI
		T = aK
		goto l
	}
	aj = aG
	ak = aH
	al = aI
	am = aJ
	an = aK
	goto X
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
an:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483647), Z)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if d != 0 {
		goto ao
	}
	J = 1024
	K = Z
	goto d
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
ap:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[45])))
	c = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483647), y)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if c != 0 {
		goto am
	}
	a2 = 0
	a3 = a2
	a4 = a2
	goto ak
ao:
	dh = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[47])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if ba == 0 {
		goto aq
	}
	dj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	h = dj
ar:
	if h != 0 {
		goto as
	}
	J = 1025
	K = Z
	goto d
aq:
	dk = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	h = dk
	goto ar
as:
	aD = 1026
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		i = h
		j = 0
		k = aD
		goto a
	}
	bb = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[48])))
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[49])))
	dn = m.Env.PyDict_SetItem(m, l, dl, dm)
	a = m.M
	if dn < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	bc = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[50])))
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[51])))
	dq = m.Env.PyDict_SetItem(m, l, do, dp)
	a = m.M
	if dq < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	dr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[53])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if be == 0 {
		goto at
	}
	aE = 1025
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+11065)
	a = m.M
	if du != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, h, bd, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bf != 0 {
		aa = bf
		goto B
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	dw = m.G1
	dx = m.G19
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+43629)
	a = m.M
	i = h
	j = l
	k = aE
	goto a
B:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[47])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bo == 0 {
		goto au
	}
	dB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	f = dB
av:
	if f != 0 {
		goto aw
	}
	J = 1028
	K = 0
	goto d
at:
	bg = m.Env.PyObject_Call(m, h, bd, l)
	a = m.M
	if bg != 0 {
		aa = bg
		goto B
	}
	i = h
	j = l
	k = 1025
	goto a
au:
	dC = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	f = dC
	goto av
aw:
	ab = 1029
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		b8 = c
		b9 = f
		ca = d
		cb = ab
		goto Y
	}
	bp = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[54])))
	dF = m.G28
	dG = m.Env.PyDict_SetItem(m, g, dE, dF)
	a = m.M
	if dG < bp {
		p = c
		q = f
		r = d
		s = g
		t = bp
		u = ab
		goto b
	}
	bq = 0
	br = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[55])))
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[56])))
	dJ = m.Env.PyDict_SetItem(m, g, dH, dI)
	a = m.M
	if dJ < bq {
		p = c
		q = f
		r = d
		s = g
		t = bq
		u = ab
		goto b
	}
	D = 0
	bs = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[50])))
	dL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[57])))
	dM = m.Env.PyDict_SetItem(m, g, dK, dL)
	a = m.M
	if dM < D {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = ab
		goto b
	}
	dN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[58])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	if bu == 0 {
		goto ax
	}
	aF = 1028
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+11065)
	a = m.M
	if dQ != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, f, bt, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		ac = bv
		goto F
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	dS = m.G1
	dT = m.G19
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+43629)
	a = m.M
	p = c
	q = f
	r = d
	s = g
	t = D
	u = aF
	goto b
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	dV = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[47])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bE == 0 {
		goto ay
	}
	dX = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	o = dX
az:
	if o != 0 {
		goto aA
	}
	J = 1031
	K = 0
	goto d
ax:
	bw = m.Env.PyObject_Call(m, f, bt, g)
	a = m.M
	if bw != 0 {
		ac = bw
		goto F
	}
	p = c
	q = f
	r = d
	s = g
	t = D
	u = 1028
	goto b
ay:
	dY = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	o = dY
	goto az
aA:
	ad = 1032
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		i = o
		j = 0
		k = ad
		goto a
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[54])))
	d1 = m.G29
	d2 = m.Env.PyDict_SetItem(m, n, d0, d1)
	a = m.M
	if d2 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bF = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[55])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[56])))
	d5 = m.Env.PyDict_SetItem(m, n, d3, d4)
	a = m.M
	if d5 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bG = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[50])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
	d8 = m.Env.PyDict_SetItem(m, n, d6, d7)
	a = m.M
	if d8 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[60])))
	ae = Fn3656(m, o, ea, n)
	a = m.M
	if ae == 0 {
		i = o
		j = n
		k = 1031
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aB:
	eb = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[61])))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bP == 0 {
		goto aC
	}
	ed = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, e, bO)
	a = m.M
	z = ed
aD:
	if z != 0 {
		goto aE
	}
	ap = c
	aq = d
	ar = d
	as = 0
	at = 1036
	goto r
aC:
	ee = m.Env.PyObject_GetAttr(m, e, bO)
	a = m.M
	z = ee
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ef = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	af = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ei
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[65])))
	if A == 0 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aF:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[47])))
	ag = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483646), A)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if ag == 0 {
		cr = c
		cs = d
		ct = 1034
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	B = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[69])))
	if B == 0 {
		b5 = c
		goto aH
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
aI:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[47])))
	ai = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), B)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if ai != 0 {
		goto ag
	}
	b5 = 0
aH:
	aG = c
	aH = 0
	aI = d
	aJ = b5
	aK = 1037
	goto al
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aJ:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if aL == 0 {
		J = 1044
		K = C
		goto d
	}
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao == 0 {
		p = c
		q = aL
		r = d
		s = 0
		t = C
		u = 1044
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = C
	L = c
	N = d
	O = ao
	P = C
	goto i
ae:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	cp = 0
	if co != 0 {
		E = c
		F = d
		G = j
		H = cp
		I = k
		goto f
	}
	cy = c
	cz = i
	cA = d
	cB = j
	cC = cp
	cD = k
	goto s
}
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c1, b, c2, ar, as, a3, c3, a4, c4, x, aa, c5, c6, c7, ab int32
	var a5, at, y, c8, au, z, c9, a6, av, ac, da, db, dc, a7, a8, a9 int32
	var aw, ba, dd, A, f, g, bb, de, ax, df, H, bc, bd, dg, dh, di int32
	var be, k, dj, bf, dk, bg, dl, dm, o, ad, bh, dn, do, I, J, bi int32
	var bj, ay, az, bk, bl, r, ae, B, af, bm, p, bn, bo, bp, bq, dp int32
	var br, dq, bs, dr, ds, d, ag, bt, e, dt, aA, bu, du, K, aB, bv int32
	var aC, bw, bx, by, bz, L, bA, aD, aE, aF, dv, dw, aG, bB, dx, dy int32
	var dz, dA, aH, bC, bD, bE, bF, dB, dC, N, bG, ah, O, bH, bI, bJ int32
	var dD, bK, bL, aI, q, bM, P, s, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var aJ, Q, dE, C, t, dF, bV, dG, dH, dI, dJ, dK, aK, bW, bX, aL int32
	var dL, bY, aM, bZ, dM, dN, aN, dO, ai, b0, aj, b1, b2, dP, aO, b3 int32
	var dQ, dR, R, b4, ak, b5, b6, b7, b8, b9, ca, cb, al, cc, cd, ce int32
	var cf, cg, ch, ci, cj, c, h, ck, dS, aP, dT, S, cl, cm, dU, dV int32
	var dW, cn, l, dX, co, dY, cp, dZ, d0, D, am, cq, an, d1, d2, cr int32
	var cs, ct, cu, aQ, i, d3, aR, cv, d4, T, aS, cw, aT, cx, cy, cz int32
	var cA, U, cB, aU, aV, aW, d5, d6, aX, cC, d7, d8, d9, ea, aY, cD int32
	var cE, eb, ec, V, cF, ao, W, cG, cH, cI, ed, cJ, cK, aZ, u, cL int32
	var X, cM, cN, v, cO, cP, G, E, F, cQ, cR, cS, cT, cU, cV, w int32
	var cW, ee, a0, ap, a1, cX, n, j, aq, cY, cZ, c0, Y, Z int32
	var ef int64
	_, _ = c7, dc
	a2 = 0
	c1 = m.G0
	b = c1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	c2 = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	if l3 == a2 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto c
	}
	if ar == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 48070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 104833
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ac+104287, b)
	a = m.M
c:
	c0 = m.G1
	Fn4346(m, c0+48063, 118, c0+2225)
	a = m.M
	Y = 0
	Z = b
h:
	m.G0 = Z + 64
	return Y
G:
	bb = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[72])))
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[73])))
	df = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, de, ax, df)
	a = m.M
	if H == 0 {
		goto ae
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		k = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bc + 1
	k = H
H:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[74])))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bg == 0 {
		goto af
	}
	dl = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	o = dl
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		goto ah
	}
	if 1073741823 < ad {
		goto I
	}
	bh = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = m.G21
	if dn == do {
		goto ai
	}
	r = 0
	ae = -2147483647
	B = o
	af = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	bm = 0
	p = Fn4371(m, B, af, ae, bm)
	a = m.M
	if r == bm {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if p == 0 {
		goto a
	}
	dp = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[75])))
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bs == 0 {
		goto aj
	}
	dr = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, p, br)
	a = m.M
	d = dr
ak:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto al
	}
	if 1073741823 < ag {
		goto K
	}
	bt = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	e = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if e == 0 {
		goto f
	}
	dt = m.G5
	if e == dt {
		goto L
	}
	aA = 0
	if e == d {
		O = aA
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = m.G28
	if bu != du {
		goto am
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aB {
		goto an
	}
	L = int32(uint32(K) >> 3)
ao:
	if L == 0 {
		O = aA
		goto i
	}
	if L == 1 {
		goto ap
	}
	bA = L<<2 + 8
	aD = e + bA
	aE = L
	aF = d + bA
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	dw = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = dv - dw
	if uint32(aE) < 2 {
		N = aG
		goto M
	}
	bB = -4
	if aG == 0 {
		aD = aD + bB
		aE = aE + -1
		aF = aF + bB
		goto aq
	}
	N = aG
M:
	if N == 0 {
		O = aA
		goto i
	}
	if K&2 != 0 {
		goto ar
	}
	bG = N
as:
	ah = bG
q:
	O = base.B2i32(0 < ah)
i:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if O == 0 {
		goto at
	}
	bJ = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if bJ == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = dD
	q = bJ
au:
	if 1073741823 < aI {
		goto O
	}
	bM = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		s = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	if P == 1073741823 {
		s = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = q
j:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if g == 0 {
		c = s
		h = b
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		c = s
		h = b
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		c = s
		h = b
		goto d
	}
	cj = s
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = cj
	h = b
d:
	ck = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[72])))
	aP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[76])))
	dT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aP, dT)
	a = m.M
	if S == 0 {
		goto aw
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		l = S
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cl + 1
	l = S
P:
	dX = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[77])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if cp == 0 {
		goto ax
	}
	dZ = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, l, co)
	a = m.M
	D = dZ
ay:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if D == 0 {
		goto az
	}
	if 1073741823 < am {
		goto Q
	}
	cq = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	an = 0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[78])))
	cr = Fn4503(m, D, d2)
	a = m.M
	if an <= cr {
		goto aA
	}
	G = D
	E = an
	F = 133
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto R
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if E == 0 {
		w = F
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cS {
		w = F
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT != 0 {
		w = F
		goto b
	}
	cU = E
	cV = F
aB:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	w = cV
b:
	cW = m.G1
	Fn4346(m, cW+48063, w, cW+2225)
	a = m.M
	if c != 0 {
		goto aC
	}
	n = 0
	j = h
e:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aq == 0 {
		Y = n
		Z = j
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cY {
		Y = n
		Z = j
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cZ
	if cZ != 0 {
		Y = n
		Z = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = n
	Z = j
	goto h
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9 + 1
aE:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba + 1
aF:
	dd = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	f = aw
	g = dd
	goto G
aG:
	if x == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
u:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = c8
aH:
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if z == 0 {
		goto aI
	}
	c9 = m.G5
	if z != c9 {
		goto aD
	}
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if a6 != 0 {
		au = a6
		goto aH
	}
	av = 0
	A = av
	f = av
	g = av
	goto G
E:
	if l2 != 1 {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	at = ab
	goto u
F:
	c3 = m.G1
	a4 = 0
	c4 = Fn4490(m, l3, l1+l2<<2, b+56, b+52, l2, ar, c3+48070, a4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c4 < a4 {
		goto aG
	}
	if l2 != 0 {
		at = x
		goto u
	}
	if x != 0 {
		at = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 48070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 104833
	c5 = m.G12
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, aa+104287, b+32)
	a = m.M
	goto c
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	goto F
a:
	Q = *(*int32)(unsafe.Add(a, uint32(y)+88))
	dE = m.G55
	if Q == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dE)))
	if C != t {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	aj = Q
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	dP = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[79])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b3 {
		R = aO
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b3 + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[79])))
	R = dR
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = A
	if ak == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if g == 0 {
		c = R
		h = b
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		c = R
		h = b
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		cj = R
		goto av
	}
	c = R
	h = b
	goto d
ae:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aO
	}
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bd, dh)
	a = m.M
	if di == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	be = Fn4370(m, ax)
	a = m.M
	if be == 0 {
		goto a
	}
	k = be
	goto H
af:
	dm = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	o = dm
	goto ag
y:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto a
	}
	aJ = d
	goto y
ap:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = dB - dC
	goto M
ah:
	if 1073741823 < ad {
		goto a
	}
	bF = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto a
	}
	aJ = k
	goto y
ai:
	I = *(*int32)(unsafe.Add(a, uint32(o)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bj + 1
aQ:
	ay = 2
	az = b + 56
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		r = J
		ae = ay
		B = I
		af = az
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		r = J
		ae = ay
		B = I
		af = az
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = J
	ae = ay
	B = I
	af = az
	goto o
aj:
	ds = m.Env.PyObject_GetAttr(m, p, br)
	a = m.M
	d = ds
	goto ak
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
al:
	if 1073741823 < ag {
		goto a
	}
	bC = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC == 0 {
		aJ = p
		goto y
	}
	goto a
S:
	if aH < 0 {
		goto aR
	}
	O = aH
	goto i
L:
	dz = m.Env.PyObject_RichCompare(m, e, d, int32(4))
	a = m.M
	dA = Fn4488(m, dz)
	a = m.M
	aH = dA
	goto S
am:
	dx = m.G29
	if bu != dx {
		goto L
	}
	dy = Fn4502(m, e, d)
	a = m.M
	aH = dy
	goto S
an:
	bv = 3
	aC = K & bv
	bw = aB & bv
	if !(uint32(aC) <= uint32(bw)) {
		ah = -1
		goto q
	}
	if !(uint32(bw) <= uint32(aC)) {
		ah = 1
		goto q
	}
	bx = 3
	by = int32(uint32(K) >> (uint(bx) % 32))
	bz = (by - int32(uint32(aB)>>(uint(bx)%32))) * (1 - aC)
	if bz != 0 {
		ah = bz
		goto q
	}
	L = by
	goto ao
ar:
	bG = 0 - N
	goto as
at:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bK <= 1073741823) {
		s = d
		goto j
	}
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	aI = bL
	q = d
	goto au
k:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = A
	if al == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ci = m.G1
	Fn4346(m, ci+48063, 128, ci+2225)
	a = m.M
	n = 0
	j = b
	goto e
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if bV&67108864 == 0 {
		goto aS
	}
	dG = Fn4368(m, C, t)
	a = m.M
	aN = dG
T:
	if aN == 0 {
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+88))
	ai = dO
U:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = b0
	if ai == b0 {
		goto v
	}
	aj = ai
	goto aM
aS:
	dH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+84))
	if -1 < dI {
		goto l
	}
	if -1 < bV {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if dJ&1073741824 == 0 {
		goto l
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if dK&64 == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aK == 0 {
		goto aT
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if bW < 1 {
		goto k
	}
	bX = bW
	aL = aK + 16
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dL == t {
		ai = Q
		goto U
	}
	bY = bX + -1
	if bY == 0 {
		goto k
	}
	bX = bY
	aL = aL + 4
	goto aU
l:
	dN = m.Env.PyErr_GivenExceptionMatches(m, C, t)
	a = m.M
	aN = dN
	goto T
aT:
	aM = C
aV:
	if aM == 0 {
		goto aW
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if bZ != t {
		aM = bZ
		goto aV
	}
	ai = Q
	goto U
aW:
	dM = m.G18
	aN = base.B2i32(t == dM)
	goto T
V:
	if 1073741823 < a0 {
		n = ap
		j = h
		goto e
	}
	cX = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cX
	if cX != 0 {
		n = ap
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	n = ap
	j = h
	goto e
aw:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto W
	}
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, cm, dV)
	a = m.M
	if dW != 0 {
		goto aX
	}
	w = 133
	goto b
W:
	cn = Fn4370(m, aP)
	a = m.M
	if cn != 0 {
		l = cn
		goto P
	}
	w = 133
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
ax:
	d0 = m.Env.PyObject_GetAttr(m, l, co)
	a = m.M
	D = d0
	goto ay
m:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if cO <= 1073741823 {
		goto aY
	}
	n = v
	j = h
	goto e
g:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if W == 0 {
		goto aZ
	}
	cI = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if cI == 0 {
		G = c
		E = an
		F = aQ
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = ed
	u = cI
a0:
	if 1073741823 < aZ {
		goto Y
	}
	cL = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
	if X == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		v = u
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		v = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = u
	goto m
n:
	W = int32(uint32(ao) >> 31)
	goto g
D:
	if V == 0 {
		W = aR
		goto g
	}
	if T&2 != 0 {
		goto a1
	}
	cF = V
a2:
	ao = cF
	goto n
a3:
	eb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = eb - ec
	goto D
az:
	if am <= 1073741823 {
		goto a4
	}
	w = 133
	goto b
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	if cr == 0 {
		v = c
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
a5:
	aQ = 134
	i = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if i == 0 {
		G = c
		E = an
		F = aQ
		goto t
	}
	d3 = m.G5
	if i == d3 {
		goto aa
	}
	aR = 0
	if i == c {
		W = aR
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G28
	if cv != d4 {
		goto a6
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != aS {
		goto a7
	}
	U = int32(uint32(T) >> 3)
a8:
	if U == 0 {
		W = aR
		goto g
	}
	if U == 1 {
		goto a3
	}
	cB = U<<2 + 8
	aU = U
	aV = i + cB
	aW = c + cB
a9:
	d5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d5 - d6
	if uint32(aU) < 2 {
		V = aX
		goto D
	}
	cC = -4
	if aX == 0 {
		aU = aU + -1
		aV = aV + cC
		aW = aW + cC
		goto a9
	}
	V = aX
	goto D
ab:
	if 0 <= aY {
		W = aY
		goto g
	}
	G = c
	E = i
	F = aQ
	goto t
aa:
	d9 = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	ea = Fn4488(m, d9)
	a = m.M
	aY = ea
	goto ab
a6:
	d7 = m.G29
	if cv != d7 {
		goto aa
	}
	d8 = Fn4504(m, i, c)
	a = m.M
	aY = d8
	goto ab
a7:
	cw = 3
	aT = T & cw
	cx = aS & cw
	if !(uint32(aT) <= uint32(cx)) {
		ao = -1
		goto n
	}
	if !(uint32(cx) <= uint32(aT)) {
		ao = 1
		goto n
	}
	cy = 3
	cz = int32(uint32(T) >> (uint(cy) % 32))
	cA = (cz - int32(uint32(aS)>>(uint(cy)%32))) * (1 - aT)
	if cA != 0 {
		ao = cA
		goto n
	}
	U = cz
	goto a8
a4:
	cD = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	cE = 133
	if cD != 0 {
		w = cE
		goto b
	}
	cU = l
	cV = cE
	goto aB
a1:
	cF = 0 - V
	goto a2
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cJ <= 1073741823) {
		n = c
		j = h
		goto e
	}
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	aZ = cK
	u = c
	goto a0
aY:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	a0 = cP
	ap = v
	a1 = v
	goto V
aC:
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = ee
	ap = 0
	a1 = c
	goto V
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, c1, b, aK, ak, al, aL, am, aM, c2, aN, c3, aO, c4, aP, c5 int32
	var aQ, T, c6, an, c7, ao, aR, ap, aS, c8, aT, c9, aU, U, da, db int32
	var dc, G, c, aV, aq, aW, dd, ar, de, H, aX, aY, df, dg, dh, aZ int32
	var k, di, a0, dj, a1, dk, dl, i, a2, a3, a4, a5, dm, dn, h, a6 int32
	var as, a7, a8, a9, ba, do, dp, dq, dr, bb, bc, bd, be, bf, ds, at int32
	var dt, I, bg, bh, du, dv, dw, bi, bj, bk, bl, l, dx, bm, dy, bn int32
	var dz, dA, d, bo, bp, bq, br, bs, dB, au, dC, J, bt, bu, dD, dE int32
	var dF, bv, n, dG, bw, dH, bx, dI, dJ, j, by, bz, bA, bB, dK, dL int32
	var bC, K, bD, av, bE, bF, bG, dM, dN, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, g, bQ, dO, aw, dP, L, bR, bS, dQ, dR, dS, bT, o, dT int32
	var dU, ax, ay, bU, bV, bW, bX, q, E, bY, bZ, dV, r, b0, V, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, dW, az, dX, N, cd int32
	var ce, dY, dZ, d0, cf, p, d1, d2, aA, aB, cg, ch, ci, cj, F, s int32
	var ck, cl, d3, t, cm, W, cn, co, cp, cq, cr, cs, ct, cu, cv, aC int32
	var aD, aE, aF, X, Y, Z, aa, ab, cw, cx, O, P, Q, R, aG, cy int32
	var cz, cA, cB, u, v, w, x, y, cC, cD, z, A, B, C, cE, cF int32
	var cG, cH, cI, cJ, cK, e, f, cL, d4, ac, aH, aI, cM, D, ad, cN int32
	var cO, ae, cP, cQ, af, cR, cS, cT, ag, d5, d6, d7, ah, cU, cV, ai int32
	var cW, cX, aj, cY, cZ, c0, S int32
	var d8, d9 int64
	_, _ = dc, d7
	aJ = 0
	c1 = m.G0
	b = c1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	if l3 == aJ {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto f
	}
	if ak == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 21920
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, U+104287, b)
	a = m.M
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cZ
	if cZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	c0 = m.G1
	Fn4346(m, c0+682, 475, c0+2225)
	a = m.M
	S = 0
c:
	m.G0 = b + 96
	return S
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 21920
	d5 = m.G12
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ag+104287, b+32)
	a = m.M
	goto f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	ar = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dd, ar, de)
	a = m.M
	if H == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		k = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
	k = H
w:
	di = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[82])))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a1 == 0 {
		goto ac
	}
	dk = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, k, a0)
	a = m.M
	i = dk
ad:
	if i != 0 {
		goto ae
	}
	a2 = 0
	u = a2
	v = k
	w = a2
	x = c
	y = 487
e:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		z = u
		A = w
		B = x
		C = y
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		z = u
		A = w
		B = x
		C = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	z = u
	A = w
	B = x
	C = y
i:
	if z == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cE {
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	if cF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if A == 0 {
		e = B
		f = C
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		e = B
		f = C
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cH
	if cH != 0 {
		e = B
		f = C
		goto a
	}
	cI = A
	cJ = B
	cK = C
af:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	e = cJ
	f = cK
a:
	cL = m.G1
	Fn4346(m, cL+682, f, cL+2225)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = 0
	aH = d4
	aI = e
ag:
	if 1073741823 < aH {
		D = ac
		goto k
	}
	cM = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cM
	if cM != 0 {
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	D = ac
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		S = D
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		S = D
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		S = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	S = D
	goto c
s:
	if l2 != 2 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	c8 = m.G9
	aT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aT {
		goto aj
	}
	c9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c9))) = aT + 1
aj:
	aU = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	G = aU
	goto d
t:
	c2 = m.G1
	aN = 0
	c3 = Fn4490(m, l3, l1+l2<<2, b+80, b+64, l2, ak, c2+721, aN)
	a = m.M
	if c3 < aN {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		T = aO
		goto ak
	}
	c4 = m.G9
	aP = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aP {
		goto al
	}
	c5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c5))) = aP + 1
al:
	aQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	T = aQ
ak:
	if 1 < uint32(l2) {
		G = T
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c6 == 0 {
		cT = l2
		goto v
	}
	an = l2 + 1
	if an == 2 {
		G = T
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b+64+an<<2)))
	if c7 == 0 {
		cT = an
		goto v
	}
	G = T
	goto d
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto t
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto u
ab:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto x
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, aY, dg)
	a = m.M
	if dh != 0 {
		goto ao
	}
	e = c
	f = 487
	goto a
x:
	aZ = Fn4370(m, ar)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto w
	}
	e = c
	f = 487
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ac:
	dl = m.Env.PyObject_GetAttr(m, k, a0)
	a = m.M
	i = dl
	goto ad
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	h = m.Env.PyObject_VectorcallMethod(m, dn, b+80, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto n
	}
	as = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		a8 = as
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7
aq:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ba = 487
	if h == 0 {
		e = c
		f = ba
		goto a
	}
	do = m.G9
	if h == do {
		goto z
	}
	dp = m.G10
	if h == dp {
		goto z
	}
	dq = m.G5
	if h != dq {
		goto ar
	}
z:
	dr = m.G9
	bc = base.B2i32(h == dr)
as:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bc == 0 {
		g = c
		goto B
	}
	bf = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[72])))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[73])))
	dt = *(*int32)(unsafe.Add(a, uint32(at)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ds, at, dt)
	a = m.M
	if I == 0 {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		l = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 1
	l = I
C:
	dx = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[82])))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bn == 0 {
		goto au
	}
	dz = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, bm)
	a = m.M
	d = dz
av:
	if d != 0 {
		goto aw
	}
	bo = 0
	X = bo
	Y = bo
	Z = l
	aa = c
	ab = 488
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		O = X
		P = Y
		Q = aa
		R = ab
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		O = X
		P = Y
		Q = aa
		R = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	O = X
	P = Y
	Q = aa
	R = ab
o:
	aG = 0
	if P == aG {
		z = O
		A = aG
		B = Q
		C = R
		goto i
	}
	u = O
	v = P
	w = aG
	x = Q
	y = R
	goto e
D:
	u = d
	v = d
	w = 0
	x = c
	y = 488
	goto e
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA <= 1073741823 {
		goto az
	}
	D = g
	goto k
B:
	bQ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[72])))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	dP = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aw, dP)
	a = m.M
	if L == 0 {
		goto aA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		o = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bR + 1
	o = L
F:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dU = m.G21
	if dT == dU {
		goto aB
	}
	q = 0
	E = o
	bY = b + 80 | 4
	bZ = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	dV = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[85])))
	if r == 0 {
		b8 = q
		b9 = E
		goto aD
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b0 + 1
aE:
	V = m.Env.PyObject_Vectorcall(m, E, bY, bZ, r)
	a = m.M
	if q == 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto G
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto H
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if V != 0 {
		goto aF
	}
	b7 = 0
	b8 = b7
	b9 = b7
aD:
	aC = 0
	aD = b8
	aE = b9
	aF = 489
aG:
	if aE == 0 {
		O = aC
		P = aD
		Q = g
		R = aF
		goto o
	}
	X = aC
	Y = aD
	Z = aE
	aa = g
	ab = aF
	goto ax
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		e = c
		f = ba
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = 487
	if bk != 0 {
		e = c
		f = bl
		goto a
	}
	cI = h
	cJ = c
	cK = bl
	goto af
ar:
	bb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bb < 0 {
		goto aH
	}
	bc = bb
	goto as
at:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto I
	}
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bh, dv)
	a = m.M
	if dw != 0 {
		goto aI
	}
	e = c
	f = 488
	goto a
I:
	bi = Fn4370(m, at)
	a = m.M
	if bi != 0 {
		l = bi
		goto C
	}
	e = c
	f = 488
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
au:
	dA = m.Env.PyObject_GetAttr(m, l, bm)
	a = m.M
	d = dA
	goto av
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aJ:
	bs = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[73])))
	dC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, au, dC)
	a = m.M
	if J == 0 {
		goto aK
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		n = J
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
	n = J
K:
	dG = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[82])))
	dH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bx == 0 {
		goto aL
	}
	dI = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, n, bw)
	a = m.M
	j = dI
aM:
	by = 488
	if j != 0 {
		goto aN
	}
	u = d
	v = d
	w = n
	x = c
	y = by
	goto e
aK:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aO
	}
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bu, dE)
	a = m.M
	if dF == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bv = Fn4370(m, au)
	a = m.M
	if bv == 0 {
		goto D
	}
	n = bv
	goto K
aL:
	dJ = m.Env.PyObject_GetAttr(m, n, bw)
	a = m.M
	j = dJ
	goto aM
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bB + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bC = 0
	K = m.Env.PyObject_VectorcallMethod(m, dL, b+80, int32(-2147483646), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto q
	}
	av = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		bF = av
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE
aQ:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if K == 0 {
		u = d
		v = d
		w = bC
		x = c
		y = by
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bH = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483645), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if bH == 0 {
		e = c
		f = 488
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	g = bH
	goto B
aA:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto Q
	}
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bS, dR)
	a = m.M
	if dS != 0 {
		goto aR
	}
	e = g
	f = 489
	goto a
Q:
	bT = Fn4370(m, aw)
	a = m.M
	if bT != 0 {
		o = bT
		goto F
	}
	e = g
	f = 489
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	q = ay
	E = ax
	bY = b + 80
	bZ = 3
	goto aC
aF:
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	cc = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[72])))
	az = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[88])))
	dX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, az, dX)
	a = m.M
	if N == 0 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		p = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cd + 1
	p = N
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d2 = m.G21
	if d1 == d2 {
		goto aV
	}
	F = p
	s = 0
	ck = b + 80 | 4
	cl = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	d3 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[85])))
	if t == 0 {
		cu = F
		cv = s
		goto aX
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cm + 1
aY:
	W = m.Env.PyObject_Vectorcall(m, F, ck, cl, t)
	a = m.M
	if s == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if W != 0 {
		goto ay
	}
	ct = 0
	cu = ct
	cv = ct
aX:
	aC = cu
	aD = 0
	aE = cv
	aF = 490
	goto aG
aU:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto W
	}
	dY = m.G16
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ce, dZ)
	a = m.M
	if d0 != 0 {
		goto aZ
	}
	e = g
	f = 490
	goto a
W:
	cf = Fn4370(m, az)
	a = m.M
	if cf != 0 {
		p = cf
		goto T
	}
	e = g
	f = 490
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cg {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg + 1
a0:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	F = aA
	s = aB
	ck = b + 80
	cl = 3
	goto aW
az:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	ac = g
	aH = cB
	aI = g
	goto ag
}
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, dU, b, dV, aH, aI, bx, aJ, dW, dX, A, ab, dY, dZ, d0, ac int32
	var by, q, d1, bz, d2, bA, d3, ad, d4, d5, d6, bB, bC, d7, r, bD int32
	var bE, d8, d9, c, bF, aK, bG, bH, bI, bJ, ea, eb, bK, bL, ae, bM int32
	var ec, bN, aL, bO, bP, G, ed, ee, ef, eg, aM, bQ, bR, bS, eh, ei int32
	var ej, af, bT, aN, bU, bV, bW, aO, H, I, bX, bY, l, bZ, b0, ek int32
	var aP, B, J, b1, el, em, aQ, b2, b3, b4, b5, b6, e, g, b7, f int32
	var b8, en, b9, eo, ca, ep, eq, h, aR, ag, cb, er, es, cc, cd, ce int32
	var ah, et, cf, eu, aS, ai, aj, ak, cg, al, n, K, ch, s, i, j int32
	var ev, ew, ci, ex, aT, cj, aU, ck, cl, aV, aW, cm, cn, ey, ez, eA int32
	var aX, co, cp, cq, cr, cs, ct, eB, cu, eC, cv, eD, eE, cw, cx, cy int32
	var cz, am, cA, cB, d, an, cC, eF, eG, cD, cE, ao, cF, eH, cG, aY int32
	var cH, cI, L, eI, eJ, eK, eL, aZ, cJ, cK, eM, eN, eO, ap, cL, a0 int32
	var cM, a1, cN, cO, N, O, cP, cQ, o, cR, cS, eP, a2, C, P, cT int32
	var eQ, eR, cU, cV, cW, cX, cY, p, k, cZ, c0, c1, c2, a3, c3, t int32
	var c4, c5, eS, a4, eT, eU, c6, c7, a5, c8, a6, c9, da, db, eV, dc int32
	var dd, eW, eX, eY, aq, de, df, dg, dh, ar, as, at, au, a7, Q, a8 int32
	var a9, ba, bb, di, dj, dk, R, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, eZ, dw, dx, e0, e1, e2, av, bc, bd, aw, be, bf, bg, bh int32
	var bi, bj, bk, dy, bl, bm, ax, bn, bo, bp, bq, br, bs, dz, dA, ay int32
	var az, aA, aB, aC, aD, aE, aF, dB, dC, S, T, v, U, w, x, y int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, bt, bu, dL, dM, bv, V, W, X int32
	var Y, dN, dO, D, E, F, dP, dQ, z, u, aG, dR, dS, dT, Z, aa int32
	var e3 int64
	_, _, _, _, _, _, _, _ = d0, d6, eg, ej, eL, eO, eY, e2
	bw = 0
	dU = m.G0
	b = dU - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	dV = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e3
	if l3 == bw {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto a
	}
	if aH == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad + 42016
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 104833
	d4 = m.G12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ad+104287, b+96)
	a = m.M
a:
	dT = m.G1
	Fn5898(m, dT+41981, 358, dT+1745)
	a = m.M
	Z = 0
	aa = b
c:
	m.G0 = aa + 160
	return Z
C:
	if r == 0 {
		goto D
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bD + 1
am:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	c = m.Env.PyObject_VectorcallMethod(m, d9, b+152, int32(-2147483647), bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto i
	}
	aK = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		bH = aK
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG
an:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if c == 0 {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = m.G31
	if bJ == ea {
		goto ao
	}
	eb = m.G32
	if bJ != eb {
		goto ap
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK != 2 {
		G = bK
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bM {
		bN = bL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM + 1
	ec = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = ec
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bO <= 1073741823 {
		bV = bO
		bW = ae
		aO = aL
		goto F
	}
	H = ae
	I = aL
G:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		e = H
		g = I
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY == 0 {
		b4 = c
		b5 = H
		b6 = I
		goto H
	}
	e = H
	g = I
d:
	b7 = 0
	f = m.Env.PyList_New(m, b7)
	a = m.M
	if f != 0 {
		goto ar
	}
	b8 = m.G1
	Fn5898(m, b8+41981, 360, b8+1745)
	a = m.M
	V = b7
	W = b
	X = e
	Y = g
I:
	dN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dN {
		D = V
		E = W
		F = Y
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dO
	if dO != 0 {
		D = V
		E = W
		F = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	D = V
	E = W
	F = Y
j:
	if F == 0 {
		z = D
		u = E
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		z = D
		u = E
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		z = D
		u = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = D
	u = E
e:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+148))
	if aG == 0 {
		Z = z
		aa = u
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dR {
		Z = z
		aa = u
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dS
	if dS != 0 {
		Z = z
		aa = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Z = z
	aa = u
	goto c
as:
	d7 = m.Env.PyObject_GetAttr(m, q, bz)
	a = m.M
	r = d7
	goto C
at:
	if A == 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
k:
	d1 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[91])))
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bA == 0 {
		goto as
	}
	d3 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, q, bz)
	a = m.M
	r = d3
	goto C
A:
	if l2 != 1 {
		goto al
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	q = ac
	goto k
B:
	aJ = 0
	dW = m.G1
	dX = Fn6017(m, l3, l1+l2<<2, b+152, aJ, b+148, l2, aH, dW+42016, aJ)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dX < aJ {
		goto at
	}
	if l2 != 0 {
		q = A
		goto k
	}
	if A != 0 {
		q = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab + 42016
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab + 104833
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ab+104287, b+128)
	a = m.M
	goto a
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bx + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	goto B
J:
	dM = m.G1
	Fn5898(m, dM+41981, dL, dM+1745)
	a = m.M
	bv = 0
	if bt == bv {
		D = bv
		E = b
		F = bu
		goto j
	}
	V = bv
	W = b
	X = bt
	Y = bu
	goto I
b:
	if v == 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto l
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if w == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto o
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bt = T
	bu = S
	dL = U
	goto J
K:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		S = ay
		T = az
		v = aA
		U = aC
		w = aD
		x = aE
		y = aF
		goto b
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC
	if dC != 0 {
		S = ay
		T = az
		v = aA
		U = aC
		w = aD
		x = aE
		y = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	S = ay
	T = az
	v = aA
	U = aC
	w = aD
	x = aE
	y = aF
	goto b
L:
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	if bo == 0 {
		S = bl
		T = bm
		v = bn
		U = bp
		w = bq
		x = br
		y = bs
		goto b
	}
	ay = bl
	az = bm
	aA = bn
	aB = bo
	aC = bp
	aD = bq
	aE = br
	aF = bs
	goto K
p:
	dy = 0
	bl = be
	bm = bf
	ax = bg
	bn = bh
	bo = bi
	bp = bj
	bq = bk
	br = dy
	bs = dy
	goto L
q:
	aw = 0
	be = aw
	bf = bc
	bg = c
	bh = aw
	bi = aw
	bj = bd
	bk = aw
	goto p
N:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto O
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dv
	if dv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	eZ = Fn6026(m)
	a = m.M
	if eZ != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dt
	dw = m.G1
	if B != 0 {
		goto ax
	}
	dx = 21920
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw + dx
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, dw+45284, b+80)
	a = m.M
aw:
	av = 0
	S = av
	T = av
	v = B
	U = 359
	w = av
	x = 0
	y = av
	goto b
P:
	be = g
	bf = e
	bg = f
	bh = 0
	bi = dr
	bj = aR
	bk = ds
	goto p
Q:
	dr = 0
	ds = dq
	goto P
R:
	if R == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	bl = g
	bm = e
	ax = f
	bn = n
	bo = dk
	bp = aR
	bq = dl
	br = dm
	bs = dn
	goto L
s:
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto S
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	dk = a8
	R = a7
	dl = a9
	dm = ba
	dn = bb
	goto R
t:
	if j == 0 {
		dk = ar
		R = i
		dl = as
		dm = at
		dn = au
		goto R
	}
	a7 = i
	Q = j
	a8 = ar
	a9 = as
	ba = at
	bb = au
	goto s
T:
	ar = 0
	as = df
	at = dg
	au = dh
	goto t
f:
	de = 0
	ar = d
	as = de
	at = aq
	au = de
	goto t
U:
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto V
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	eV = Fn6026(m)
	a = m.M
	if eV != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	dc = m.G1
	if C != 0 {
		goto aA
	}
	dd = 21920
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc + dd
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dc+45284, b+32)
	a = m.M
az:
	df = C
	dg = 0
	dh = 0
	goto T
W:
	a6 = 0
	a7 = p
	Q = k
	a8 = a6
	a9 = a3
	ba = a6
	bb = a6
	goto s
D:
	c8 = m.G1
	Fn5898(m, c8+41981, 359, c8+1745)
	a = m.M
	z = 0
	u = b
	goto e
H:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	e = b5
	g = b6
	goto d
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	B = m.T0[aP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if B != 0 {
		goto aD
	}
	dt = 0
	goto N
Y:
	bc = 0
	bd = 359
	goto q
ap:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l != 0 {
		goto aC
	}
	goto Y
F:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bV + 1
	H = bW
	I = aO
	goto G
aE:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bT + 1
aF:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= bU {
		H = af
		I = aN
		goto G
	}
	bV = bU
	bW = af
	aO = aN
	goto F
E:
	if G < 3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ed = m.G1
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+104371, b+48)
	a = m.M
	goto Y
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 2 {
		goto aE
	}
	G = bP
	goto E
aG:
	aM = 0
	bQ = 359
	if G < aM {
		bc = aM
		bd = bQ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bR = m.G1
	if G == 1 {
		goto aH
	}
	bS = 21920
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR + bS
	eh = m.G22
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bR+45284, b+64)
	a = m.M
	bc = aM
	bd = bQ
	goto q
aH:
	bS = 104833
	goto aI
aD:
	J = m.T0[aP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if J == 0 {
		dt = 1
		goto N
	}
	b1 = 0
	el = m.T0[aP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	em = Fn6023(m, el, 2)
	a = m.M
	if !(b1 <= em) {
		aQ = 0
		ay = aQ
		az = aQ
		aA = B
		aB = J
		aC = 359
		aD = l
		aE = b1
		aF = aQ
		goto K
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		e = B
		g = J
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		e = B
		g = J
		goto d
	}
	b4 = l
	b5 = B
	b6 = J
	goto H
ar:
	en = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[92])))
	eo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if ca == 0 {
		goto aJ
	}
	ep = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, q, b9)
	a = m.M
	h = ep
aK:
	aR = 360
	ag = 0
	if h == ag {
		dq = ag
		goto Q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	er = m.G32
	if cb == er {
		goto aL
	}
	es = m.G31
	if cb != es {
		goto aM
	}
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc <= 1073741823 {
		goto aN
	}
	al = 0
	n = h
	K = 0
u:
	ch = 0
	s = al
	i = ch
	j = ch
v:
	if K != 0 {
		goto aO
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = m.G32
	ci = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ev != ew {
		goto aP
	}
	if ci <= s {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ex+s<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cj < 1073741824 {
		cl = cj
		aV = aT
		goto Z
	}
	aW = aT
aa:
	d = aW
	an = s + 1
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G31
	if cC == eF {
		goto aR
	}
	eG = m.G32
	if cC != eG {
		goto aS
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cD != 2 {
		L = cD
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		cG = cE
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF + 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = eH
aT:
	aY = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cH <= 1073741823 {
		a1 = aY
		cN = ao
		cO = cH
		goto ac
	}
	N = aY
	O = ao
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		p = N
		k = O
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ == 0 {
		cW = N
		cX = O
		cY = d
		goto ae
	}
	p = N
	k = O
h:
	if j == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a3 = 0
	c3 = Fn6103(m, k, e)
	a = m.M
	if c3 < a3 {
		goto W
	}
	if c3 == 0 {
		s = an
		i = p
		j = k
		goto v
	}
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t == 0 {
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c4 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	eS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eS <= a4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eT+a4<<2))) = t
	s = an
	i = p
	j = k
	goto v
aJ:
	eq = m.Env.PyObject_GetAttr(m, q, b9)
	a = m.M
	h = eq
	goto aK
af:
	if 1073741823 < aS {
		al = ai
		n = aj
		K = ak
		goto u
	}
	cg = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		al = ai
		n = aj
		K = ak
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	al = ai
	n = aj
	K = ak
	goto u
aM:
	ah = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ah != 0 {
		goto aX
	}
	dr = h
	ds = ag
	goto P
aN:
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	ce = 0
	aS = cd
	ai = ce
	aj = h
	ak = ce
	goto af
aX:
	et = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if cf == 0 {
		be = g
		bf = e
		bg = f
		bh = ah
		bi = h
		bj = aR
		bk = ag
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = eu
	ai = -1
	aj = ah
	ak = cf
	goto af
g:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto ag
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if j == 0 {
		goto y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	eB = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[92])))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if cv == 0 {
		goto aY
	}
	eD = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, q, cu, f)
	a = m.M
	cw = eD
aZ:
	cx = 0
	if cw < cx {
		dq = cx
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	am = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if am != 0 {
		goto a0
	}
	bt = e
	bu = g
	dL = 361
	goto J
aO:
	cm = m.T0[K].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cm != 0 {
		d = cm
		an = s
		goto aQ
	}
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto g
	}
	ey = m.G23
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn5933(m, cn, ez)
	a = m.M
	if eA != 0 {
		goto a1
	}
	aX = 0
	df = aX
	dg = aX
	dh = aX
	goto T
Z:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl + 1
	aW = aV
	goto aa
aP:
	if ci <= s {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+16+s<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ck {
		aW = aU
		goto aa
	}
	cl = ck
	aV = aU
	goto Z
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aY:
	eE = m.Env.PyObject_SetAttr(m, q, cu, f)
	a = m.M
	cw = eE
	goto aZ
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = e
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = g
	V = am
	W = b
	X = e
	Y = g
	goto I
ae:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	p = cW
	k = cX
	goto h
aS:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o != 0 {
		goto a4
	}
	aq = 0
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(a1))) = cO + 1
	N = a1
	O = cN
	goto ad
a5:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL + 1
a6:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= cM {
		N = a0
		O = ap
		goto ad
	}
	a1 = a0
	cN = ap
	cO = cM
	goto ac
ab:
	if L < 3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eI = m.G1
	eJ = m.G22
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+104371, b)
	a = m.M
	aq = 0
	goto f
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI == 2 {
		goto a5
	}
	L = cI
	goto ab
a7:
	aZ = 0
	if L < aZ {
		aq = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cJ = m.G1
	if L == 1 {
		goto a8
	}
	cK = 21920
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cJ + cK
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, cJ+45284, b+16)
	a = m.M
	aq = aZ
	goto f
a8:
	cK = 104833
	goto a9
a4:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	eP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	C = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C == 0 {
		c9 = 0
		goto U
	}
	P = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if P == 0 {
		c9 = 1
		goto U
	}
	cT = 0
	eQ = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eR = Fn6023(m, eQ, 2)
	a = m.M
	if !(cT <= eR) {
		ar = cT
		as = C
		at = P
		au = o
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		p = P
		k = C
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		p = P
		k = C
		goto h
	}
	cW = P
	cX = C
	cY = o
	goto ae
aW:
	eU = m.Env.PyList_Append(m, f, t)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	a5 = 0
	if eU == a5 {
		s = an
		i = p
		j = k
		goto v
	}
	a7 = p
	Q = k
	a8 = t
	a9 = a3
	ba = a5
	bb = a5
	goto s
aA:
	dd = 104833
	goto aB
ax:
	dx = 104833
	goto ay
}
func Fn7334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, cq, b, e, cr, cs, au, ct, cu, cv, T, av, cw, cx, aw, cy int32
	var cz, cA, d, cB, y, cC, cD, U, cE, cF, cG, cH, ax, h, cI, cJ int32
	var cK, cL, cM, V, ay, az, aA, aB, cN, z, cO, cP, W, cQ, cR, cS int32
	var aC, i, cT, cU, cV, cW, cX, X, aD, aE, aF, cY, A, aG, aH, s int32
	var aI, cZ, c0, c1, B, aJ, aK, aL, aM, aN, aO, Y, aP, aQ, aR, aS int32
	var c2, Q, aT, aU, aV, aW, aX, c3, aY, Z, c4, aZ, c5, c6, C, c7 int32
	var a0, aa, c8, a1, c9, da, R, n, db, dc, dd, de, a2, a3, ab, a4 int32
	var df, dg, a5, dh, di, dj, f, dk, D, dl, dm, ac, dn, do, dp, a6 int32
	var j, dq, dr, ds, dt, du, ad, a7, a8, dv, E, a9, ba, dw, bb, dx int32
	var ae, dy, F, bc, bd, dz, dA, dB, be, dC, af, dD, G, bf, bg, dE int32
	var dF, dG, bh, k, dH, dI, ag, ah, bi, bj, bk, bl, bm, H, bn, t int32
	var dJ, bo, bp, bq, br, bs, l, dK, dL, ai, aj, bt, bu, bv, bw, bx int32
	var I, by, u, dM, bz, bA, bB, bC, bD, bE, bF, dN, ak, dO, J, bG int32
	var bH, dP, dQ, dR, bI, g, dS, bJ, al, dT, bK, dU, dV, v, dW, dX int32
	var am, an, bL, bM, bN, bO, K, w, bP, bQ, dY, o, bR, bS, bT, bU int32
	var bV, bW, ao, dZ, d0, ap, aq, bX, bY, bZ, b0, b1, x, L, b2, d1 int32
	var N, b3, b4, b5, b6, b7, b8, b9, ar, ca, cb, cc, cd, d2, S, ce int32
	var cf, as, cg, ch, O, P, ci, cj, r, p, q, ck, cl, cm, cn, c int32
	var d3, co, d4, cp int32
	var d5, d6, d7, d8 int64
	at = 0
	cq = m.G0
	b = cq - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cr {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		cp = at
	}
ac:
	m.G0 = b + 32
	return cp
m:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cp = d4
	goto ac
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7231(m, l0)
	a = m.M
	goto m
a:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d3 == 0 {
		goto b
	}
	co = m.G1
	Fn7338(m)
	a = m.M
	Fn7221(m, co+93909, c, co+1444)
	a = m.M
	goto b
c:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if q == 0 {
		c = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		c = p
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
n:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		c = P
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = P
	goto a
ad:
	as = 63
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		c = as
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = as
	goto a
ae:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
d:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		goto b
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = cd + 1
	goto b
e:
	c3 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[94])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aZ == 0 {
		goto af
	}
	c5 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, Z, aY)
	a = m.M
	C = c5
ag:
	if C != 0 {
		goto ah
	}
	c = 53
	goto a
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
v:
	r = d
	p = aV
	q = 0
	goto c
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
g:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		goto b
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aS + 1
	goto b
w:
	if aB == 0 {
		goto f
	}
	cN = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[95])))
	cO = m.G5
	if z != cO {
		goto aj
	}
	cP = m.G5
	if d != cP {
		goto h
	}
	A = 0
i:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if A == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ak:
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d5, int64(32))
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	B = m.Env.PyObject_VectorcallMethod(m, c1, b, int32(-2147483644), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	aL = 49
	if B == 0 {
		c = aL
		goto a
	}
	aM = Fn7337(m, l0, B, b+28)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if aM == 1 {
		goto ai
	}
	if aM != 0 {
		c = aL
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
j:
	ax = 48
	h = m.Env.PyObject_RichCompare(m, d, y, int32(3))
	a = m.M
	if h == 0 {
		aV = ax
		goto v
	}
	cI = m.G9
	if h == cI {
		goto A
	}
	cJ = m.G10
	if h == cJ {
		goto A
	}
	cK = m.G5
	if h != cK {
		goto al
	}
A:
	cL = m.G9
	V = base.B2i32(h == cL)
am:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aA = 0
	if V < aA {
		r = d
		p = ax
		q = aA
		goto c
	}
	aB = V
	goto w
ab:
	if l2 != 0 {
		goto d
	}
	c = 63
	goto a
aa:
	if l2 != 0 {
		goto g
	}
	c = 49
	goto a
Z:
	cs = m.G5
	if l2 == cs {
		goto an
	}
	au = 47
	if l2 == 0 {
		c = au
		goto a
	}
	ct = m.G1
	cu = m.G12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+57674)
	a = m.M
	c = au
	goto a
an:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cw = m.G11
	cx = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[93])))
	if av == cw {
		goto ao
	}
	cy = m.G33
	if av != cy {
		goto ap
	}
ao:
	cz = Fn7336(m, T, aw)
	a = m.M
	d = cz
aq:
	if d != 0 {
		goto ar
	}
	c = 48
	goto a
ap:
	cA = m.Env.PyObject_GetItem(m, T, aw)
	a = m.M
	d = cA
	goto aq
ar:
	cB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[97])))
	cC = m.G5
	if y != cC {
		goto as
	}
	cD = m.G5
	if d != cD {
		goto j
	}
	goto f
as:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G29
	if U == cE {
		goto j
	}
	cF = m.G28
	if U != cF {
		goto at
	}
	if d == y {
		goto f
	}
	goto j
at:
	cG = m.G27
	if U != cG {
		goto j
	}
	if d == y {
		goto f
	}
	cH = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	aB = base.B2i32(cH == 0)
	goto w
al:
	cM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	V = cM
	goto am
au:
	cY = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(cY == 0)
	goto i
h:
	aC = 48
	i = m.Env.PyObject_RichCompare(m, d, z, int32(3))
	a = m.M
	if i == 0 {
		aV = aC
		goto v
	}
	cT = m.G9
	if i == cT {
		goto C
	}
	cU = m.G10
	if i == cU {
		goto C
	}
	cV = m.G5
	if i != cV {
		goto av
	}
C:
	cW = m.G9
	X = base.B2i32(i == cW)
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aF = 0
	if X < aF {
		r = d
		p = aC
		q = aF
		goto c
	}
	A = X
	goto i
aj:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G29
	if W == cQ {
		goto h
	}
	cR = m.G28
	if W != cR {
		goto ax
	}
	if d != z {
		goto h
	}
	A = 0
	goto i
ax:
	cS = m.G27
	if W != cS {
		goto h
	}
	if d != z {
		goto au
	}
	A = 0
	goto i
av:
	cX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = cX
	goto aw
af:
	c6 = m.Env.PyObject_GetAttr(m, Z, aY)
	a = m.M
	C = c6
	goto ag
ah:
	c7 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[98])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a1 == 0 {
		goto ay
	}
	c9 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, aa, a0)
	a = m.M
	R = c9
az:
	if R != 0 {
		goto aA
	}
	r = C
	p = 54
	q = 0
	goto c
ay:
	da = m.Env.PyObject_GetAttr(m, aa, a0)
	a = m.M
	R = da
	goto az
aA:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		r = C
		p = 53
		q = R
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[99])))
	de = m.Env.PyObject_SetItem(m, dc, dd, n)
	a = m.M
	if !(0 <= de) {
		O = n
		P = 52
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	df = m.G11
	dg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[93])))
	if a4 == df {
		goto aB
	}
	dh = m.G33
	if a4 != dh {
		goto aC
	}
aB:
	di = Fn7336(m, ab, a5)
	a = m.M
	f = di
aD:
	if f != 0 {
		goto aE
	}
	c = 58
	goto a
aC:
	dj = m.Env.PyObject_GetItem(m, ab, a5)
	a = m.M
	f = dj
	goto aD
aE:
	dk = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[97])))
	dl = m.G5
	if D != dl {
		goto aF
	}
	dm = m.G5
	if f != dm {
		goto k
	}
	E = 1
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	dw = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[100])))
	if E == 0 {
		goto aG
	}
	dx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[101])))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, bb, ae, dy)
	a = m.M
	if F == 0 {
		goto aH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		l = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
	l = F
G:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dL = m.G21
	if dK == dL {
		goto aI
	}
	bx = b | 4
	I = l
	by = -2147483645
	u = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	d7 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d7, int64(32))
	bz = Fn7247(m, I, bx, by)
	a = m.M
	if u == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if bz != 0 {
		bE = bz
		goto I
	}
	c = 59
	goto a
aK:
	dv = m.Env.PyUnicode_Equal(m, f, D)
	a = m.M
	E = base.B2i32(dv != 0)
	goto l
k:
	a6 = 58
	j = m.Env.PyObject_RichCompare(m, f, D, int32(2))
	a = m.M
	if j == 0 {
		O = f
		P = a6
		goto n
	}
	dq = m.G9
	if j == dq {
		goto J
	}
	dr = m.G10
	if j == dr {
		goto J
	}
	ds = m.G5
	if j != ds {
		goto aL
	}
J:
	dt = m.G9
	ad = base.B2i32(j == dt)
aM:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if ad < 0 {
		O = f
		P = a6
		goto n
	}
	E = ad
	goto l
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dn = m.G29
	if ac == dn {
		goto k
	}
	do = m.G28
	if ac != do {
		goto aN
	}
	if f != D {
		goto k
	}
	E = 1
	goto l
aN:
	dp = m.G27
	if ac != dp {
		goto k
	}
	if f != D {
		goto aK
	}
	E = 1
	goto l
aL:
	du = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ad = du
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE
	bF = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[100])))
	ak = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[102])))
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ak, dO)
	a = m.M
	if J == 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		g = J
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bG + 1
	g = J
L:
	dS = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[96])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bK == 0 {
		goto aP
	}
	dU = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, al, bJ)
	a = m.M
	v = dU
aQ:
	if v == 0 {
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = m.G21
	if dW == dX {
		goto aR
	}
	K = g
	w = 0
	bP = b + 4
	bQ = -2147483646
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	o = Fn7247(m, K, bP, bQ)
	a = m.M
	if w == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	ao = 63
	if o == 0 {
		c = ao
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = m.G21
	if dZ == d0 {
		goto aT
	}
	b1 = b | 4
	x = 0
	L = o
	b2 = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d8, int64(32))
	N = Fn7247(m, L, b1, b2)
	a = m.M
	if x == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if N == 0 {
		c = ao
		goto a
	}
	b7 = Fn7337(m, l0, N, b+28)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	if b7 == 1 {
		goto ae
	}
	if b7 != 0 {
		c = ao
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cb
	if cb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
aG:
	dC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[103])))
	dD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, bb, af, dD)
	a = m.M
	if G == 0 {
		goto aV
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		k = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	k = G
Q:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G21
	if dH == dI {
		goto aW
	}
	bm = b | 4
	H = k
	bn = -2147483645
	t = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	d6 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d6, int64(32))
	bo = Fn7247(m, H, bm, bn)
	a = m.M
	if t == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if bo != 0 {
		bE = bo
		goto I
	}
	c = 61
	goto a
aH:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto S
	}
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bd, dA)
	a = m.M
	if dB != 0 {
		goto aY
	}
	c = 59
	goto a
S:
	be = Fn7264(m, ae)
	a = m.M
	if be != 0 {
		l = be
		goto G
	}
	c = 59
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aV:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto T
	}
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bg, dF)
	a = m.M
	if dG != 0 {
		goto aZ
	}
	c = 61
	goto a
T:
	bh = Fn7264(m, af)
	a = m.M
	if bh != 0 {
		k = bh
		goto Q
	}
	c = 61
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aW:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
a0:
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
a1:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto U
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	bm = b
	H = ag
	bn = 4
	t = ah
	goto aX
aI:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
a2:
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
a3:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	bx = b
	I = ai
	by = 4
	u = aj
	goto aJ
aO:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto W
	}
	dP = m.G16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bH, dQ)
	a = m.M
	if dR != 0 {
		goto a4
	}
	c = 63
	goto a
W:
	bI = Fn7264(m, ak)
	a = m.M
	if bI != 0 {
		g = bI
		goto L
	}
	c = 63
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aP:
	dV = m.Env.PyObject_GetAttr(m, al, bJ)
	a = m.M
	v = dV
	goto aQ
aR:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bL + 1
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bM + 1
a6:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	K = am
	w = an
	bP = b
	bQ = 3
	goto aS
aT:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX + 1
a7:
	bY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bY + 1
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b1 = b
	x = aq
	L = ap
	b2 = 4
	goto aU
}
func Fn7558(m *base.Module, l0 int32) int32 {
	a := m.M
	var cB, e, cC, ar, cD, cE, cF, as, at, O, X, au, av, aw, ax, ay int32
	var az, Y, cG, cH, cI, cJ, Z, aA, aa, aB, cK, aC, ab, cL, aD, cM int32
	var aE, aF, aG, aH, ac, aI, aJ, ad, P, ae, af, aK, cN, aL, aM, Q int32
	var cO, R, cP, aN, aO, aP, aQ, aR, v, t, cQ, aS, ag, cR, cS, cT int32
	var aT, cU, aU, cV, aV, cW, aW, cX, aX, cY, cZ, aY, H, aZ, a0, a1 int32
	var a2, c0, c1, ah, c2, c3, c4, a3, a4, a5, a6, a7, a8, a9, c5, c6 int32
	var c7, c8, c9, ai, da, db, dc, dd, aj, de, df, ba, dg, dh, q, ak int32
	var di, dj, dk, dl, bb, dm, bc, dn, w, bd, do, be, z, bf, dp, dq int32
	var dr, bg, bh, bi, bj, al, ds, dt, bk, am, du, n, bl, bm, S, bn int32
	var A, bo, dv, dw, dx, bp, bq, B, br, dy, dz, dA, bs, bt, bu, bv int32
	var T, dB, dC, dD, j, U, bw, bx, by, u, bz, C, bA, dE, dF, dG int32
	var bB, bC, D, bD, dH, dI, dJ, bE, bF, E, bG, dK, dL, dM, bH, bI int32
	var F, bJ, dN, dO, dP, bK, bL, bM, bN, bO, dQ, dR, d, I, l, bP int32
	var bQ, dS, dT, dU, bR, bS, dV, dW, dX, an, J, dY, dZ, d0, d1, r int32
	var d2, K, d3, d4, d5, bT, d6, d7, bU, bV, bW, bX, x, k, bY, bZ int32
	var d8, d9, ea, b0, b1, eb, ec, ed, b2, b3, ee, ef, eg, ao, b4, eh int32
	var ei, ej, L, ek, el, em, en, s, eo, N, ep, eq, er, b5, es, et int32
	var b6, b7, b8, b9, ca, cb, eu, ev, y, ew, cc, cd, ex, ey, ez, ce int32
	var cf, cg, ch, G, ci, cj, eA, eB, eC, ck, cl, o, p, cm, cn, co int32
	var f, g, i, h, cp, cq, cr, cs, V, ct, cu, cv, b, c, eD, cw int32
	var eE, eF, ap, cx, W, eG, cy, cz, eH, eI, eJ, eK, eL, eM, cA, aq int32
	var eN int64
	_, _, _, _ = cK, d2, eo, ew
	cB = m.G0
	e = cB - 256
	m.G0 = e
	cC = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[104])))
	if ar == 0 {
		goto B
	}
	if ar != l0 {
		goto C
	}
	aq = 0
i:
	m.G0 = e + 256
	return aq
B:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
D:
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[104]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[105]))) = O
	X = 0
	if O != 0 {
		goto E
	}
	b = X
	c = 1
a:
	eD = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[104])))
	if cw == 0 {
		goto F
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[105])))
	if b^1|base.B2i32(eF == 0) != 0 {
		W = cw
		goto G
	}
	ap = m.G1
	Fn7569(m, ap+10335, c, ap+956)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	if cx == 0 {
		goto e
	}
	W = cx
G:
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[104]))) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
e:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[104])))
	if eM != 0 {
		goto H
	}
	cA = -1
I:
	aq = cA
	goto i
C:
	cD = m.G1
	cE = m.G6
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetString(m, cF, cD+99186)
	a = m.M
	aq = -1
	goto i
E:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
J:
	av = m.G1
	aw = m.Env.PyImport_AddModuleRef(m, av+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[106]))) = aw
	if aw == 0 {
		b = X
		c = 1
		goto a
	}
	ax = m.G1
	ay = m.Env.PyImport_AddModuleRef(m, ax+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[107]))) = ay
	if ay == 0 {
		b = X
		c = 1
		goto a
	}
	az = 0
	Y = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	cI = m.Env.PyObject_SetAttrString(m, cG, Y+84169, cH)
	a = m.M
	if !(az <= cI) {
		b = az
		c = 1
		goto a
	}
	cJ = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if Z&-65536 == 51314688 {
		goto K
	}
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(Z)>>(uint(aA)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa + 10340
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa + 46433
	aB = e + 48
	cK = m.Env.PyOS_snprintf(m, aB, int32(200), aa+68343, e+aA)
	a = m.M
	aC = 1
	ab = 0
	cL = m.Env.PyErr_WarnEx(m, ab, aB, aC)
	a = m.M
	if cL < ab {
		b = ab
		c = aC
		goto a
	}
K:
	aD = 0
	cM = m.G1
	aE = m.Env.PyTuple_New(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[108]))) = aE
	if aE == 0 {
		b = aD
		c = 1
		goto a
	}
	aF = 0
	aG = m.G1
	aH = m.Env.PyBytes_FromStringAndSize(m, aG+104833, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[109]))) = aH
	if aH == 0 {
		b = aF
		c = 1
		goto a
	}
	ac = 0
	aI = m.G1
	aJ = m.Env.PyUnicode_FromStringAndSize(m, aI+104833, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[110]))) = aJ
	if aJ == ac {
		b = ac
		c = 1
		goto a
	}
	ad = 0
	P = ad
	ae = ad
	af = ad
L:
	aK = m.G1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aK+458608+P))))
	aL = cN & 63
	aM = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, aK+458896+ae, aL, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	if Q == aM {
		R = Q
		goto j
	}
	if uint32(af) < 8 {
		R = Q
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	R = cO
j:
	if R != 0 {
		goto M
	}
	b = 0
	c = 1
	goto a
N:
	aP = m.G1
	aQ = aP + 458896 + aN
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111]))) = aR
	v = 1
	t = 0
	if aR == t {
		b = t
		c = v
		goto a
	}
	cQ = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aQ+14, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[112]))) = aS
	if aS == 0 {
		b = t
		c = v
		goto a
	}
	ag = 112
O:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR+938148+ag)))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = t
		c = v
		goto a
	}
	aT = ag + 4
	if aT != 396 {
		ag = aT
		goto O
	}
	cU = m.G1
	aU = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[113]))) = aU
	if aU == 0 {
		b = t
		c = v
		goto a
	}
	cV = m.G1
	aV = m.Env.PyLong_FromLong(m, int32(307))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[114]))) = aV
	if aV == 0 {
		b = t
		c = v
		goto a
	}
	cW = m.G1
	aW = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[115]))) = aW
	if aW == 0 {
		b = t
		c = v
		goto a
	}
	cX = m.G1
	aX = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[116]))) = aX
	if aX == 0 {
		b = t
		c = v
		goto a
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto c
	}
	cZ = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	aY = 1
	H = m.Env.PyTuple_Pack(m, aY, e)
	a = m.M
	if H == 0 {
		goto P
	}
	aZ = m.G1
	a0 = Fn7559(m, 0, aZ+790848, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[117]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		ah = a0
		goto Q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[117])))
	ah = c1
Q:
	if ah != 0 {
		a3 = ah
		goto k
	}
P:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto S
	}
	b = aY
	c = 1
	goto a
M:
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(cP+938148+P+112))) = R
	aN = ae + aL
	aO = af + 1
	if aO != 69 {
		P = P + 4
		ae = aN
		af = aO
		goto L
	}
	goto N
c:
	cv = 1
	b = cv
	c = cv
	goto a
k:
	a4 = m.G1
	a5 = 0
	a6 = Fn7559(m, a3, a4+790936, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[118]))) = a6
	if a6 == a5 {
		goto T
	}
	a7 = m.G1
	a8 = 0
	a9 = Fn7559(m, a8, a7+790956, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[119]))) = a9
	if a9 != 0 {
		goto U
	}
T:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		goto c
	}
U:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto c
	}
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 != 0 {
		goto c
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[120])))
	if c9 == 0 {
		goto V
	}
	ai = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	dc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[122])))
	dd = m.Env.PyObject_SetAttr(m, da, db, dc)
	a = m.M
	if dd < 0 {
		goto c
	}
V:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto c
	}
	de = m.G1
	df = m.Env.PyDict_GetItemString(m, aj, de+10340)
	a = m.M
	if df != 0 {
		goto W
	}
	ba = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	dh = m.Env.PyDict_SetItemString(m, aj, ba+10340, dg)
	a = m.M
	if dh < 0 {
		goto c
	}
W:
	q = m.G1
	ak = m.G11
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[126]))) = q + 938520
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127]))) = q + 938436
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128]))) = q + 938424
	di = Fn7560(m)
	a = m.M
	if di < 0 {
		goto c
	}
	dj = Fn7561(m)
	a = m.M
	if dj < 0 {
		goto c
	}
	dk = Fn7562(m)
	a = m.M
	if dk < 0 {
		goto c
	}
	dl = Fn7563(m)
	a = m.M
	if dl < 0 {
		goto c
	}
	bb = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dm
	bc = 1
	dn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[130])))
	w = Fn7564(m, dn, e+48, bc)
	a = m.M
	if w != 0 {
		goto X
	}
	b = bc
	c = 1
	goto a
S:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[117])))
	a3 = c4
	goto k
X:
	bd = 1
	do = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[129])))
	z = Fn7565(m, w, be)
	a = m.M
	if z == 0 {
		o = bd
		p = w
		goto d
	}
	bf = 0
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[105])))
	dr = m.Env.PyDict_SetItem(m, dq, be, z)
	a = m.M
	if dr < bf {
		f = z
		g = bd
		i = w
		h = bf
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	al = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dt
	bk = 2
	am = 1
	du = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[133])))
	n = Fn7564(m, du, e+48, bk)
	a = m.M
	if n == 0 {
		b = am
		c = bk
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[132])))
	S = 2
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[131])))
	A = Fn7565(m, n, bn)
	a = m.M
	if A == 0 {
		o = S
		p = n
		goto d
	}
	bo = 0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
	dx = m.Env.PyDict_SetItem(m, dw, bn, A)
	a = m.M
	if dx < bo {
		f = A
		g = S
		i = n
		h = bo
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = Fn7565(m, n, bm)
	a = m.M
	if B == 0 {
		o = S
		p = n
		goto d
	}
	br = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[105])))
	dA = m.Env.PyDict_SetItem(m, dz, bm, B)
	a = m.M
	if dA < br {
		f = B
		g = S
		i = n
		h = br
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	T = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dC
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = eN
	dD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[137])))
	j = Fn7564(m, dD, e+48, 4)
	a = m.M
	if j != 0 {
		goto Y
	}
	b = am
	c = 3
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if f == 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	V = 1
	if h == 0 {
		b = V
		c = g
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		b = V
		c = g
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		b = V
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = V
	c = g
	goto a
r:
	f = 0
	g = cm
	i = cn
	h = co
	goto b
d:
	cm = o
	cn = p
	co = 0
	goto r
Y:
	U = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	bx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	by = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135])))
	u = 3
	bz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	C = Fn7565(m, j, bz)
	a = m.M
	if C == 0 {
		o = u
		p = j
		goto d
	}
	bA = 0
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[105])))
	dG = m.Env.PyDict_SetItem(m, dF, bz, C)
	a = m.M
	if dG < bA {
		f = C
		g = u
		i = j
		h = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = Fn7565(m, j, by)
	a = m.M
	if D == 0 {
		o = u
		p = j
		goto d
	}
	bD = 0
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[105])))
	dJ = m.Env.PyDict_SetItem(m, dI, by, D)
	a = m.M
	if dJ < bD {
		f = D
		g = u
		i = j
		h = bD
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = Fn7565(m, j, bx)
	a = m.M
	if E == 0 {
		o = u
		p = j
		goto d
	}
	bG = 0
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[105])))
	dM = m.Env.PyDict_SetItem(m, dL, bx, E)
	a = m.M
	if dM < bG {
		f = E
		g = u
		i = j
		h = bG
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	F = Fn7565(m, j, bw)
	a = m.M
	if F == 0 {
		o = u
		p = j
		goto d
	}
	bJ = 0
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[105])))
	dP = m.Env.PyDict_SetItem(m, dO, bw, F)
	a = m.M
	if dP < bJ {
		f = F
		g = u
		i = j
		h = bJ
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bO = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[139])))
	dR = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[140])))
	d = Fn7566(m, dQ, dR)
	a = m.M
	if d == 0 {
		b = am
		c = 6
		goto a
	}
	I = 7
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		o = I
		p = d
		goto d
	}
	bP = 0
	bQ = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[141])))
	dT = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[134])))
	dU = m.Env.PyDict_SetItem(m, l, dS, dT)
	a = m.M
	if dU < bP {
		f = l
		g = I
		i = d
		h = bP
		goto b
	}
	bR = 0
	bS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[142])))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[143])))
	dX = m.Env.PyDict_SetItem(m, l, dV, dW)
	a = m.M
	if dX < bR {
		f = l
		g = I
		i = d
		h = bR
		goto b
	}
	an = 0
	J = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140])))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	r = Fn7567(m, J+790816, an, dY, dZ, d0, d1)
	a = m.M
	if r == an {
		f = l
		g = I
		i = d
		h = an
		goto b
	}
	d2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	if K == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G11
	d5 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[146])))
	if d3 != d4 {
		goto Z
	}
	d6 = m.Env.PyDict_SetItem(m, d, bT, r)
	a = m.M
	bU = d6
aa:
	bV = 0
	if bV <= bU {
		goto ab
	}
	f = bV
	g = I
	i = d
	h = r
	goto b
Z:
	d7 = m.Env.PyObject_SetItem(m, d, bT, r)
	a = m.M
	bU = d7
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	x = 10
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		o = x
		p = d
		goto d
	}
	bY = 0
	bZ = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[147])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[136])))
	ea = m.Env.PyDict_SetItem(m, k, d8, d9)
	a = m.M
	if ea < bY {
		f = bY
		g = x
		i = d
		h = k
		goto b
	}
	b0 = 0
	b1 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[148])))
	ec = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[135])))
	ed = m.Env.PyDict_SetItem(m, k, eb, ec)
	a = m.M
	if ed < b0 {
		f = b0
		g = x
		i = d
		h = k
		goto b
	}
	b2 = 0
	b3 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
	ef = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[138])))
	eg = m.Env.PyDict_SetItem(m, k, ee, ef)
	a = m.M
	if eg < b2 {
		f = b2
		g = x
		i = d
		h = k
		goto b
	}
	ao = 0
	b4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[142])))
	ei = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[143])))
	ej = m.Env.PyDict_SetItem(m, k, eh, ei)
	a = m.M
	if ej < ao {
		f = ao
		g = x
		i = d
		h = k
		goto b
	}
	L = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150])))
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[105])))
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151])))
	s = Fn7567(m, L+790832, 8, ek, el, em, en)
	a = m.M
	if s == 0 {
		f = ao
		g = x
		i = d
		h = k
		goto b
	}
	eo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = k
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	if N == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G11
	er = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[152])))
	if ep != eq {
		goto ac
	}
	es = m.Env.PyDict_SetItem(m, d, b5, s)
	a = m.M
	b6 = es
ad:
	b7 = 0
	if b7 <= b6 {
		goto ae
	}
	f = s
	g = x
	i = d
	h = b7
	goto b
ac:
	et = m.Env.PyObject_SetItem(m, d, b5, s)
	a = m.M
	b6 = et
	goto ad
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	ca = 6
	cb = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[139])))
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[108])))
	y = Fn7568(m, eu, ev, d)
	a = m.M
	if y == 0 {
		o = ca
		p = d
		goto d
	}
	ew = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cc = 0
	cd = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[105])))
	ey = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[139])))
	ez = m.Env.PyDict_SetItem(m, ex, ey, y)
	a = m.M
	if ez < cc {
		f = y
		g = ca
		i = d
		h = cc
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto A
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		goto c
	}
	ci = 0
	cj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[105])))
	eB = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[153])))
	eC = m.Env.PyDict_SetItem(m, eA, eB, G)
	a = m.M
	if !(ci <= eC) {
		cm = 1
		cn = G
		co = ci
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
F:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH != 0 {
		goto e
	}
	eI = m.G1
	eJ = m.G3
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	m.Env.PyErr_SetString(m, eK, eI+10335)
	a = m.M
	goto e
H:
	cA = 0
	goto I
}
func Fn11552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, b, c, aq, ar, as, a4, at, a5, a6, dm, dn, a7, do, a8, dp int32
	var Q, a9, au, av, ba, dq, bb, dr, t, ds, bc, bd, be, dt, du, dv int32
	var R, bf, bg, S, bh, bi, bj, bk, bl, bm, e, h, bn, bo, dw, bp int32
	var dx, bq, dy, dz, l, br, bs, T, dA, dB, dC, U, dD, aw, ax, bt int32
	var bu, bv, dE, bw, dF, dG, dH, dI, d, bx, dJ, dK, by, dL, dM, bz int32
	var bA, ay, o, bB, bC, dN, dO, az, aA, bD, bE, dP, n, u, bF, bG int32
	var aB, p, bH, v, i, j, dQ, dR, V, bI, bJ, aC, bK, bL, aD, bM int32
	var dS, aE, dT, G, bN, bO, dU, dV, dW, bP, f, dX, bQ, dY, bR, dZ int32
	var d0, w, bS, d1, d2, W, aF, bT, bU, bV, bW, bX, x, H, bY, bZ int32
	var y, b0, b1, b2, b3, b4, b5, b6, d3, b7, b8, b9, ca, I, J, K int32
	var cb, cc, cd, d4, z, A, d5, aG, ce, d6, k, aH, cf, d7, q, cg int32
	var ch, ci, cj, ck, cl, cm, d8, aI, d9, L, cn, co, ea, eb, ec, cp int32
	var g, ed, cq, ee, cr, ef, eg, X, aJ, eh, ei, Y, aK, cs, ct, cu int32
	var cv, N, cw, cx, cy, cz, B, Z, cA, cB, aL, cC, cD, cE, cF, cG int32
	var ej, cH, cI, ek, el, cJ, cK, em, en, eo, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, aa, ab, ac, ad, ae, aM, aN, aO, O, aP, aQ, aR, aS, aT int32
	var aU, cT, cU, cV, cW, cX, aV, aW, aX, aY, aZ, a0, a1, af, cY, cZ int32
	var ag, C, ah, ai, a2, D, aj, c0, c1, c2, c3, c4, c5, c6, a3, ak int32
	var al, am, an, c7, c8, r, E, F, s, c9, da, db, dc, dd, de, ao int32
	var df, dg, ap, dh, di, dj, dk, P int32
	_, _, _ = ds, dv, dH
	dl = m.G0
	b = dl - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aa
	}
	P = 0
c:
	m.G0 = b + 96
	return P
aa:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	if l3 == aq {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar <= -1 {
		goto a
	}
	if ar == 0 {
		goto z
	}
	switch l2 + -1 {
	case 0:
		goto A
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52247
	ds = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	bc = t + 5130
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto af
	}
	bd = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto ah
	}
	be = t + 21920
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	dt = m.G12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, t+104287, b)
	a = m.M
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bl = m.G1
	Fn11364(m, bl+52130, 235, bl+2380)
	a = m.M
	P = 0
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aj:
	dw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[154])))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bq == 0 {
		goto ak
	}
	dy = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	l = dy
al:
	if l != 0 {
		goto am
	}
	cV = e
	cW = 236
	cX = 0
an:
	aV = 0
	aW = aV
	aX = aV
	aY = cV
	aZ = aV
	a0 = cW
	a1 = cX
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cZ
	if cZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = aZ
	C = aX
	ah = aY
	ai = aW
	a2 = a0
	D = a1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto i
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c2 {
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	if c3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	c6 = m.G1
	Fn11364(m, c6+52130, a2, c6+2380)
	a = m.M
	a3 = 0
	if l == a3 {
		r = ag
		E = a3
		F = ah
		s = ai
		goto l
	}
	ak = ag
	al = a3
	am = ah
	an = ai
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		r = ak
		E = al
		F = am
		s = an
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		r = ak
		E = al
		F = am
		s = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = ak
	E = al
	F = am
	s = an
l:
	if s == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto E
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ap == 0 {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dj {
		P = E
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		P = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = E
	goto c
d:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	e = bm
	goto g
ap:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
z:
	switch l2 + -1 {
	case 0:
		au = aq
		goto F
	case 1:
		goto aq
	default:
		goto ac
	}
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	a6 = 0
	dm = m.G1
	dn = Fn11492(m, l3, l1+l2<<2, b+48, c, b+40, a6, ar, dm+52247, 1)
	a = m.M
	if dn < a6 {
		goto ap
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7 != 0 {
		e = a7
		goto g
	}
	do = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a8 {
		goto d
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a8 + 1
	goto d
ab:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	goto A
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	if au != 0 {
		e = au
		goto g
	}
	dq = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bb {
		goto d
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = bb + 1
	goto d
aq:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	au = Q
	goto F
ad:
	bc = t + 5883
	goto ae
af:
	bd = 1
	goto ag
ah:
	be = t + 104833
	goto ai
ak:
	dz = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	l = dz
	goto al
am:
	br = 0
	bs = m.G5
	if e == bs {
		I = br
		J = br
		K = bs
		goto e
	}
	T = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[155])))
	dC = m.Env.PyObject_HasAttrWithError(m, e, dB)
	a = m.M
	switch dC + 1 {
	case 0:
		aW = T
		aX = T
		aY = e
		aZ = T
		a0 = 238
		a1 = T
		goto C
	case 1:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = e
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G11
	dK = m.G1
	if bx == dJ {
		goto ax
	}
	by = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[155])))
	dL = m.G33
	if bx != dL {
		goto ay
	}
ax:
	dM = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dM
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		n = d
		u = 1
		goto b
	}
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + bA
	n = d
	u = bA
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n != 0 {
		p = n
		bH = u
		goto G
	}
	bF = 240
	bG = 0
az:
	aB = 0
	ag = aB
	C = aB
	ah = d
	ai = aB
	a2 = bF
	D = bG
	goto D
q:
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	aW = aP
	aX = aQ
	aY = aU
	aZ = aR
	a0 = aS
	a1 = aT
	goto C
r:
	O = p
	aP = V
	aQ = aM
	aR = aC
	aS = aN
	aT = aO
	aU = d
	goto q
I:
	aM = v
	aN = 241
	aO = 0
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cb = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
aA:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	d4 = m.Env.PyDict_Size(m, c)
	a = m.M
	if cb != d4 {
		cJ = I
		cK = J
		goto J
	}
	z = I
	A = J
aB:
	d5 = m.Env.PyDict_Next(m, c, b+80, b+48, b+92)
	a = m.M
	if d5 == 0 {
		goto aC
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ce {
		k = aG
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = d6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		q = aH
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = d7
aE:
	if z == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	if A == ci {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[156])))
	aI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[157])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aI, d9)
	a = m.M
	if L == cl {
		goto aF
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		g = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cn + 1
	g = L
K:
	ed = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[158])))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cr == 0 {
		goto aG
	}
	ef = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, h, cq)
	a = m.M
	X = ef
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	aJ = 243
	if X != 0 {
		goto aI
	}
	aa = k
	ab = g
	ac = q
	ad = aJ
	ae = 0
u:
	O = c
	aP = aa
	aQ = ab
	aR = ac
	aS = ad
	aT = ae
	aU = K
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	dD = m.G11
	aw = Fn11362(m, dD, b+52, -2147483647, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	if aw == 0 {
		ax = 0
		ag = ax
		C = ax
		ah = e
		ai = ax
		a2 = 239
		D = U
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	dE = m.G5
	if aw != dE {
		d = aw
		goto aw
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 16426
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, bw+104538, b+32)
	a = m.M
	dI = m.G5
	cV = dI
	cW = 240
	cX = bv
	goto an
G:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	i = v
	j = v
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dR = Fn11531(m, p, dQ, b+84, b+88, b+76, bH)
	a = m.M
	switch dR + 1 {
	case 0:
		O = p
		aP = i
		aQ = v
		aR = j
		aS = 240
		aT = 0
		aU = d
		goto q
	case 1:
		goto aK
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	bM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[156])))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[157])))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aE, dT)
	a = m.M
	if G == aD {
		goto aL
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		f = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	f = G
M:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[158])))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bR == 0 {
		goto aM
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, h, bQ)
	a = m.M
	w = dZ
aN:
	bS = 241
	if w == 0 {
		aM = v
		aN = bS
		aO = f
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G21
	if d1 == d2 {
		goto aO
	}
	bX = -2147483645
	x = 0
	H = f
	bY = b + 48 | 4
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	bZ = 0
	y = Fn11362(m, H, bY, bX, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if x == bZ {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	b6 = 0
	if y == b6 {
		goto aQ
	}
	d3 = m.Env.PyObject_SetItem(m, l, V, y)
	a = m.M
	if 0 <= d3 {
		goto aR
	}
aQ:
	aM = 0
	aN = bS
	aO = b6
	goto r
P:
	p = o
	bH = 0
	goto G
ay:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	if by == ay {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	o = m.Env.PyObject_VectorcallMethod(m, by, b+48, int32(-2147483647), int32(0))
	a = m.M
	if o != 0 {
		goto aT
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bF = 240
	bG = bB
	goto az
aS:
	dP = m.Env.PyObject_GetIter(m, d)
	a = m.M
	n = dP
	u = ay
	goto b
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = m.G31
	if bC == dN {
		goto P
	}
	dO = m.G32
	if bC == dO {
		goto P
	}
	az = m.Env.PyObject_GetIter(m, o)
	a = m.M
	aA = 0
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		n = az
		u = aA
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		n = az
		u = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = az
	u = aA
	goto b
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		I = i
		J = j
		K = d
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		I = i
		J = j
		K = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = i
	J = j
	K = d
	goto e
aL:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aU
	}
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bO, dV)
	a = m.M
	if dW == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bP = Fn11367(m, aE)
	a = m.M
	if bP == 0 {
		goto I
	}
	f = bP
	goto M
aM:
	d0 = m.Env.PyObject_GetAttr(m, h, bQ)
	a = m.M
	w = d0
	goto aN
aO:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bT + 1
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bX = 4
	x = W
	H = aF
	bY = b + 48
	goto aP
aR:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i = V
	j = aC
	goto aJ
S:
	cS = 0
	aa = k
	ab = cS
	ac = q
	ad = cR
	ae = cS
	goto u
T:
	cR = 243
	goto S
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto U
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		cQ = cN
		goto aX
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	cQ = cP
aX:
	ak = A
	al = cQ
	am = K
	an = z
	goto ao
J:
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+39568)
	a = m.M
	aa = cJ
	ab = 0
	ac = cK
	ad = 242
	ae = cd
	goto u
V:
	cJ = k
	cK = q
	goto J
aF:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto aY
	}
	ea = m.G16
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, co, eb)
	a = m.M
	if ec == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cp = Fn11367(m, aI)
	a = m.M
	if cp == 0 {
		goto T
	}
	g = cp
	goto K
aG:
	eg = m.Env.PyObject_GetAttr(m, h, cq)
	a = m.M
	X = eg
	goto aH
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ei = m.G21
	if eh == ei {
		goto aZ
	}
	N = g
	cw = -2147483645
	cx = 0
	cy = b + 48 | 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	cz = 0
	B = Fn11362(m, N, cy, cw, cz)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == cz {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if B == 0 {
		cR = aJ
		goto S
	}
	cG = 0
	ej = m.Env.PyObject_SetItem(m, l, k, B)
	a = m.M
	if cG <= ej {
		goto a1
	}
	aa = k
	ab = cG
	ac = q
	ad = aJ
	ae = B
	goto u
aZ:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ct {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ct + 1
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	N = aK
	cw = 4
	cx = Y
	cy = b + 48
	goto a0
a1:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+84))
	el = m.Env.PyDict_Size(m, c)
	a = m.M
	if ek == el {
		z = k
		A = q
		goto aB
	}
	goto V
	goto V
}
func Fn11585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, cE, b, e, am, an, l, ao, ap, aq, Z, aa, ar, ab, as, ac int32
	var at, au, cF, cG, cH, cI, cJ, N, av, O, aw, P, ax, d, ad, ay int32
	var cK, az, cL, aA, cM, Q, cN, cO, cP, R, aB, aC, S, aD, aE, T int32
	var aF, aG, aH, cQ, k, aI, cR, cS, cT, cU, aJ, aK, aL, aM, aN, ae int32
	var cV, cW, j, aO, cX, aP, cY, aQ, cZ, c0, B, c1, c2, U, aR, aS int32
	var aT, aU, aV, aW, aX, aY, c3, af, c4, H, aZ, a0, c5, c6, c7, a1 int32
	var n, c8, a2, c9, a3, da, db, dc, dd, a4, a5, a6, a7, i, a8, ag int32
	var de, df, c, a9, ba, bb, dg, ah, dh, I, bc, bd, di, dj, dk, be int32
	var o, dl, dm, ai, aj, bf, bg, bh, bi, bj, J, bk, C, bl, s, bm int32
	var bn, bo, bp, dn, bq, do, br, dp, dq, bs, bt, bu, dr, bv, ds, bw int32
	var dt, du, bx, dv, by, dw, bz, dx, dy, bA, dz, dA, dB, dC, bB, bC int32
	var bD, ak, bE, al, bF, p, dD, bG, dE, bH, dF, dG, bI, bJ, bK, dH int32
	var bL, dI, bM, dJ, dK, dL, dM, bN, dN, bO, dO, bP, dP, dQ, q, bQ int32
	var bR, t, bS, bT, dR, bU, dS, bV, dT, dU, bW, bX, bY, dV, bZ, dW int32
	var b0, dX, dY, u, dZ, b1, b2, d0, d1, r, d2, b3, d3, b4, d4, d5 int32
	var d6, d7, b5, b6, b7, b8, b9, ca, cb, d8, d9, ea, eb, ec, D, E int32
	var F, G, cc, cd, v, w, x, y, ce, cf, cg, ch, ci, cj, f, g int32
	var h, ck, K, V, L, cl, cm, cn, co, W, cp, cq, X, cr, cs, Y int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, z int32
	_, _ = cP, ec
	A = 0
	cE = m.G0
	b = cE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == A {
		z = A
		goto b
	}
	am = 3
	if am < l2 {
		goto R
	}
	an = am
S:
	l = m.Env.PyTuple_FromArray(m, l1+12, an+-3)
	a = m.M
	if l != 0 {
		goto T
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		z = A
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap == 0 {
		cz = A
		goto p
	}
	z = A
b:
	m.G0 = b + 64
	return z
f:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	cD = m.G1
	Fn11364(m, cD+77877, 470, cD+2380)
	a = m.M
	z = 0
	goto b
U:
	cA = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
p:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = cz
	goto b
T:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	if l3 == aq {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z <= -1 {
		goto c
	}
	if Z == 0 {
		goto r
	}
	if uint32(l2) < 3 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	au = 0
	cF = m.G1
	cG = Fn11492(m, l3, l1+l2<<2, b+52, e, b+40, au, Z, cF+80351, 1)
	a = m.M
	if cG < au {
		goto Y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = cJ
	ad = cH
	ay = cI
Z:
	cK = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[159])))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aA == 0 {
		goto aa
	}
	cM = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	k = cM
ab:
	if k != 0 {
		goto ac
	}
	aI = 0
	f = 471
	g = aI
	h = aI
a:
	ck = m.G1
	Fn11364(m, ck+77877, f, ck+2380)
	a = m.M
	K = g
	V = 0
	L = h
ad:
	if L == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	if K == 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cn {
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = co
	if co != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W == 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cp {
		goto i
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cq
	if cq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		z = V
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		z = V
		goto b
	}
	cz = V
	goto p
R:
	an = l2
	goto S
aa:
	cQ = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	k = cQ
	goto ab
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if aH < 1073741824 {
		goto U
	}
	goto f
Y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21920
	cN = m.G12
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, Q+104287, b)
	a = m.M
	goto c
r:
	if l2 < 3 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	d = N
	ad = P
	ay = O
	goto Z
ac:
	cR = m.G9
	if k == cR {
		goto u
	}
	cS = m.G10
	if k == cS {
		goto u
	}
	cT = m.G5
	if k != cT {
		goto ah
	}
u:
	cU = m.G9
	aL = base.B2i32(k == cU)
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aL != 0 {
		i = 0
		goto w
	}
	ae = 0
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[162])))
	j = Fn11351(m, cW, ae, ae)
	a = m.M
	if j != 0 {
		goto aj
	}
	f = 474
	g = ae
	h = 0
	goto a
x:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	f = ch
	g = ci
	h = cj
	goto a
d:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		f = w
		g = x
		h = y
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		f = w
		g = x
		h = y
		goto a
	}
	cg = v
	ch = w
	ci = x
	cj = y
	goto x
ah:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto ai
	}
	v = k
	w = 471
	x = 0
	y = aJ
	goto d
e:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		f = E
		g = F
		h = G
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd == 0 {
		cg = D
		ch = E
		ci = F
		cj = G
		goto x
	}
	f = E
	g = F
	h = G
	goto a
y:
	f = 476
	g = aV
	h = j
	goto a
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
ak:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	c = m.Env.PyObject_VectorcallMethod(m, df, b+52, int32(-2147483647), ag)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c != 0 {
		goto al
	}
	f = 477
	g = ag
	h = i
	goto a
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
am:
	cX = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[163])))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aQ == 0 {
		goto an
	}
	cZ = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	B = cZ
ao:
	if B != 0 {
		goto ap
	}
	D = j
	E = 475
	F = 0
	G = j
	goto e
an:
	c0 = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	B = c0
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	U = m.Env.PyObject_VectorcallMethod(m, c2, b+52, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	aV = 0
	if U == 0 {
		f = 475
		g = aV
		h = j
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	aY = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[156])))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[165])))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c3, af, c4)
	a = m.M
	if H == 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		n = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ + 1
	n = H
D:
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[159])))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if a3 == 0 {
		goto ar
	}
	da = m.G9
	db = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, n, a2, da)
	a = m.M
	a4 = db
as:
	a5 = 0
	if a5 <= a4 {
		goto at
	}
	v = n
	w = 476
	x = a5
	y = j
	goto d
aq:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto au
	}
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a0, c6)
	a = m.M
	if c7 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a1 = Fn11367(m, af)
	a = m.M
	if a1 == 0 {
		goto y
	}
	n = a1
	goto D
ar:
	dc = m.G9
	dd = m.Env.PyObject_SetAttr(m, n, a2, dc)
	a = m.M
	a4 = dd
	goto as
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	i = j
	goto w
al:
	bb = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[156])))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[161])))
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ah, dh)
	a = m.M
	if I == 0 {
		goto av
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		o = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	o = I
F:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G21
	if dl == dm {
		goto aw
	}
	bj = b + 56
	J = o
	bk = -2147483646
	C = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	bl = 0
	s = Fn11362(m, J, bj, bk, bl)
	a = m.M
	if C == bl {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if s == 0 {
		goto o
	}
	dn = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[166])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if br == 0 {
		goto ay
	}
	dp = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, s)
	a = m.M
	bs = dp
az:
	if 0 <= bs {
		goto aA
	}
	v = s
	w = 478
	x = c
	y = i
	goto d
o:
	f = 478
	g = c
	h = i
	goto a
av:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aB
	}
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bd, dj)
	a = m.M
	if dk == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	be = Fn11367(m, ah)
	a = m.M
	if be == 0 {
		goto o
	}
	o = be
	goto F
aw:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bj = b + 52
	J = ai
	bk = 3
	C = aj
	goto ax
ay:
	dq = m.Env.PyObject_SetAttr(m, c, bq, s)
	a = m.M
	bs = dq
	goto az
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	dr = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[167])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bw == 0 {
		goto aE
	}
	dt = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, ad)
	a = m.M
	bx = dt
aF:
	if 0 <= bx {
		goto aG
	}
	f = 479
	g = c
	h = i
	goto a
aE:
	du = m.Env.PyObject_SetAttr(m, c, bv, ad)
	a = m.M
	bx = du
	goto aF
aG:
	dv = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[168])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bz == 0 {
		goto aH
	}
	dx = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, l)
	a = m.M
	bA = dx
aI:
	if 0 <= bA {
		goto aJ
	}
	f = 480
	g = c
	h = i
	goto a
aH:
	dy = m.Env.PyObject_SetAttr(m, c, by, l)
	a = m.M
	bA = dy
	goto aI
aJ:
	dz = m.G9
	if e == dz {
		goto J
	}
	dA = m.G10
	if e == dA {
		goto J
	}
	dB = m.G5
	if e != dB {
		goto aK
	}
J:
	dC = m.G9
	bC = base.B2i32(e == dC)
aL:
	if bC == 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if bD < 1073741824 {
		al = e
		bF = bD
		goto K
	}
	p = e
L:
	dD = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[169])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bH == 0 {
		goto aN
	}
	dF = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, p)
	a = m.M
	bI = dF
aO:
	if 0 <= bI {
		goto aP
	}
	v = p
	w = 481
	x = c
	y = i
	goto d
aK:
	bB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aL
	}
	f = 481
	g = c
	h = i
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
	p = al
	goto L
aM:
	ak = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		p = ak
		goto L
	}
	al = ak
	bF = bE
	goto K
aN:
	dG = m.Env.PyObject_SetAttr(m, c, bG, p)
	a = m.M
	bI = dG
	goto aO
aP:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dH = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[162])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if bM == 0 {
		goto aQ
	}
	dJ = m.G9
	dK = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, dJ)
	a = m.M
	bN = dK
aR:
	if 0 <= bN {
		goto aS
	}
	f = 482
	g = c
	h = i
	goto a
aQ:
	dL = m.G9
	dM = m.Env.PyObject_SetAttr(m, c, bL, dL)
	a = m.M
	bN = dM
	goto aR
aS:
	dN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[170])))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bP == 0 {
		goto aT
	}
	dP = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	q = dP
aU:
	if q != 0 {
		goto aV
	}
	f = 483
	g = c
	h = i
	goto a
aT:
	dQ = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	q = dQ
	goto aU
aV:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	if bR == 0 {
		goto aW
	}
	t = m.T0[bR].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if t != 0 {
		goto aX
	}
	Fn11586(m)
	a = m.M
aY:
	v = q
	w = 483
	x = c
	y = i
	goto d
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	d9 = m.G1
	ea = m.G12
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+26848, b+32)
	a = m.M
	goto aY
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	dR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[171])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dS)+76))
	if bV == 0 {
		goto aZ
	}
	dT = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, c, bU, t)
	a = m.M
	bW = dT
a0:
	if 0 <= bW {
		goto a1
	}
	D = t
	E = 483
	F = c
	G = i
	goto e
aZ:
	dU = m.Env.PyObject_SetAttr(m, c, bU, t)
	a = m.M
	bW = dU
	goto a0
a1:
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	dV = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[172])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b0 == 0 {
		goto a2
	}
	dX = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	u = dX
a3:
	if u != 0 {
		goto a4
	}
	f = 484
	g = c
	h = i
	goto a
a2:
	dY = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	u = dY
	goto a3
a4:
	dZ = m.Env.PyObject_SetItem(m, u, d, c)
	a = m.M
	if !(0 <= dZ) {
		D = u
		E = 484
		F = c
		G = i
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[165])))
	r = Fn11353(m, d1)
	a = m.M
	if r == 0 {
		f = 485
		g = c
		h = i
		goto a
	}
	d2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[173])))
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if b4 == 0 {
		goto a5
	}
	d4 = m.G9
	d5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, r, b3, d4)
	a = m.M
	b5 = d5
a6:
	if 0 <= b5 {
		goto a7
	}
	D = r
	E = 485
	F = c
	G = i
	goto e
a5:
	d6 = m.G9
	d7 = m.Env.PyObject_SetAttr(m, r, b3, d6)
	a = m.M
	b5 = d7
	goto a6
a7:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		cb = b8
		goto a8
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 + 1
	cb = ca
a8:
	K = c
	V = cb
	L = i
	goto ad
}
func Fn11594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, di, b, dj, aD, aE, ba, aF, dk, dl, u, U, dm, dn, do, V int32
	var bb, G, W, c, X, dp, dq, dr, bc, bd, be, ds, bf, dt, bg, du int32
	var dv, e, aG, dw, bh, dx, dy, dz, bi, dA, dB, bj, dC, bk, bl, bm int32
	var bn, v, aH, bo, dD, dE, aI, aJ, bp, bq, dF, Y, Z, H, aK, aL int32
	var l, br, bs, bt, bu, aa, g, h, dG, w, bv, bw, bx, j, by, bz int32
	var dH, bA, dI, bB, dJ, dK, i, dL, dM, dN, dO, bC, bD, bE, bF, bG int32
	var n, bH, bI, dP, aM, dQ, dR, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var aN, I, dS, dT, dU, dV, E, dW, o, bS, dX, dY, ab, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, p, aO, b5, b6, dZ, b7, ac int32
	var b8, x, y, aP, b9, d0, d, ca, cb, d1, d2, cc, cd, ad, ce, d3 int32
	var cf, aQ, cg, ch, J, d4, d5, d6, d7, aR, ci, cj, d8, d9, ea, ae int32
	var ck, aS, cl, cm, aT, cn, aU, aV, co, cp, f, cq, cr, aW, eb, aX int32
	var z, K, cs, ct, cu, ec, cv, cw, ed, ee, ef, eg, eh, cx, cy, k int32
	var F, cz, cA, cB, cC, ei, aY, cD, ej, ek, aZ, cE, af, el, em, L int32
	var a0, a1, N, cF, cG, cH, cI, cJ, cK, ag, cL, ah, ai, aj, ak, al int32
	var am, an, ao, cM, cN, ap, A, aq, ar, cO, cP, a2, a3, as, at, cQ int32
	var cR, B, O, cS, cT, C, D, cU, cV, cW, au, cX, cY, cZ, c0, c1 int32
	var a4, a5, a6, a7, a8, av, aw, ax, ay, az, c2, c3, q, r, s, t int32
	var aA, c4, c5, aB, c6, c7, c8, c9, da, db, P, Q, dc, R, S, dd int32
	var de, aC, df, dg, dh, T int32
	var en int64
	_, _, _, _, _, _ = do, dr, dz, d7, ea, ef
	a9 = 0
	di = m.G0
	b = di - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	dj = m.G1
	en = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	if l3 == a9 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto a
	}
	if aD == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 8291
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 104833
	dp = m.G12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, X+104287, b+64)
	a = m.M
a:
	dh = m.G1
	Fn11364(m, dh+8274, 536, dh+2380)
	a = m.M
	T = 0
d:
	m.G0 = b + 144
	return T
C:
	if S == 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dd {
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = de
	if de != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		T = R
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < df {
		T = R
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dg
	if dg != 0 {
		T = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	T = R
	goto d
c:
	dc = m.G1
	Fn11364(m, dc+8274, Q, dc+2380)
	a = m.M
	R = W
	S = P
	goto C
ad:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	ds = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[172])))
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bg == be {
		goto ae
	}
	du = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, G, bf)
	a = m.M
	e = du
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	aG = 0
	if e == aG {
		goto D
	}
	dw = m.G5
	if e != dw {
		goto ag
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 16426
	dx = m.G4
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, bh+104538, b)
	a = m.M
	C = 0
	D = aG
b:
	cU = 0
	cV = C
	cW = D
	au = c
	cX = 539
	cY = cU
	cZ = cU
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	a4 = cV
	a5 = cW
	a6 = cX
	a7 = cY
	a8 = cZ
ai:
	if a4 == 0 {
		q = a5
		r = a6
		s = a7
		t = a8
		goto e
	}
	av = a4
	aw = a5
	ax = a6
	ay = a7
	az = a8
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c2 {
		q = aw
		r = ax
		s = ay
		t = az
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		q = aw
		r = ax
		s = ay
		t = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	q = aw
	r = ax
	s = ay
	t = az
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aB == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7
	if c7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if t == 0 {
		P = q
		Q = r
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		P = q
		Q = r
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = db
	if db != 0 {
		P = q
		Q = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	P = q
	Q = r
	goto c
ak:
	if u == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
n:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	c = m.Env.PyList_New(m, W)
	a = m.M
	if c != 0 {
		goto ad
	}
	P = 0
	Q = 539
	goto c
A:
	if l2 != 1 {
		goto ac
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bb + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	G = V
	goto n
B:
	aF = 0
	dk = m.G1
	dl = Fn11492(m, l3, l1+l2<<2, b+120, aF, b+116, l2, aD, dk+8291, aF)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dl < aF {
		goto ak
	}
	if l2 != 0 {
		G = u
		goto n
	}
	if u != 0 {
		G = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U + 8291
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 104833
	dm = m.G12
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, U+104287, b+96)
	a = m.M
	goto a
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ba {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ba + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto B
ae:
	dv = m.Env.PyObject_GetAttr(m, G, bf)
	a = m.M
	e = dv
	goto af
D:
	C = 0
	D = aG
	goto b
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G11
	dB = m.G1
	if bi == dA {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[155])))
	dC = m.G33
	if bi != dC {
		goto ao
	}
an:
	bk = m.Env.PyDict_Size(m, e)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl <= 1073741823 {
		goto ap
	}
	H = e
	aK = 1
	aL = bk
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	if H == 0 {
		goto D
	}
	l = H
	br = aK
	bs = aL
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	g = aa
	h = aa
H:
	dG = Fn11531(m, l, bs, b+140, b+132, b+136, br)
	a = m.M
	switch dG + 1 {
	case 0:
		a2 = g
		a3 = h
		goto I
	case 1:
		goto ar
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if g == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if h == bx {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	dH = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[162])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bB == 0 {
		goto as
	}
	dJ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, j, bA)
	a = m.M
	i = dJ
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	if i == 0 {
		goto q
	}
	dL = m.G9
	if i == dL {
		goto J
	}
	dM = m.G10
	if i == dM {
		goto J
	}
	dN = m.G5
	if i != dN {
		goto au
	}
J:
	dO = m.G9
	bD = base.B2i32(i == dO)
av:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	if bD == bG {
		g = w
		h = j
		goto H
	}
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	if n == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = j
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP <= aM {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dQ+aM<<2))) = n
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g = w
	h = j
	goto H
L:
	l = v
	br = bn
	bs = 0
	goto aq
ao:
	if bj == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	bn = 0
	v = m.Env.PyObject_VectorcallMethod(m, bj, b+120, int32(-2147483647), bn)
	a = m.M
	if v != 0 {
		goto aB
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aH
	C = aH
	D = aH
	goto b
ap:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + bm
	H = e
	aK = bm
	aL = bk
	goto F
f:
	H = Y
	aK = 0
	aL = Z
	goto F
aA:
	dF = m.Env.PyObject_GetIter(m, e)
	a = m.M
	Y = dF
	Z = 0
	goto f
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dD = m.G31
	if bo == dD {
		goto L
	}
	dE = m.G32
	if bo == dE {
		goto L
	}
	aI = m.Env.PyObject_GetIter(m, v)
	a = m.M
	aJ = 0
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		Y = aI
		Z = aJ
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		Y = aI
		Z = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	Y = aI
	Z = aJ
	goto f
g:
	O = 0
	if B == O {
		C = l
		D = O
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		C = l
		D = O
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		C = l
		D = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = l
	D = O
	goto b
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cQ {
		B = at
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cR
	if cR != 0 {
		B = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = at
	goto g
I:
	if a2 == 0 {
		B = a3
		goto g
	}
	as = a2
	at = a3
	goto M
q:
	a2 = w
	a3 = j
	goto I
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aC:
	aN = 0
	I = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[176])))
	E = Fn11358(m, I+855632, aN, dS, aN, dT, dU, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	if E != 0 {
		goto aD
	}
	av = c
	aw = c
	ax = 540
	ay = aN
	az = 0
	goto aj
as:
	dK = m.Env.PyObject_GetAttr(m, j, bA)
	a = m.M
	i = dK
	goto at
au:
	bC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bC < 0 {
		goto q
	}
	bD = bC
	goto av
ay:
	dR = m.Env.PyList_Append(m, c, n)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	if dR == 0 {
		goto az
	}
	as = w
	at = j
	goto M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dW = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	if o == 0 {
		b0 = c
		goto aE
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bS + 1
aF:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[178])))
	ab = m.Env.PyObject_VectorcallMethod(m, dY, b+120, int32(-2147483647), o)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ab != 0 {
		goto aG
	}
	b0 = bX
aE:
	b1 = 0
	a4 = b0
	a5 = c
	a6 = 540
	a7 = b1
	a8 = b1
	goto ai
aG:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	b4 = 0
	p = m.Env.PyList_New(m, b4)
	a = m.M
	if p == 0 {
		q = c
		r = 541
		s = b4
		t = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		b6 = aO
		goto aH
	}
	b5 = aO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	b6 = b5
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= dZ {
		goto aI
	}
	b7 = 0
	L = b7
	a0 = c
	a1 = b6
	N = b7
aJ:
	if 1073741823 < a1 {
		goto T
	}
	cF = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cG
	if L == cG {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if N == 0 {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	R = p
	S = c
	goto C
h:
	if A == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	cV = ap
	cW = c
	au = p
	cX = 541
	cY = aq
	cZ = ar
	goto ah
U:
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		ap = ak
		A = am
		aq = an
		ar = ao
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		ap = ak
		A = am
		aq = an
		ar = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ap = ak
	A = am
	aq = an
	ar = ao
	goto h
w:
	if x == 0 {
		ap = ah
		A = y
		aq = ai
		ar = aj
		goto h
	}
	ak = ah
	al = x
	am = y
	an = ai
	ao = aj
	goto U
i:
	cL = 0
	ah = cL
	ai = ag
	aj = cL
	goto w
aI:
	ac = 0
	b8 = c
	x = ac
	y = ac
	aP = ac
	b9 = ac
aK:
	d0 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	d = *(*int32)(unsafe.Add(a, uint32(d0+aP)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G31
	if cb == d1 {
		goto aM
	}
	d2 = m.G32
	if cb != d2 {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cc != 2 {
		J = cc
		goto V
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		cf = cd
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = d3
aO:
	aQ = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cg <= 1073741823 {
		cm = ad
		aT = aQ
		cn = cg
		goto W
	}
	aU = ad
	aV = aQ
X:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	k = aU
	F = aV
x:
	if x == 0 {
		goto y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		goto z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ei = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ei <= aY {
		goto aP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cD + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aY + 1
	ej = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(ej+aY<<2))) = k
aR:
	cE = b9 + 1
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	el = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cE < el {
		b8 = af
		x = k
		y = F
		aP = aP + 4
		b9 = cE
		goto aK
	}
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	L = k
	a0 = af
	a1 = em
	N = F
	goto aJ
aN:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aS
	}
	ag = 0
	goto i
W:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn + 1
	aU = cm
	aV = aT
	goto X
aT:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck + 1
aU:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741824 <= cl {
		aU = ae
		aV = aS
		goto X
	}
	cm = ae
	aT = aS
	cn = cl
	goto W
V:
	if J < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d4 = m.G1
	d5 = m.G22
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, d4+104371, b+16)
	a = m.M
	ag = 0
	goto i
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ch == 2 {
		goto aT
	}
	J = ch
	goto V
aV:
	aR = 0
	if J < aR {
		ag = aR
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	ci = m.G1
	if J == 1 {
		goto aW
	}
	cj = 21920
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ci+45284, b+32)
	a = m.M
	ag = aR
	goto i
aW:
	cj = 104833
	goto aX
aS:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(eb)+112))
	z = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == aW {
		cs = aW
		goto aY
	}
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if K != 0 {
		goto aZ
	}
	cs = 1
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	ec = Fn11532(m)
	a = m.M
	if ec != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	cv = m.G1
	if z != 0 {
		goto a1
	}
	cw = 21920
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv + cw
	ed = m.G22
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, cv+45284, b+48)
	a = m.M
a0:
	ah = z
	ai = 0
	aj = 0
	goto w
aZ:
	eg = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eh = Fn11535(m, eg)
	a = m.M
	if eh < 0 {
		ah = z
		ai = K
		aj = f
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		k = z
		F = K
		goto x
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		k = z
		F = K
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = z
	F = K
	goto x
a1:
	cw = 104833
	goto a2
aP:
	ek = m.Env.PyList_Append(m, p, k)
	a = m.M
	if ek == 0 {
		goto aR
	}
	aZ = 0
	ak = aZ
	al = k
	am = F
	an = aZ
	ao = aZ
	goto U
}
func Fn11946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, az, cK, P, aA, ae, aB, af, aC, cL, cM, ag, aD, ah, aE int32
	var Q, cN, cO, cP, cQ, cR, aF, ai, aj, aG, cS, aH, aI, ak, D, E int32
	var cT, cU, cV, cW, aJ, c, e, aK, cX, aL, cY, aM, cZ, c0, h, c1 int32
	var c2, c3, c4, aN, aO, aP, aQ, aR, aS, c5, c6, R, c7, c8, J, al int32
	var aT, aU, am, c9, da, db, dc, aV, aW, aX, F, aY, aZ, dd, a0, de int32
	var a1, df, dg, an, d, o, dh, a2, di, a3, dj, dk, y, z, a4, a5 int32
	var dl, a6, dm, a7, dn, do, a8, a9, ba, bb, bc, dp, ao, dq, K, bd int32
	var be, dr, ds, dt, bf, p, q, bg, l, du, bh, dv, bi, dw, dx, G int32
	var dy, dz, ap, aq, bj, bk, bl, bm, L, bn, H, bo, A, bp, bq, br int32
	var bs, bt, bu, dA, bv, dB, bw, dC, dD, bx, by, bz, bA, dE, bB, dF int32
	var bC, dG, dH, i, dI, dJ, dK, dL, bD, bE, bF, bG, bH, dM, bI, dN int32
	var bJ, dO, dP, j, bK, bL, dQ, dR, n, bM, ar, bN, bO, bP, bQ, bR int32
	var dS, bS, dT, bT, dU, dV, r, bU, as, bV, I, B, bW, bX, bY, bZ int32
	var dW, b0, dX, b1, dY, dZ, b2, b3, b4, v, d0, b5, d1, b6, d2, d3 int32
	var k, b7, b8, d4, d5, S, b9, at, ca, cb, cc, cd, ce, cf, cg, T int32
	var U, V, ch, ci, s, t, w, u, cj, ck, cl, cm, cn, co, cp, f int32
	var g, cq, cr, au, W, av, cs, ct, cu, cv, aw, d6, ax, X, Y, ay int32
	var cw, cx, C, x, cy, cz, Z, cA, cB, aa, cC, cD, N, ab, d7, d8 int32
	var d9, ac, cE, cF, ad, cG, cH, cI, O int32
	var ea int64
	_, _ = cP, d9
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	az = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	ea = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto q
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto r
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21920
	cN = m.G12
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, Q+104287, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		goto j
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	cI = m.G1
	Fn11626(m, cI+51216, 1351, cI+2932)
	a = m.M
	O = 0
g:
	m.G0 = b + 80
	return O
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 21920
	d7 = m.G12
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ab+104287, b+32)
	a = m.M
	goto e
V:
	N = D + 2
	goto d
W:
	N = D + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
X:
	cX = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[181])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aM == 0 {
		goto Y
	}
	cZ = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cZ
Z:
	if h != 0 {
		goto aa
	}
	p = e
	q = 1352
b:
	bg = m.G1
	Fn11626(m, bg+51216, q, bg+2932)
	a = m.M
	cx = p
ab:
	C = cx
	x = 0
i:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cA {
		goto k
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB
	if cB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		O = x
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		O = x
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		O = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = x
	goto g
t:
	aF = (2 - l2) & 3
	if aF == 0 {
		ak = l2
		goto ac
	}
	ai = l2
	aj = b + 56 + l2<<2
	aG = aF
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cS == 0 {
		N = ai
		goto d
	}
	aH = ai + 1
	aI = aG + -1
	if aI != 0 {
		ai = aH
		aj = aj + 4
		aG = aI
		goto ad
	}
	ak = aH
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = ak
	E = b + 56 + ak<<2
ae:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if cT == 0 {
		N = D
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if cU != 0 {
		goto af
	}
	N = D + 1
	goto d
S:
	cQ = m.G1
	cR = Fn11780(m, l3, aA, b+64, b+56, l2, P, cQ+51423)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto t
q:
	if l2 != 2 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto h
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	cL = m.G1
	cM = Fn11780(m, l3, aA, b+64, b+56, l2, P, cL+51423)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto r
af:
	cV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cV == 0 {
		goto V
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if cW == 0 {
		goto W
	}
	aJ = D + 4
	if aJ != 2 {
		D = aJ
		E = E + 16
		goto ae
	}
	goto h
Y:
	c0 = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = c0
	goto Z
u:
	if 1073741823 < ax {
		C = X
		x = Y
		goto i
	}
	cw = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cw
	if cw != 0 {
		C = X
		x = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	C = X
	x = Y
	goto i
v:
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = d6
	X = cv
	Y = 0
	ay = aw
	goto u
w:
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto x
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cu = m.G1
	Fn11626(m, cu+51216, cr, cu+2932)
	a = m.M
	if av == 0 {
		cx = au
		goto ab
	}
	cv = au
	aw = av
	goto v
a:
	cq = m.G1
	Fn11626(m, cq+51216, g, cq+2932)
	a = m.M
	cv = f
	aw = o
	goto v
y:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	f = cn
	g = cp
	goto a
c:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if t == 0 {
		f = s
		g = u
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		f = s
		g = u
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		f = s
		g = u
		goto a
	}
	cn = s
	co = t
	cp = u
	goto y
l:
	du = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[182])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bi == 0 {
		goto ak
	}
	dw = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	G = dw
al:
	if G != 0 {
		goto am
	}
	T = d
	U = l
	V = 1363
an:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		f = T
		g = V
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		f = T
		g = V
		goto a
	}
	cn = T
	co = U
	cp = V
	goto y
aa:
	c1 = m.G9
	if h == c1 {
		goto A
	}
	c2 = m.G10
	if h == c2 {
		goto A
	}
	c3 = m.G5
	if h != c3 {
		goto ao
	}
A:
	c4 = m.G9
	aP = base.B2i32(h == c4)
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if aP == 0 {
		goto aq
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	R = 1353
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	J = Fn11635(m, c8, b+68, -2147483647)
	a = m.M
	if J == aS {
		p = e
		q = R
		goto b
	}
	al = 0
	Fn11676(m, J, al, al, al)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		p = e
		q = R
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		p = e
		q = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = e
	q = R
	goto b
ao:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ap
	}
	cr = 1352
	au = e
	W = h
	av = aN
	goto w
aq:
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+84))
	da = m.G36
	if am == da {
		goto C
	}
	if c9&134217728 != 0 {
		goto C
	}
	db = m.G36
	dc = m.Env.PyType_IsSubtype(m, am, db)
	a = m.M
	if dc == 0 {
		goto ar
	}
C:
	aV = 1357
	aW = m.Env.PyObject_Size(m, e)
	a = m.M
	if aW == -1 {
		p = e
		q = aV
		goto b
	}
	aX = m.Env.PyLong_FromSsize_t(m, aW)
	a = m.M
	if aX != 0 {
		d = e
		o = aX
		goto D
	}
	p = e
	q = aV
	goto b
as:
	p = F
	q = 1360
	goto b
D:
	dh = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[184])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if a3 == 0 {
		goto at
	}
	dj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	y = dj
au:
	if y != 0 {
		goto av
	}
	f = d
	g = 1361
	goto a
ar:
	F = m.Env.PyMemoryView_FromObject(m, e)
	a = m.M
	if F == 0 {
		p = e
		q = 1359
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	dd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[185])))
	de = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a1 == 0 {
		goto aw
	}
	df = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, F, a0)
	a = m.M
	an = df
ax:
	if an == 0 {
		goto as
	}
	d = F
	o = an
	goto D
aw:
	dg = m.Env.PyObject_GetAttr(m, F, a0)
	a = m.M
	an = dg
	goto ax
at:
	dk = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	y = dk
	goto au
av:
	z = Fn11827(m, y, o, 1)
	a = m.M
	if z == 0 {
		cr = 1361
		au = d
		W = y
		av = o
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dl = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[184])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dm)+76))
	if a7 == 0 {
		goto ay
	}
	dn = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, z)
	a = m.M
	a8 = dn
az:
	a9 = 0
	if a9 <= a8 {
		goto aA
	}
	s = d
	t = a9
	w = z
	u = 1361
	goto c
ay:
	do = m.Env.PyObject_SetAttr(m, c, a6, z)
	a = m.M
	a8 = do
	goto az
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	bc = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[186])))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[187])))
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ao, dq)
	a = m.M
	if K == 0 {
		goto aB
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		l = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
	l = K
	goto l
aB:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, be, ds)
	a = m.M
	if dt != 0 {
		goto aC
	}
	f = d
	g = 1363
	goto a
H:
	bf = Fn11645(m, ao)
	a = m.M
	if bf != 0 {
		l = bf
		goto l
	}
	f = d
	g = 1363
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ak:
	dx = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	G = dx
	goto al
am:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dz = m.G21
	if dy == dz {
		goto aD
	}
	L = l
	bn = b + 68
	H = 0
	bo = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	A = Fn11635(m, L, bn, bo)
	a = m.M
	if H == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if A != 0 {
		goto aF
	}
	f = d
	g = 1363
	goto a
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bj + 1
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bk + 1
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	L = ap
	bn = b + 64
	H = aq
	bo = 3
	goto aE
aF:
	dA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[182])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if bw == 0 {
		goto aI
	}
	dC = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, A)
	a = m.M
	bx = dC
aJ:
	by = 0
	if by <= bx {
		goto aK
	}
	s = d
	t = by
	w = A
	u = 1363
	goto c
aI:
	dD = m.Env.PyObject_SetAttr(m, c, bv, A)
	a = m.M
	bx = dD
	goto aJ
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	dE = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[188])))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bC == 0 {
		goto aL
	}
	dG = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	i = dG
aM:
	if i != 0 {
		goto aN
	}
	f = d
	g = 1364
	goto a
aL:
	dH = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	i = dH
	goto aM
aN:
	dI = m.G9
	if i == dI {
		goto M
	}
	dJ = m.G10
	if i == dJ {
		goto M
	}
	dK = m.G5
	if i != dK {
		goto aO
	}
M:
	dL = m.G9
	bF = base.B2i32(i == dL)
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if bF != 0 {
		goto aQ
	}
	v = d
n:
	d0 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[189])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b6 == 0 {
		goto aR
	}
	d2 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	k = d2
aS:
	b7 = 1367
	if k != 0 {
		goto aT
	}
	f = v
	g = b7
	goto a
aO:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aP
	}
	s = d
	t = bD
	w = i
	u = 1364
	goto c
aQ:
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[188])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bJ == 0 {
		goto aU
	}
	dO = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	j = dO
aV:
	bK = 1365
	if j == 0 {
		f = d
		g = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bL + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	n = m.Env.PyObject_VectorcallMethod(m, dR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto o
	}
	ar = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		bO = ar
		goto aX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN
aX:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if n == 0 {
		f = d
		g = bK
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	dS = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[191])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bT == 0 {
		goto aY
	}
	dU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	r = dU
aZ:
	if r != 0 {
		goto a0
	}
	f = n
	g = 1366
	goto a
aU:
	dP = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	j = dP
	goto aV
aY:
	dV = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	r = dV
	goto aZ
a0:
	bU = 0
	as = 1366
	bV = m.Env.PyObject_Size(m, n)
	a = m.M
	if bV == -1 {
		s = n
		t = bU
		w = r
		u = as
		goto c
	}
	I = m.Env.PyLong_FromSsize_t(m, bV)
	a = m.M
	if I == 0 {
		s = n
		t = bU
		w = r
		u = as
		goto c
	}
	B = Fn11947(m, r, I)
	a = m.M
	if B == 0 {
		s = n
		t = I
		w = r
		u = as
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	dW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[191])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dX)+76))
	if b1 == 0 {
		goto a1
	}
	dY = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, c, b0, B)
	a = m.M
	b2 = dY
a2:
	if 0 <= b2 {
		goto a3
	}
	T = n
	U = B
	V = 1366
	goto an
a1:
	dZ = m.Env.PyObject_SetAttr(m, c, b0, B)
	a = m.M
	b2 = dZ
	goto a2
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		v = n
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		v = n
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto n
aR:
	d3 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	k = d3
	goto aS
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	S = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483646), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto p
	}
	at = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		cb = at
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca
a5:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if S == 0 {
		f = v
		g = b7
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(cf <= 1073741823) {
		C = v
		x = o
		goto i
	}
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	ax = cg
	X = v
	Y = o
	ay = o
	goto u
}
func Fn12363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, aL, cK, V, aM, aj, aN, ak, aO, cL, cM, al, aP, am, aQ int32
	var W, cN, cO, cP, cQ, cR, aR, an, ao, aS, cS, aT, aU, ap, x, y int32
	var cT, cU, cV, cW, aV, f, aW, aq, aX, cX, cY, c, aY, aZ, cZ, c0 int32
	var c1, c2, a0, a1, u, a2, a3, c3, ar, c4, E, a4, a5, c5, c6, c7 int32
	var a6, l, c8, a7, c9, a8, da, db, j, a9, ba, bb, bc, dc, dd, F int32
	var bd, be, de, df, as, at, bf, bg, bh, bi, bj, z, G, bk, p, bl int32
	var bm, bn, bo, bp, bq, dg, br, dh, bs, di, dj, g, bt, bu, dk, bv int32
	var dl, bw, au, dm, dn, bx, do, dp, dq, dr, by, d, bz, bA, bB, bC int32
	var ds, av, dt, H, bD, bE, du, dv, dw, bF, n, dx, bG, dy, bH, dz int32
	var dA, q, bI, bJ, dB, bK, dC, bL, dD, dE, v, bM, e, bN, bO, bP int32
	var bQ, aw, dF, bR, bS, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var X, dR, Y, ax, bT, k, bU, dS, dT, dU, bV, I, bW, bX, bY, dV int32
	var dW, r, bZ, b0, b1, b2, b3, b4, dX, b5, dY, b6, dZ, d0, h, b7 int32
	var b8, d1, b9, d2, ca, ay, d3, d4, az, cb, d5, d6, d7, d8, cc, cd int32
	var A, ce, cf, J, K, L, N, cg, ch, ci, cj, ck, B, C, D, cl int32
	var aA, aB, aC, aD, aE, aF, cm, aG, aH, aI, aJ, aK, cn, co, O, P int32
	var Q, w, cp, cq, Z, aa, ab, cr, cs, R, S, s, t, ct, cu, ac int32
	var ad, cv, cw, cx, cy, i, cz, o, ae, cA, cB, af, cC, cD, T, ag int32
	var d9, ea, eb, ah, cE, cF, ai, cG, cH, cI, U int32
	var ec int64
	_, _ = cP, eb
	cJ = m.G0
	b = cJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aL = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	if l3 == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto e
	}
	if V == 0 {
		goto s
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 63736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 21920
	cN = m.G12
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, W+104287, b)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto k
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cI = m.G1
	Fn12266(m, cI+63669, 66, cI+2566)
	a = m.M
	U = 0
g:
	m.G0 = b + 96
	return U
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 63736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 21920
	d9 = m.G12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ag+104287, b+32)
	a = m.M
	goto e
ad:
	T = x + 2
	goto b
ae:
	T = x + 3
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
af:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if c != 0 {
		goto ag
	}
	i = 70
a:
	cz = m.G1
	Fn12266(m, cz+63669, i, cz+2566)
	a = m.M
	o = 0
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		U = o
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		U = o
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		U = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	U = o
	goto g
v:
	aR = (2 - l2) & 3
	if aR == 0 {
		ap = l2
		goto ah
	}
	an = l2
	ao = b + 56 + l2<<2
	aS = aR
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cS == 0 {
		T = an
		goto b
	}
	aT = an + 1
	aU = aS + -1
	if aU != 0 {
		an = aT
		ao = ao + 4
		aS = aU
		goto ai
	}
	ap = aT
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = ap
	y = b + 56 + ap<<2
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if cT == 0 {
		T = x
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cU != 0 {
		goto ak
	}
	T = x + 1
	goto b
aa:
	cQ = m.G1
	cR = Fn12352(m, l3, aM, b+80, b+56, l2, V, cQ+63736)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto v
s:
	if l2 != 2 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto h
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	cL = m.G1
	cM = Fn12352(m, l3, aM, b+80, b+56, l2, V, cL+63736)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto t
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cV == 0 {
		goto ad
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cW == 0 {
		goto ae
	}
	aV = x + 4
	if aV != 2 {
		x = aV
		y = y + 16
		goto aj
	}
	goto h
ag:
	cZ = m.G9
	if c == cZ {
		goto w
	}
	c0 = m.G10
	if c == c0 {
		goto w
	}
	c1 = m.G5
	if c != c1 {
		goto ap
	}
w:
	c2 = m.G9
	a1 = base.B2i32(c == c2)
aq:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 != 0 {
		goto ar
	}
	if 1073741823 < u {
		goto x
	}
	a2 = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[197])))
	ar = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[198])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ar, c4)
	a = m.M
	if E == 0 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		l = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
	l = E
y:
	c8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[199])))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a8 == 0 {
		goto at
	}
	da = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	j = da
au:
	if j != 0 {
		goto av
	}
	Z = 71
	aa = 0
	ab = l
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		R = Z
		S = aa
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		R = Z
		S = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = Z
	S = aa
m:
	if S == 0 {
		i = R
		goto a
	}
	s = R
	t = S
d:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		i = s
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu == 0 {
		cx = s
		cy = t
		goto z
	}
	i = s
	goto a
z:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	i = cx
	goto a
A:
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		i = ac
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		i = ac
		goto a
	}
	cx = ac
	cy = ad
	goto z
ap:
	a0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a0 {
		a1 = a0
		goto aq
	}
	ac = 70
	ad = c
	goto A
ar:
	if 1073741823 < u {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		o = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = c
	goto c
as:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto B
	}
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a5, c6)
	a = m.M
	if c7 != 0 {
		goto ax
	}
	i = 71
	goto a
B:
	a6 = Fn12269(m, ar)
	a = m.M
	if a6 != 0 {
		l = a6
		goto y
	}
	i = 71
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
at:
	db = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	j = db
	goto au
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
ay:
	bc = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	F = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if F == 0 {
		s = 71
		t = j
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = m.G21
	if de == df {
		goto az
	}
	bj = b + 84
	z = 0
	G = j
	bk = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	p = Fn12291(m, G, bj, bk)
	a = m.M
	if z == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if p != 0 {
		goto aB
	}
	i = 71
	goto a
az:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bj = b + 80
	z = at
	G = as
	bk = 2
	goto aA
aB:
	dg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[201])))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bs == 0 {
		goto aE
	}
	di = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, p, br)
	a = m.M
	g = di
aF:
	if g != 0 {
		goto aG
	}
	K = p
	L = 72
	N = 0
i:
	cg = 0
	aB = K
	aC = L
	aD = N
	aE = cg
	aF = cg
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cm {
		O = aC
		P = aD
		Q = aE
		w = aF
		goto o
	}
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	cn = cm
aI:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = co
	if co != 0 {
		O = aH
		P = aI
		Q = aJ
		w = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	O = aH
	P = aI
	Q = aJ
	w = aK
o:
	if w == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if Q == 0 {
		R = O
		S = P
		goto m
	}
	Z = O
	aa = P
	ab = Q
	goto aw
aE:
	dj = m.Env.PyObject_GetAttr(m, p, br)
	a = m.M
	g = dj
	goto aF
j:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		O = 73
		P = B
		Q = C
		w = D
		goto o
	}
	aA = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		aG = d
		aH = 73
		aI = B
		aJ = C
		aK = D
		cn = aA
		goto aI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = d
	aC = 73
	aD = B
	aE = C
	aF = D
	goto aH
H:
	ck = 0
	B = ck
	C = ck
	D = cj
	goto j
I:
	cj = 0
	goto H
J:
	ci = 0
	B = ch
	C = ci
	D = ci
	goto j
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	dk = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[202])))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bw == 0 {
		goto aJ
	}
	au = 72
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+11065)
	a = m.M
	if dn != 0 {
		s = au
		t = g
		goto d
	}
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, g, bv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bx != 0 {
		d = bx
		goto L
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		s = au
		t = g
		goto d
	}
	dp = m.G1
	dq = m.G19
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+43629)
	a = m.M
	s = au
	t = g
	goto d
L:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aK:
	bC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[197])))
	av = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[198])))
	dt = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, ds, av, dt)
	a = m.M
	if H == 0 {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		n = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	n = H
N:
	dx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[199])))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bH == 0 {
		goto aM
	}
	dz = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	q = dz
aN:
	if q == 0 {
		ch = n
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	dB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[203])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bL == 0 {
		goto aO
	}
	dD = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, aq, bK)
	a = m.M
	v = dD
aP:
	if v != 0 {
		goto aQ
	}
	bM = 0
	B = bM
	C = q
	D = bM
	goto j
aJ:
	by = m.Env.PyObject_Call(m, g, bv, int32(0))
	a = m.M
	if by != 0 {
		d = by
		goto L
	}
	s = 72
	t = g
	goto d
aL:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aR
	}
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bE, dv)
	a = m.M
	if dw == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bF = Fn12269(m, av)
	a = m.M
	if bF == 0 {
		goto I
	}
	n = bF
	goto N
aM:
	dA = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	q = dA
	goto aN
aO:
	dE = m.Env.PyObject_GetAttr(m, aq, bK)
	a = m.M
	v = dE
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	e = Fn12291(m, q, b+84, -2147483647)
	a = m.M
	if e == 0 {
		B = v
		C = q
		D = 0
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = m.G27
	if aw != dF {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR <= 1073741823 {
		goto aT
	}
	k = e
q:
	bU = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	I = Fn12360(m, b+80, dU+4, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if I == 0 {
		ch = k
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	bY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	r = m.Env.PyObject_VectorcallMethod(m, dW, b+68, int32(-2147483645), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if r != 0 {
		goto aU
	}
	i = 73
	goto a
V:
	if 1073741823 < ax {
		k = Y
		goto q
	}
	bT = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		k = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = Y
	goto q
aS:
	dG = m.G28
	if aw != dG {
		goto aV
	}
	dH = m.G28
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = dJ
W:
	if X == 0 {
		cj = e
		goto H
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	ax = dR
	goto V
aT:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	Y = e
	ax = bS
	goto V
aV:
	dK = m.G29
	if aw == dK {
		dL = m.G29
		dM = *(*int32)(unsafe.Add(a, uint32(dL)+44))
		dN = m.T0[dM].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = dN
		goto W
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[207])))
	dQ = m.Env.PyObject_Format(m, e, dP)
	a = m.M
	X = dQ
	goto W
aU:
	dX = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[201])))
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b6 == 0 {
		goto aW
	}
	dZ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, r, b5)
	a = m.M
	h = dZ
aX:
	if h != 0 {
		goto aY
	}
	ac = 74
	ad = r
	goto A
aW:
	d0 = m.Env.PyObject_GetAttr(m, r, b5)
	a = m.M
	h = d0
	goto aX
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	d1 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[208])))
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d2)+64))
	if ca == 0 {
		goto aZ
	}
	ay = 74
	d3 = m.G1
	d4 = m.Env.Py_EnterRecursiveCall(m, d3+11065)
	a = m.M
	if d4 == 0 {
		goto a0
	}
	K = h
	L = ay
	N = 0
	goto i
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
	if J == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J
	if J != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	o = A
	goto c
aZ:
	cc = 0
	cd = m.Env.PyObject_Call(m, h, b9, cc)
	a = m.M
	if cd != 0 {
		A = cd
		goto Y
	}
	K = h
	L = 74
	N = cc
	goto i
a0:
	az = 0
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, h, b9, az)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb != 0 {
		A = cb
		goto Y
	}
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 != 0 {
		K = h
		L = ay
		N = az
		goto i
	}
	d6 = m.G1
	d7 = m.G19
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+43629)
	a = m.M
	K = h
	L = ay
	N = az
	goto i
}
