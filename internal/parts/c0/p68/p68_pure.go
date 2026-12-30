//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p67"
	"unsafe"
)

func Fn1685(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dB, b, aD, dC, aE, aF, a4, a5, dD, dE, a6, dF, a7, dG, a8 int32
	var aG, a9, dH, ba, dI, bb, aH, bc, dJ, bd, dK, be, aI, bf, dL, bg int32
	var dM, bh, aJ, bi, dN, bj, dO, dP, dQ, ae, dR, bk, dS, dT, dU, bl int32
	var dV, bm, dW, bn, af, dX, dY, dZ, ag, bo, bp, ah, bq, br, ai, bs int32
	var bt, aj, bu, bv, ak, bw, bx, by, t, c, aK, aL, d, bz, bA, d0 int32
	var aM, d1, I, bB, bC, d2, d3, d4, bD, u, bE, bF, bG, bH, bI, d5 int32
	var d6, d7, bJ, d8, aN, d9, J, bK, bL, ea, eb, ec, bM, bN, ed, aO int32
	var ee, K, bO, bP, ef, eg, eh, bQ, l, ei, ej, ek, bR, bS, el, bT int32
	var al, em, en, eo, bU, q, bV, ep, eq, er, bW, L, bX, bY, bZ, b0 int32
	var es, aP, et, N, b1, b2, eu, ev, ew, b3, b4, b5, ex, ey, O, b6 int32
	var b7, am, aQ, b8, b9, n, ez, eA, aR, aS, ca, cb, cc, cd, P, ce int32
	var cf, D, cg, ch, ci, cj, ck, e, cl, g, eB, eC, cm, cn, i, eD int32
	var co, aT, eE, eF, aU, cp, eG, eH, eI, eJ, cq, cr, an, cs, ct, cu int32
	var cv, f, eK, eL, eM, eN, cw, cx, eO, eP, eQ, eR, cy, cz, cA, eS int32
	var aV, eT, Q, cB, cC, eU, eV, eW, cD, v, cE, cF, cG, eX, cH, eY int32
	var cI, eZ, e0, h, e1, e2, cJ, cK, cL, e3, aW, ao, cM, E, cN, cO int32
	var j, cP, e4, aX, e5, R, cQ, cR, e6, e7, e8, cS, o, e9, fa, aY int32
	var aZ, cT, cU, cV, cW, w, F, cX, cY, fb, x, cZ, ap, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, r, S, c8, c9, G, H, da, db, dc, dd, y int32
	var z, s, A, B, C, de, df, aq, ar, as, at, au, dg, dh, T, U int32
	var V, W, X, Y, Z, aa, di, dj, ab, ac, av, dk, dl, a0, fc, aw int32
	var a1, ax, a2, dm, dn, p, k, do, dp, ay, dq, dr, az, ds, dt, aA int32
	var du, dv, aB, dw, dx, aC, dy, dz, ad int32
	var dA, fd, fe int64
	_ = dZ
	a3 = 0
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dA
	aD = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	fd = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fe
	if l3 == a3 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE <= -1 {
		goto b
	}
	if aE == 0 {
		goto A
	}
	if l2 != 1 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a4 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	a5 = 0
	dD = m.G1
	dE = Fn3632(m, l3, l1+l2<<2, b+64, b+32|4, a5, aE, dD+81499)
	a = m.M
	if dE < a5 {
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a6 != 0 {
		aG = a6
		goto aj
	}
	dF = m.G30
	a7 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < a7 {
		goto ak
	}
	dG = m.G30
	*(*int32)(unsafe.Add(a, uint32(dG))) = a7 + 1
ak:
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	aG = a8
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 0 {
		aH = a9
		goto al
	}
	dH = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ba {
		goto am
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = ba + 1
am:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	aH = bb
al:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bc != 0 {
		aI = bc
		goto an
	}
	dJ = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bd {
		goto ao
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bd + 1
ao:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	aI = be
an:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bf != 0 {
		t = aG
		c = aI
		aK = aH
		aL = bf
		goto C
	}
	dL = m.G31
	bg = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bg {
		goto ap
	}
	dM = m.G31
	*(*int32)(unsafe.Add(a, uint32(dM))) = bg + 1
ap:
	bh = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	t = aG
	c = aI
	aK = aH
	aL = bh
C:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aq:
	bA = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	aM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[4])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if I == 0 {
		goto ar
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		u = I
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
	u = I
D:
	bE = 0
	bF = m.Env.PyObject_IsInstance(m, d, u)
	a = m.M
	if bF != -1 {
		goto as
	}
	db = u
	dc = 1012
at:
	dd = 0
	y = dd
	z = c
	s = db
	A = dd
	B = bE
	C = dc
e:
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = df
	if df != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if A == 0 {
		T = y
		U = z
		V = B
		W = C
		goto j
	}
	aq = y
	ar = z
	as = A
	at = B
	au = C
au:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		T = aq
		U = ar
		V = at
		W = au
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		T = aq
		U = ar
		V = at
		W = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	T = aq
	U = ar
	V = at
	W = au
j:
	if T == 0 {
		ab = U
		ac = V
		av = W
		goto k
	}
	X = T
	Y = U
	Z = V
	aa = W
F:
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < di {
		ab = Y
		ac = Z
		av = aa
		goto k
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	if dj != 0 {
		ab = Y
		ac = Z
		av = aa
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	ab = Y
	ac = Z
	av = aa
k:
	dk = m.G1
	Fn3437(m, dk+81478, av, dk+1025)
	a = m.M
	if ac == 0 {
		dn = ab
		goto G
	}
	dl = ab
	a0 = ac
av:
	fc = *(*int32)(unsafe.Add(a, uint32(a0)))
	aw = dl
	a1 = fc
	ax = 0
	a2 = a0
aw:
	if 1073741823 < a1 {
		p = aw
		k = ax
		goto c
	}
	dm = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dm
	if dm != 0 {
		p = aw
		k = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	p = aw
	k = ax
c:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aB == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC == 0 {
		ad = k
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		ad = k
		goto f
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		ad = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ad = k
f:
	m.G0 = b + 96
	return ad
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ai == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aj == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ak == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	by = m.G1
	Fn3437(m, by+81478, 975, by+1025)
	a = m.M
	ad = 0
	goto f
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 81499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 123923
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, af+123345, b)
	a = m.M
	goto b
A:
	if l2 != 1 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	dN = m.G30
	bj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < bj {
		goto ay
	}
	dO = m.G30
	*(*int32)(unsafe.Add(a, uint32(dO))) = bj + 1
ay:
	dP = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP
	dQ = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if ae < 1073741824 {
		goto az
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dR
I:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = m.G31
	bl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bl {
		goto aA
	}
	dV = m.G31
	*(*int32)(unsafe.Add(a, uint32(dV))) = bl + 1
aA:
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	dW = m.G30
	bn = m.G5
	t = dW
	c = bn
	aK = bn
	aL = bm
	goto C
az:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	if ae == 1073741823 {
		goto I
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = ae + 2
	goto I
G:
	p = dn
	k = 0
	goto c
g:
	eK = m.G31
	if t == eK {
		goto J
	}
	eL = m.G30
	if t == eL {
		goto J
	}
	eM = m.G5
	if t != eM {
		goto aB
	}
J:
	eN = m.G31
	cx = base.B2i32(t == eN)
aC:
	if cx != 0 {
		goto aD
	}
	r = f
	S = c
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c8 <= 1073741823 {
		goto aE
	}
	p = S
	k = r
	goto c
u:
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = m.G21
	if eB != eC {
		goto aF
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		i = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	i = d
K:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if co == 0 {
		goto aG
	}
	aT = 1015
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+19374)
	a = m.M
	if eF == 0 {
		goto aH
	}
	y = 0
	z = c
	s = g
	A = i
	B = bE
	C = aT
	goto e
a:
	cl = m.G1
	Fn3437(m, cl+81478, e, cl+1025)
	a = m.M
	dn = c
	goto G
ar:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto L
	}
	d2 = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bC, d3)
	a = m.M
	if d4 != 0 {
		goto aI
	}
	e = 1012
	goto a
L:
	bD = Fn3440(m, aM)
	a = m.M
	if bD != 0 {
		u = bD
		goto D
	}
	e = 1012
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
as:
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if bF == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		p = c
		k = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
	p = c
	k = d
	goto c
aJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+87)))
	if d6&4 == 0 {
		goto aK
	}
	d7 = m.Env.PyObject_Size(m, d)
	a = m.M
	switch d7 + 1 {
	case 0:
		e = 1014
		goto a
	default:
	case 3:
		goto aL
	}
aK:
	bN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	ee = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aO, ee)
	a = m.M
	if K == 0 {
		goto aM
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		l = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bO + 1
	l = K
N:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+87)))
	if ej&24 != 0 {
		goto aN
	}
	ek = m.Env.PyObject_IsInstance(m, d, l)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if ek != 0 {
		goto h
	}
	el = m.G1
	bT = 1019
	al = m.Env.PyObject_Repr(m, d)
	a = m.M
	if al == 0 {
		e = bT
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[11])))
	en = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eo = m.G17
	if en == eo {
		q = al
		goto aO
	}
	bU = Fn3713(m, al, em)
	a = m.M
	if bU == 0 {
		e = bT
		goto a
	}
	q = bU
aO:
	bV = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	er = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	L = Fn3679(m, b+64, 3, er+32, bW<<25>>31+int32(uint32(bW)>>2)&7)
	a = m.M
	if L != 0 {
		goto aP
	}
	bX = 0
	aq = bX
	ar = c
	as = q
	at = bX
	au = 1019
	goto au
aL:
	bJ = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	aN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[7])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aN, d9)
	a = m.M
	if J == 0 {
		goto aQ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		g = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK + 1
	g = J
	goto u
aQ:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto P
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bL, eb)
	a = m.M
	if ec != 0 {
		goto aR
	}
	e = 1015
	goto a
P:
	bM = Fn3440(m, aN)
	a = m.M
	if bM != 0 {
		g = bM
		goto u
	}
	e = 1015
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aM:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto Q
	}
	ef = m.G11
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bP, eg)
	a = m.M
	if eh != 0 {
		goto aS
	}
	e = 1016
	goto a
Q:
	bQ = Fn3440(m, aO)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto N
	}
	e = 1016
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
v:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = m.G43
	if ez == eA {
		goto aT
	}
	P = n
	ce = b + 68
	cf = -2147483647
	D = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	cg = Fn3427(m, P, ce, cf)
	a = m.M
	if D == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ch {
		goto w
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	if ci != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if cg != 0 {
		f = cg
		goto g
	}
	e = 1017
	goto a
aP:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	O = Fn3427(m, ey, b+92, -2147483647)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	am = 1019
	if O == 0 {
		e = am
		goto a
	}
	aQ = 0
	Fn3472(m, O, aQ, aQ, aQ)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		e = am
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	e = am
	goto a
h:
	b0 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[3])))
	aP = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[6])))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aP, et)
	a = m.M
	if N == 0 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		n = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b1 + 1
	n = N
	goto v
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
aV:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto U
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, b2, ev)
	a = m.M
	if ew != 0 {
		goto aW
	}
	e = 1017
	goto a
U:
	b3 = Fn3440(m, aP)
	a = m.M
	if b3 != 0 {
		n = b3
		goto v
	}
	e = 1017
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aT:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
aX:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cb + 1
aY:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	P = aR
	ce = b + 64
	cf = 2
	D = aS
	goto aU
aF:
	cn = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if cn != 0 {
		i = cn
		goto K
	}
	db = g
	dc = 1015
	goto at
W:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		f = an
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		f = an
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = an
	goto g
aG:
	cq = 0
	cr = m.Env.PyObject_Call(m, g, i, cq)
	a = m.M
	if cr != 0 {
		an = cr
		goto W
	}
	y = 0
	z = c
	s = g
	A = i
	B = cq
	C = 1015
	goto e
aH:
	aU = 0
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, g, i, aU)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cp != 0 {
		an = cp
		goto W
	}
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		y = 0
		z = c
		s = g
		A = i
		B = aU
		C = aT
		goto e
	}
	eH = m.G1
	eI = m.G12
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+55649)
	a = m.M
	y = 0
	z = c
	s = g
	A = i
	B = aU
	C = aT
	goto e
d:
	da = m.G1
	Fn3437(m, da+81478, H, da+1025)
	a = m.M
	dl = G
	a0 = f
	goto av
aB:
	cw = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto aC
	}
	G = c
	H = 1021
	goto d
x:
	G = j
	H = 1025
	goto d
aZ:
	y = w
	z = j
	s = F
	A = 0
	B = f
	C = 1025
	goto e
aD:
	eO = m.G31
	if c == eO {
		goto Y
	}
	eP = m.G30
	if c == eP {
		goto Y
	}
	eQ = m.G5
	if c != eQ {
		goto a0
	}
Y:
	eR = m.G31
	cz = base.B2i32(c == eR)
a1:
	if cz == 0 {
		goto a2
	}
	j = c
i:
	cP = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[9])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aX, e5)
	a = m.M
	if R == 0 {
		goto a3
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		o = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ + 1
	o = R
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = m.G43
	if e9 == fa {
		goto a4
	}
	w = 0
	F = o
	cX = b + 64 | 4
	cY = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	fb = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[10])))
	if x == 0 {
		goto aZ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ + 1
a6:
	ap = m.Env.PyObject_Vectorcall(m, F, cX, cY, x)
	a = m.M
	if w == 0 {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c2 {
		goto aa
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c3
	if c3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	if ap == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		r = ap
		S = j
		goto t
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		r = ap
		S = j
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = ap
	S = j
	goto t
a0:
	cy = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= cy {
		cz = cy
		goto a1
	}
	G = c
	H = 1022
	goto d
a2:
	cA = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[7])))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aV, eT)
	a = m.M
	if Q == 0 {
		goto a7
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		v = Q
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB + 1
	v = Q
ac:
	cE = m.Env.PyObject_IsInstance(m, f, v)
	a = m.M
	if cE != -1 {
		goto a8
	}
	X = v
	Y = c
	Z = f
	aa = 1022
	goto F
a7:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ad
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cC, eV)
	a = m.M
	if eW != 0 {
		goto a9
	}
	G = c
	H = 1022
	goto d
ad:
	cD = Fn3440(m, aV)
	a = m.M
	if cD != 0 {
		v = cD
		goto ac
	}
	G = c
	H = 1022
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ae
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if cE == 0 {
		j = c
		goto i
	}
	eX = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[8])))
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cI == 0 {
		goto ba
	}
	eZ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, f, cH)
	a = m.M
	h = eZ
bb:
	if h != 0 {
		goto bc
	}
	G = c
	H = 1023
	goto d
ba:
	e0 = m.Env.PyObject_GetAttr(m, f, cH)
	a = m.M
	h = e0
	goto bb
bc:
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = m.G17
	if e1 != e2 {
		goto bd
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cJ <= 1073741823 {
		goto be
	}
	E = h
z:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		j = E
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		j = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = E
	goto i
af:
	if 1073741823 < aW {
		E = ao
		goto z
	}
	cM = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		E = ao
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = ao
	goto z
bd:
	cL = m.Env.PyObject_Str(m, h)
	a = m.M
	if cL != 0 {
		goto bf
	}
	X = h
	Y = c
	Z = f
	aa = 1023
	goto F
be:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cK
	aW = cK
	ao = h
	goto af
bf:
	e3 = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = e3
	ao = cL
	goto af
a3:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bg
	}
	e6 = m.G11
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cR, e7)
	a = m.M
	if e8 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cS = Fn3440(m, aX)
	a = m.M
	if cS == 0 {
		goto x
	}
	o = cS
	goto Z
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cT + 1
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cU + 1
bi:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	w = aZ
	F = aY
	cX = b + 64
	cY = 2
	goto a5
aE:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c9
	aw = S
	a1 = c9
	ax = r
	a2 = r
	goto aw
}
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, dq, b, d, dr, ds, ap, aT, dt, du, dv, dw, aU, aq, dx, aV int32
	var dy, dz, D, aW, aX, dA, aY, dB, ar, dC, O, aZ, a0, dD, dE, dF int32
	var a1, i, dG, dH, as, at, a2, a3, a4, a5, a6, v, E, a7, dI, dJ int32
	var P, a8, dK, a9, ba, au, bb, bc, bd, be, bf, Q, bg, bh, dL, bi int32
	var bj, w, dM, bk, bl, dN, dO, bm, c, bn, dP, bo, bp, x, av, bq int32
	var br, aw, dQ, ax, o, dR, aa, ay, bs, bt, bu, bv, R, bw, bx, by int32
	var bz, ab, ac, bA, bB, bC, bD, bE, bF, az, bG, bH, dS, aA, y, dT int32
	var bI, aB, bJ, aC, bK, dU, e, f, g, bL, dV, aD, dW, S, bM, bN int32
	var dX, dY, dZ, bO, j, d0, bP, d1, bQ, d2, d3, h, bR, bS, d4, bT int32
	var aE, d5, bU, d6, d7, k, bV, d8, bW, d9, bX, ea, eb, z, bY, bZ int32
	var ec, ed, ad, aF, b0, b1, b2, b3, T, F, b4, b5, G, b6, b7, b8 int32
	var b9, ca, cb, ee, cc, cd, ce, cf, ae, cg, ch, ci, cj, ck, cl, aG int32
	var cm, cn, U, p, V, W, co, cp, cq, cr, cs, ct, ef, cu, eg, cv int32
	var eh, ei, ej, cw, ek, el, em, en, H, cx, cy, cz, cA, eo, ep, aH int32
	var aI, cB, cC, aJ, aK, aL, aM, cD, I, A, l, B, C, J, af, eq int32
	var er, cE, es, et, eu, X, n, cF, cG, cH, cI, ev, ew, ex, ey, ez int32
	var aN, cJ, cK, eA, eB, eC, eD, aO, eE, aP, eF, eG, cL, cM, eH, aQ int32
	var eI, Y, cN, cO, eJ, eK, eL, aR, q, eM, eN, ag, ah, cP, cQ, cR int32
	var cS, cT, Z, K, cU, cV, L, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var ai, c5, c6, aS, c7, c8, c9, da, eO, db, aj, ak, r, s, t, al int32
	var dc, dd, de, df, dg, dh, u, am, di, dj, an, dk, dl, eP, dm, ao int32
	var eQ, dn, do int32
	var dp int64
	N = 0
	dq = m.G0
	b = dq - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dr {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		dn = b
		do = N
	}
aj:
	m.G0 = dn + 32
	return do
i:
	eQ = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	dn = ao
	do = eQ
	goto aj
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	ao = b
	goto i
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am == 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < di {
		goto j
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dj
	if dj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dk {
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dl
	if dl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eP == 0 {
		goto g
	}
	dm = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, dm+42582, u, dm+2647)
	a = m.M
	goto g
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if s == 0 {
		u = t
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		u = t
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		u = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = t
	goto a
h:
	r = 0
	s = aj
	t = ak
	goto c
z:
	r = 0
	s = db
	t = 521
	goto c
d:
	db = 0
	goto z
e:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		goto g
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = da + 1
	goto g
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
al:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		goto n
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6
	if c6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ao = b
	goto i
A:
	r = 0
	s = c4
	t = 524
	goto c
f:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	cM = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[14])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[15])))
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aQ, eI)
	a = m.M
	if Y == cL {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	q = Y
ao:
	eM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eN = m.G43
	if eM == eN {
		goto ap
	}
	cT = b + 8
	Z = q
	K = 0
	cU = -2147483648
aq:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = Fn4403(m, Z, cT, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if K == cV {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto o
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	if cX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if L != 0 {
		goto ar
	}
	u = 524
	goto a
b:
	Fn4354(m, J)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4354(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	Fn4354(m, I)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4354(m, er)
	a = m.M
	cE = m.G1
	Fn4407(m, cE+42541, 522, cE+2647)
	a = m.M
	Fn4680(m, l1, b+24, b+20, b+16)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	et = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	X = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if X == af {
		goto p
	}
	n = Fn4443(m, l, X, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	if n == 0 {
		goto p
	}
	ev = m.G31
	if n == ev {
		goto E
	}
	ew = m.G30
	if n == ew {
		goto E
	}
	ex = m.G5
	if n != ex {
		goto as
	}
E:
	ey = m.G31
	aN = base.B2i32(n == ey)
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if aN < 0 {
		goto p
	}
	if aN != 0 {
		goto au
	}
	eA = m.Env.PyThreadState_Get(m)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4437(m, eA, eB, eC, eD)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
p:
	Fn4706(m, l1, B, A, C)
	a = m.M
	db = af
	goto z
q:
	cD = 0
	I = cD
	A = aJ
	l = aK
	B = aL
	C = aM
	J = cD
	goto b
ai:
	if l2 != 0 {
		goto e
	}
	c4 = 0
	goto A
r:
	aH = 0
	aI = 521
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		aj = aH
		ak = aI
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		aj = aH
		ak = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = 0
	s = aH
	t = aI
	goto c
av:
	eo = m.G4
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetObject(m, ep, bp)
	a = m.M
	goto r
G:
	if V == 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto t
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if p == 0 {
		goto f
	}
	ef = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[16])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eg)+64))
	if cv != 0 {
		goto aw
	}
	eh = m.Env.PyObject_Call(m, p, cu, int32(0))
	a = m.M
	H = eh
H:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if H == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cz {
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	if cA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
ax:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	U = e
	p = c
	V = f
	W = g
	goto G
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = dp
	ck = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = dp
	if l2 == 0 {
		aJ = cl
		aK = cj
		aL = ci
		aM = ck
		goto q
	}
	U = cl
	p = cj
	V = ci
	W = ck
	goto G
ag:
	ds = m.G5
	if l2 == ds {
		goto ay
	}
	ap = 0
	aT = 519
	if l2 == ap {
		aj = ap
		ak = aT
		goto h
	}
	dt = m.G1
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetString(m, dv, dt+78268)
	a = m.M
	aj = ap
	ak = aT
	goto h
ay:
	dw = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[17])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if aV == 0 {
		goto az
	}
	dy = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, aq, aU)
	a = m.M
	D = dy
aA:
	if D != 0 {
		goto aB
	}
	u = 520
	goto a
az:
	dz = m.Env.PyObject_GetAttr(m, aq, aU)
	a = m.M
	D = dz
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dA = m.G5
	if D == dA {
		goto e
	}
	aY = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	ar = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[18])))
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ar, dC)
	a = m.M
	if O == 0 {
		goto aC
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		i = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ + 1
	i = O
L:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dH = m.G43
	if dG == dH {
		goto aD
	}
	a6 = b + 8
	v = 0
	E = i
	a7 = -2147483648
aE:
	dI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	dJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	if P != 0 {
		goto aF
	}
	bg = v
	bh = E
aG:
	r = bg
	s = bh
	t = 521
	goto c
aC:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aH
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, a0, dE)
	a = m.M
	if dF == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	a1 = Fn4410(m, ar)
	a = m.M
	if a1 == 0 {
		goto d
	}
	i = a1
	goto L
aD:
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	a6 = b + 4
	v = at
	E = as
	a7 = 1
	goto aE
aK:
	dL = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[20])))
	w = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if w == 0 {
		goto aL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dM)+136))
	if bk != 0 {
		goto aM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		c = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	c = w
N:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	dP = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[21])))
	x = m.Env.X_PyType_Lookup(m, bo, bp)
	a = m.M
	if x == bn {
		goto av
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(av)+136))
	if bq != 0 {
		goto aN
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		ax = av
		o = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = br + 1
	ax = av
	o = x
O:
	dR = m.G43
	if ax == dR {
		goto aO
	}
	R = o
	bw = 0
	bx = b + 8
	by = -2147483648
aP:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	ab = Fn4403(m, R, bx, by)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == bz {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if ab == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aA = dS
aQ:
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	if y == 0 {
		goto aR
	}
	dT = m.G5
	if y != dT {
		goto aS
	}
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bI != 0 {
		aA = bI
		goto aQ
	}
	aB = 0
	e = aB
	f = aB
	g = aB
aT:
	bL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[14])))
	aD = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[22])))
	dW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aD, dW)
	a = m.M
	if S == 0 {
		goto aU
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		j = S
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	j = S
S:
	d0 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[23])))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bQ == 0 {
		goto aV
	}
	d2 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, j, bP)
	a = m.M
	h = d2
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto aX
	}
	I = j
	A = e
	l = c
	B = f
	C = g
	J = 0
	goto b
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
aY:
	dK = m.Env.PyObject_Vectorcall(m, E, a6, a7, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dK
	if v == 0 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bb {
		goto T
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bc
	if bc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto U
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != 0 {
		goto aK
	}
	bg = 0
	bh = bd
	goto aG
aM:
	bm = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, w, Q, bi)
	a = m.M
	if bm == 0 {
		goto d
	}
	c = bm
	goto N
aL:
	dN = m.G4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetObject(m, dO, bj)
	a = m.M
	goto d
aN:
	aw = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, x, Q, bo)
	a = m.M
	if aw == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = dQ
	o = aw
	goto O
aO:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bs + 1
aZ:
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto V
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	R = ay
	bw = aa
	bx = b + 4
	by = 1
	goto aP
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ + 1
a1:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bK {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bK + 1
a2:
	dU = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	e = y
	f = aC
	g = dU
	goto aT
aU:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a3
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bN, dY)
	a = m.M
	if dZ == 0 {
		aJ = e
		aK = c
		aL = f
		aM = g
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bO = Fn4410(m, aD)
	a = m.M
	if bO == 0 {
		aJ = e
		aK = c
		aL = f
		aM = g
		goto q
	}
	j = bO
	goto S
aV:
	d3 = m.Env.PyObject_GetAttr(m, j, bP)
	a = m.M
	h = d3
	goto aW
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	d4 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bU == 0 {
		goto a4
	}
	d6 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aE, bT)
	a = m.M
	k = d6
a5:
	bV = 0
	if k != 0 {
		goto a6
	}
	I = 0
	A = e
	l = c
	B = f
	C = g
	J = bV
	goto b
a4:
	d7 = m.Env.PyObject_GetAttr(m, aE, bT)
	a = m.M
	k = d7
	goto a5
a6:
	d8 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[24])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bX == 0 {
		goto a7
	}
	ea = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, k, bW)
	a = m.M
	z = ea
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if z == 0 {
		I = k
		A = e
		l = c
		B = f
		C = g
		J = bV
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ed = m.G43
	if ec == ed {
		goto a9
	}
	T = h
	F = 0
	b4 = b + 8
	b5 = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = Fn4403(m, T, b4, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if F == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if G != 0 {
		goto bb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = 0
	A = e
	l = c
	B = f
	C = g
	J = ee
	goto b
a7:
	eb = m.Env.PyObject_GetAttr(m, k, bW)
	a = m.M
	z = eb
	goto a8
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b0 + 1
bc:
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b1 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto aa
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	T = ad
	F = aF
	b4 = b + 4
	b5 = 2
	goto ba
bb:
	cc = Fn4677(m, l0, G, b+28)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	if cc == 1 {
		goto be
	}
	if cc == 0 {
		goto ax
	}
	I = 0
	A = e
	l = c
	B = f
	C = g
	J = cf
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ao = b
	goto i
aw:
	ei = m.G1
	ej = m.Env.Py_EnterRecursiveCall(m, ei+19374)
	a = m.M
	if ej != 0 {
		goto ac
	}
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, p, cu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cw != 0 {
		H = cw
		goto H
	}
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek != 0 {
		goto ac
	}
	el = m.G1
	em = m.G12
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+55649)
	a = m.M
ac:
	H = 0
	goto H
au:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4354(m, eE)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	eF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4354(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	eG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4354(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn4706(m, l1, B, A, C)
	a = m.M
	goto f
as:
	ez = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = ez
	goto at
am:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ad
	}
	eJ = m.G11
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cO, eK)
	a = m.M
	if eL != 0 {
		goto bf
	}
	u = 524
	goto a
ad:
	aR = Fn4410(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	if aR != 0 {
		q = aR
		goto ao
	}
	u = 524
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP + 1
bg:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cQ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto ae
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	cT = b + 4
	Z = ah
	K = ag
	cU = 1
	goto aq
ar:
	c0 = Fn4677(m, l0, L, b+28)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto af
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3
	if c0 == 1 {
		goto al
	}
	if c0 == 0 {
		goto ak
	}
	c4 = c3
	goto A
}
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, du, b, dv, aF, aG, aZ, dw, dx, E, ak, dy, dz, dA, al, a0 int32
	var c, dB, a1, dC, a2, dD, am, dE, dF, dG, a3, a4, dH, p, dI, dJ int32
	var dK, dL, a5, a6, a7, a8, a9, ba, dM, dN, S, T, bb, bc, U, bd int32
	var dO, be, dP, bf, dQ, dR, u, dS, bg, dT, bh, dU, dV, q, an, bi int32
	var bj, dW, dX, dY, dZ, bk, bl, bm, bn, bo, bp, d0, bq, d1, br, d2 int32
	var d3, v, bs, d4, bt, d5, bu, d6, d7, n, aH, bv, bw, bx, d8, d9 int32
	var F, by, ea, eb, i, bz, bA, bB, bC, bD, bE, aI, bF, bG, bH, bI int32
	var bJ, ec, ed, bK, bL, ao, bM, ee, bN, aJ, bO, bP, V, ef, eg, eh int32
	var ei, bQ, bR, bS, ej, ek, el, ap, bT, aK, bU, bV, aL, bW, W, X int32
	var bX, bY, o, bZ, b0, b1, em, aM, G, Y, b2, en, eo, b3, b4, b5 int32
	var b6, b7, k, j, ep, b8, eq, b9, er, es, w, et, ca, eu, cb, ev int32
	var ew, l, cc, cd, ex, ey, ce, aq, cf, ez, cg, eA, eB, eC, aN, ar int32
	var ch, ci, cj, ck, cl, cm, eD, eE, as, cn, co, cp, cq, g, h, eF int32
	var cr, eG, cs, eH, eI, x, eJ, ct, eK, cu, eL, eM, r, cv, cw, eN int32
	var eO, eP, eQ, cx, cy, cz, cA, eR, at, eS, au, eT, eU, y, eV, cB int32
	var eW, cC, eX, eY, s, cD, cE, cF, cG, eZ, e0, cH, cI, aO, cJ, cK int32
	var cL, e1, e2, z, e3, cM, e4, cN, e5, e6, t, cO, cP, e7, e8, e9 int32
	var fa, cQ, cR, cS, cT, cU, cV, fb, fc, Z, aP, cW, cX, cY, cZ, fd int32
	var aQ, fe, aa, c0, c1, ff, fg, fh, c2, L, aR, c3, c4, c5, c6, A int32
	var B, C, D, c7, c8, c9, da, db, dc, fi, dd, de, fj, fk, fl, aS int32
	var aT, aU, aV, aW, av, ab, aw, ax, ay, az, df, dg, N, O, P, Q int32
	var R, dh, di, H, I, J, K, aA, aB, aC, aD, dj, dk, ac, ad, ae int32
	var af, aX, dl, d, e, f, dm, ag, ah, ai, dn, do, dp, dq, aE, dr int32
	var ds, dt, aj int32
	var fm int64
	_, _, _, _, _ = dA, dG, ei, el, fl
	aY = 0
	du = m.G0
	b = du - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	dv = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fm
	if l3 == aY {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 12673
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 123923
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, am+123345, b+48)
	a = m.M
b:
	dt = m.G1
	Fn7555(m, dt+12626, 88, dt+729)
	a = m.M
	aj = 0
f:
	m.G0 = b + 112
	return aj
q:
	if p != 0 {
		goto ag
	}
	aX = 100
r:
	dl = 0
	d = aX
	e = dl
	f = dl
a:
	dm = m.G1
	Fn7555(m, dm+12626, d, dm+729)
	a = m.M
	ag = e
	ah = 0
	ai = f
ah:
	if ai == 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dn {
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = do
	if do != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	if ag == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		aj = ah
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dr {
		aj = ah
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ds
	if ds != 0 {
		aj = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aj = ah
	goto f
ai:
	dH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	p = dH
	goto q
aj:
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
l:
	dB = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[26])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if a2 == 0 {
		goto ai
	}
	dD = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	p = dD
	goto q
o:
	if l2 != 1 {
		goto af
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	c = al
	goto l
p:
	dw = m.G1
	dx = Fn7665(m, l3, l1+l2<<2, b+104, b+100, l2, aF, dw+12673)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dx < 0 {
		goto aj
	}
	if l2 != 0 {
		c = E
		goto l
	}
	if E != 0 {
		c = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 12673
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 123923
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, ak+123345, b+80)
	a = m.M
	goto b
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto p
ag:
	dI = m.G31
	if p == dI {
		goto s
	}
	dJ = m.G30
	if p == dJ {
		goto s
	}
	dK = m.G5
	if p != dK {
		goto am
	}
s:
	dL = m.G31
	a7 = base.B2i32(p == dL)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if a7 == 0 {
		goto ao
	}
	ba = 101
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[37])))
	S = Fn7547(m, dN)
	a = m.M
	if S == 0 {
		aX = ba
		goto r
	}
	T = 0
	Fn7589(m, S, T, T, T)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		d = ba
		e = T
		f = T
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bc
	U = 0
	bd = 101
	if bc == U {
		ac = bd
		ad = S
		ae = U
		af = U
		goto e
	}
	d = bd
	e = U
	f = U
	goto a
e:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = ac
	e = ae
	f = af
	goto a
u:
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		d = aA
		e = aC
		f = aD
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		d = aA
		e = aC
		f = aD
		goto a
	}
	ac = aA
	ad = aB
	ae = aC
	af = aD
	goto e
c:
	if I == 0 {
		d = H
		e = J
		f = K
		goto a
	}
	aA = H
	aB = I
	aC = J
	aD = K
	goto u
g:
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dh {
		H = N
		I = O
		J = Q
		K = R
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = di
	if di != 0 {
		H = N
		I = O
		J = Q
		K = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = N
	I = O
	J = Q
	K = R
	goto c
m:
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ax == 0 {
		H = av
		I = aw
		J = ay
		K = az
		goto c
	}
	N = av
	O = aw
	P = ax
	Q = ay
	R = az
	goto g
w:
	if aT == 0 {
		H = aS
		I = aU
		J = aV
		K = aW
		goto c
	}
	av = aS
	ab = aT
	aw = aU
	ax = 0
	ay = aV
	az = aW
	goto m
x:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	fi = Fn7676(m)
	a = m.M
	if fi != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	dd = m.G1
	if G != 0 {
		goto aq
	}
	de = 30434
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, dd+59554, b+32)
	a = m.M
ap:
	H = 105
	I = G
	J = 0
	K = 0
	goto c
z:
	d = c9
	e = k
	f = j
	goto a
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		d = A
		e = C
		f = D
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 == 0 {
		ac = A
		ad = B
		ae = C
		af = D
		goto e
	}
	d = A
	e = C
	f = D
	goto a
A:
	N = 106
	O = c6
	P = l
	Q = k
	R = j
	goto g
B:
	eF = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[27])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cs == 0 {
		goto as
	}
	eH = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	x = eH
at:
	if x != 0 {
		goto au
	}
	d = 109
	e = g
	f = h
	goto a
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ec = m.G21
	if bJ == ec {
		goto aw
	}
	ed = m.G20
	if bJ != ed {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK != 2 {
		V = bK
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		bN = bL
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = ee
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bO <= 1073741823 {
		bV = bO
		aL = aJ
		bW = ao
		goto D
	}
	W = aJ
	X = ao
E:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		k = W
		j = X
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY == 0 {
		b5 = i
		b6 = W
		b7 = X
		goto F
	}
	k = W
	j = X
h:
	ep = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[27])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b9 == 0 {
		goto az
	}
	er = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	w = er
aA:
	if w != 0 {
		goto aB
	}
	c9 = 106
	goto z
G:
	aS = bF
	aT = bG
	aU = bH
	aV = bI
	aW = 0
	goto w
am:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto an
	}
	bF = 100
	bG = p
	bH = a5
	bI = 0
	goto G
ao:
	dO = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[27])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bf == 0 {
		goto aC
	}
	dQ = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	u = dQ
aD:
	if u != 0 {
		goto aE
	}
	aX = 103
	goto r
aC:
	dR = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	u = dR
	goto aD
aE:
	dS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[28])))
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bh == 0 {
		goto aF
	}
	dU = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, u, bg)
	a = m.M
	q = dU
aG:
	if q != 0 {
		goto aH
	}
	an = 0
	av = 103
	ab = u
	aw = an
	ax = an
	ay = an
	az = an
	goto m
aF:
	dV = m.Env.PyObject_GetAttr(m, u, bg)
	a = m.M
	q = dV
	goto aG
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dW = m.G31
	if q == dW {
		goto I
	}
	dX = m.G30
	if q == dX {
		goto I
	}
	dY = m.G5
	if q != dY {
		goto aI
	}
I:
	dZ = m.G31
	bm = base.B2i32(q == dZ)
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bm != 0 {
		goto aK
	}
	bp = 0
	g = bp
	h = bp
	goto B
aI:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aJ
	}
	A = 103
	B = q
	C = bk
	D = 0
	goto d
aK:
	d0 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[27])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if br == 0 {
		goto aL
	}
	d2 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	v = d2
aM:
	if v != 0 {
		goto aN
	}
	bs = 0
	d = 105
	e = bs
	f = bs
	goto a
aL:
	d3 = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	v = d3
	goto aM
aN:
	d4 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[28])))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bu == 0 {
		goto aO
	}
	d6 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, v, bt)
	a = m.M
	n = d6
aP:
	if n != 0 {
		goto aQ
	}
	aH = 0
	N = 105
	O = aH
	P = v
	Q = aH
	R = aH
	goto g
aO:
	d7 = m.Env.PyObject_GetAttr(m, v, bt)
	a = m.M
	n = d7
	goto aP
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bx + 1
aR:
	d8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	d9 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[29])))
	if F != 0 {
		goto aS
	}
	aI = n
aT:
	bF = 105
	bG = aI
	bH = aI
	bI = 0
	goto G
aS:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
aU:
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[30])))
	i = m.Env.PyObject_VectorcallMethod(m, eb, b+104, int32(-2147483647), F)
	a = m.M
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
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if i != 0 {
		goto av
	}
	aI = 0
	goto aT
F:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	k = b6
	j = b7
	goto h
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	em = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(em)+112))
	G = m.T0[aM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if G != 0 {
		goto aW
	}
	da = 0
	goto x
P:
	bZ = 0
	A = 105
	B = i
	C = bZ
	D = bZ
	goto d
ax:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto aV
	}
	goto P
D:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV + 1
	W = aL
	X = bW
	goto E
aX:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
aY:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= bU {
		W = aK
		X = ap
		goto E
	}
	bV = bU
	aL = aK
	bW = ap
	goto D
C:
	if V < 3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ef = m.G1
	eg = m.G25
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ef+123429, b)
	a = m.M
	goto P
aw:
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bP == 2 {
		goto aX
	}
	V = bP
	goto C
aZ:
	bQ = 0
	if V < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bR = m.G1
	if V != 0 {
		goto a1
	}
	bS = 30434
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR + bS
	ej = m.G25
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, bR+59554, b+16)
	a = m.M
a0:
	A = 105
	B = i
	C = bQ
	D = 0
	goto d
a1:
	bS = 123923
	goto a2
aW:
	Y = m.T0[aM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		da = 1
		goto x
	}
	b2 = 0
	en = m.T0[aM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eo = Fn7675(m, en)
	a = m.M
	if !(b2 <= eo) {
		av = 105
		ab = o
		aw = G
		ax = Y
		ay = 0
		az = b2
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		k = Y
		j = G
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		k = Y
		j = G
		goto h
	}
	b5 = o
	b6 = Y
	b7 = G
	goto F
az:
	es = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	w = es
	goto aA
aB:
	et = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
	eu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cb == 0 {
		goto a3
	}
	ev = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, w, ca)
	a = m.M
	l = ev
a4:
	if l != 0 {
		goto a5
	}
	A = 106
	B = w
	C = k
	D = j
	goto d
a3:
	ew = m.Env.PyObject_GetAttr(m, w, ca)
	a = m.M
	l = ew
	goto a4
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ey = m.G20
	if ex != ey {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ce <= aq {
		goto R
	}
	if aq <= ce>>1 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cf + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aq + 1
	ez = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(ez+aq<<2))) = k
i:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
a8:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	as = m.Env.PyObject_VectorcallMethod(m, eE, b+104, int32(-2147483647), cm)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if as != 0 {
		goto a9
	}
	c9 = 107
	goto z
a6:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aN = 0
	ar = m.Env.PyObject_VectorcallMethod(m, eC, b+104, int32(-2147483646), aN)
	a = m.M
	if ar == aN {
		c6 = aN
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto i
R:
	cg = 0
	eA = m.Env.PyList_Append(m, l, k)
	a = m.M
	if cg <= eA {
		goto i
	}
	c6 = cg
	goto A
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	g = k
	h = j
	goto B
as:
	eI = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	x = eI
	goto at
au:
	eJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[31])))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cu == 0 {
		goto ba
	}
	eL = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, x, ct)
	a = m.M
	r = eL
bb:
	if r != 0 {
		goto bc
	}
	N = 109
	O = 0
	P = x
	Q = g
	R = h
	goto g
ba:
	eM = m.Env.PyObject_GetAttr(m, x, ct)
	a = m.M
	r = eM
	goto bb
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	eN = m.G31
	if r == eN {
		goto W
	}
	eO = m.G30
	if r == eO {
		goto W
	}
	eP = m.G5
	if r != eP {
		goto bd
	}
W:
	eQ = m.G31
	cy = base.B2i32(r == eQ)
be:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	eR = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[27])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cy == 0 {
		goto bf
	}
	if au == 0 {
		goto bg
	}
	eT = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	y = eT
bh:
	if y != 0 {
		goto bi
	}
	d = 110
	e = g
	f = h
	goto a
bd:
	cx = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto be
	}
	A = 109
	B = r
	C = g
	D = h
	goto d
bf:
	if au == 0 {
		goto bj
	}
	e1 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	z = e1
bk:
	if z != 0 {
		goto bl
	}
	d = 111
	e = g
	f = h
	goto a
bg:
	eU = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	y = eU
	goto bh
bi:
	eV = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[31])))
	eW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cC == 0 {
		goto bm
	}
	eX = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, y, cB)
	a = m.M
	s = eX
bn:
	if s != 0 {
		goto bo
	}
	aA = 110
	aB = y
	aC = g
	aD = h
	goto u
bm:
	eY = m.Env.PyObject_GetAttr(m, y, cB)
	a = m.M
	s = eY
	goto bn
bo:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cF + 1
bp:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	cH = m.Env.PyObject_VectorcallMethod(m, e0, b+104, int32(-2147483647), cG)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto n
	}
	aO = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		cK = aO
		goto bq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ
bq:
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if cH != 0 {
		ag = g
		ah = cH
		ai = h
		goto ah
	}
	d = 110
	e = g
	f = h
	goto a
bj:
	e2 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	z = e2
	goto bk
bl:
	e3 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[34])))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cN == 0 {
		goto br
	}
	e5 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, z, cM)
	a = m.M
	t = e5
bs:
	if t != 0 {
		goto bt
	}
	A = 111
	B = z
	C = g
	D = h
	goto d
br:
	e6 = m.Env.PyObject_GetAttr(m, z, cM)
	a = m.M
	t = e6
	goto bs
bt:
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	e7 = m.G31
	if t == e7 {
		goto aa
	}
	e8 = m.G30
	if t == e8 {
		goto aa
	}
	e9 = m.G5
	if t != e9 {
		goto bu
	}
aa:
	fa = m.G31
	cS = base.B2i32(t == fa)
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto ab
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if cS != 0 {
		goto bw
	}
	cV = 112
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[39])))
	Z = Fn7547(m, fc)
	a = m.M
	if Z == 0 {
		d = cV
		e = g
		f = h
		goto a
	}
	aP = 0
	Fn7589(m, Z, aP, aP, aP)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cW {
		d = cV
		e = g
		f = h
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX
	cY = 112
	if cX == 0 {
		ac = cY
		ad = Z
		ae = g
		af = h
		goto e
	}
	d = cY
	e = g
	f = h
	goto a
bu:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bv
	}
	aS = 111
	aT = t
	aU = cQ
	aV = g
	aW = h
	goto w
bw:
	cZ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[36])))
	fe = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aQ, fe)
	a = m.M
	if aa == 0 {
		goto bx
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		L = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0 + 1
	L = aa
ac:
	aR = 0
	Fn7589(m, L, aR, aR, aR)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if c3 <= 1073741823 {
		goto by
	}
	d = 114
	e = g
	f = h
	goto a
bx:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto ad
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, c1, fg)
	a = m.M
	if fh != 0 {
		goto bz
	}
	d = 114
	e = g
	f = h
	goto a
ad:
	c2 = Fn7558(m, aQ)
	a = m.M
	if c2 != 0 {
		L = c2
		goto ac
	}
	d = 114
	e = g
	f = h
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
by:
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	c5 = 114
	if c4 != 0 {
		d = c5
		e = g
		f = h
		goto a
	}
	ac = c5
	ad = L
	ae = g
	af = h
	goto e
aq:
	de = 123923
	goto ar
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, dX, b, dY, aW, aX, bq, dZ, d0, E, al, d1, d2, d3, am, br int32
	var c, d4, bs, d5, bt, d6, an, d7, d8, d9, bu, bv, ea, q, f, bw int32
	var eb, ec, ed, ee, bx, by, bz, bA, bB, bC, ef, bD, eg, bE, eh, ei int32
	var ej, ek, bF, aY, el, bG, em, bH, en, eo, y, ep, bI, eq, bJ, er int32
	var es, d, bK, bL, bM, et, eu, bN, aZ, ev, bO, bP, ew, ex, ey, ez int32
	var eA, eB, eC, eD, bQ, bR, eE, g, bS, bT, eF, bU, eG, bV, eH, eI int32
	var z, bW, eJ, bX, eK, bY, eL, eM, bZ, b0, b1, b2, b3, b4, b5, eN int32
	var b6, eO, b7, eP, eQ, A, b8, eR, b9, eS, ca, eT, eU, r, cb, cc int32
	var eV, cd, ce, eW, eX, eY, cf, eZ, cg, ao, ch, ci, cj, e0, ck, e1 int32
	var cl, e2, e3, B, e4, cm, e5, cn, e6, e7, s, a0, co, cp, cq, a1 int32
	var e8, e9, j, cr, a2, cs, ct, cu, cv, fa, fb, fc, a3, cw, cx, fd int32
	var a4, L, cy, a5, cz, t, a6, fe, a7, N, a8, cA, ff, u, cB, cC int32
	var cD, cE, cF, fg, fh, ap, cG, cH, cI, cJ, cK, fi, fj, cL, a9, cM int32
	var F, v, fk, cN, fl, cO, fm, fn, H, cP, cQ, fo, fp, cR, fq, cS int32
	var fr, fs, h, cT, ft, fu, cU, cV, cW, aq, fv, cX, fw, ar, ba, as int32
	var at, cY, e, O, au, x, C, fx, fy, cZ, fz, bb, c0, bc, c1, bd int32
	var c2, be, c3, c4, fA, fB, fC, c5, c6, fD, c7, fE, c8, fF, fG, fH int32
	var fI, c9, i, av, da, db, fJ, dc, fK, dd, fL, fM, D, bf, bg, fN int32
	var de, fO, df, fP, fQ, w, dg, dh, di, fR, fS, fT, aw, dj, bh, dk int32
	var dl, dm, dn, do, dp, dq, fU, fV, ax, dr, ds, dt, du, bi, dv, dw int32
	var ay, P, Q, R, dx, dy, dz, dA, dB, az, aA, aB, aC, aD, aE, bj int32
	var aF, bk, bl, bm, bn, bo, dC, dD, aG, aH, aI, aJ, aK, aL, dE, dF int32
	var S, T, U, V, W, aM, aN, aO, aP, aQ, aR, aS, dG, dH, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, dI, dJ, k, l, n, o int32
	var p, dK, aT, aU, dL, dM, dN, I, G, J, K, dO, dP, dQ, dR, aV int32
	var dS, dT, dU, aj, ak int32
	var fW, fX, fY, dV, dW int64
	var fZ, f0 float64
	_, _ = d3, d9
	bp = 0
	dX = m.G0
	b = dX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	dY = m.G1
	fW = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	if l3 == bp {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto b
	}
	if aW == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 123923
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, an+123345, b)
	a = m.M
b:
	dU = m.G1
	Fn7555(m, dU+73982, 160, dU+729)
	a = m.M
	aj = b
	ak = 0
e:
	m.G0 = aj + 80
	return ak
y:
	f = 0
	if q != 0 {
		goto af
	}
	bw = 0
	k = bw
	l = b
	n = f
	o = 168
	p = bw
a:
	dK = m.G1
	Fn7555(m, dK+73982, o, dK+729)
	a = m.M
	I = k
	G = l
	J = n
	K = p
z:
	if K == 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if I == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if aV == 0 {
		aj = G
		ak = J
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dS {
		aj = G
		ak = J
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dT
	if dT != 0 {
		aj = G
		ak = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aj = G
	ak = J
	goto e
ag:
	ea = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	q = ea
	goto y
ah:
	if E == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
l:
	d4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[26])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bt == 0 {
		goto ag
	}
	d6 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	q = d6
	goto y
w:
	if l2 != 1 {
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	c = am
	goto l
x:
	dZ = m.G1
	d0 = Fn7665(m, l3, l1+l2<<2, b+64, b+60, l2, aW, dZ+74106)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d0 < 0 {
		goto ah
	}
	if l2 != 0 {
		c = E
		goto l
	}
	if E != 0 {
		c = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 123923
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, al+123345, b+32)
	a = m.M
	goto b
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto x
m:
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		I = aT
		G = b
		J = dL
		K = aU
		goto z
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	I = aT
	G = b
	J = dN
	K = aU
	goto z
af:
	eb = m.G31
	if q == eb {
		goto A
	}
	ec = m.G30
	if q == ec {
		goto A
	}
	ed = m.G5
	if q != ed {
		goto ak
	}
A:
	ee = m.G31
	bz = base.B2i32(q == ee)
al:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	bC = 0
	if bz != 0 {
		aT = bC
		aU = bC
		goto m
	}
	ef = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[26])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if bE == 0 {
		goto am
	}
	eh = m.G31
	ei = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, eh)
	a = m.M
	bF = ei
an:
	aY = 0
	if aY <= bF {
		goto ao
	}
	k = aY
	l = b
	n = f
	o = 169
	p = 0
	goto a
n:
	dI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dI {
		k = ad
		l = ae
		n = ag
		o = ah
		p = ai
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dJ
	if dJ != 0 {
		k = ad
		l = ae
		n = ag
		o = ah
		p = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	k = ad
	l = ae
	n = ag
	o = ah
	p = ai
	goto a
f:
	if Z == 0 {
		k = X
		l = Y
		n = aa
		o = ab
		p = ac
		goto a
	}
	ad = X
	ae = Y
	af = Z
	ag = aa
	ah = ab
	ai = ac
	goto n
C:
	dG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dG {
		X = aM
		Y = aN
		Z = aO
		aa = aQ
		ab = aR
		ac = aS
		goto f
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dH
	if dH != 0 {
		X = aM
		Y = aN
		Z = aO
		aa = aQ
		ab = aR
		ac = aS
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	X = aM
	Y = aN
	Z = aO
	aa = aQ
	ab = aR
	ac = aS
	goto f
g:
	if U == 0 {
		X = S
		Y = b
		Z = T
		aa = f
		ab = V
		ac = W
		goto f
	}
	aM = S
	aN = b
	aO = T
	aP = U
	aQ = f
	aR = V
	aS = W
	goto C
D:
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		S = aG
		T = aH
		U = aJ
		V = aK
		W = aL
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dF
	if dF != 0 {
		S = aG
		T = aH
		U = aJ
		V = aK
		W = aL
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	S = aG
	T = aH
	U = aJ
	V = aK
	W = aL
	goto g
E:
	dC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if bl == 0 {
		S = bj
		T = bk
		U = bm
		V = bn
		W = bo
		goto g
	}
	aG = bj
	aH = bk
	aI = bl
	aJ = bm
	aK = bn
	aL = bo
	goto D
h:
	bj = az
	aF = aA
	bk = aB
	bl = aC
	bm = 0
	bn = aD
	bo = aE
	goto E
G:
	dB = 0
	az = dx
	aA = dy
	aB = dB
	aC = dB
	aD = dz
	aE = dA
	goto h
c:
	dx = 0
	dy = P
	dz = Q
	dA = R
	goto G
ak:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bx <= by {
		bz = by
		goto al
	}
	P = q
	Q = 168
	R = bx
	goto c
am:
	ej = m.G31
	ek = m.Env.PyObject_SetAttr(m, c, bD, ej)
	a = m.M
	bF = ek
	goto an
ao:
	el = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[27])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bH == 0 {
		goto ap
	}
	en = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	y = en
aq:
	if y != 0 {
		goto ar
	}
	k = aY
	l = b
	n = f
	o = 170
	p = 0
	goto a
ap:
	eo = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	y = eo
	goto aq
ar:
	ep = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[40])))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bJ == 0 {
		goto as
	}
	er = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, y, bI)
	a = m.M
	d = er
at:
	if d != 0 {
		goto au
	}
	P = y
	Q = 170
	R = 0
	goto c
as:
	es = m.Env.PyObject_GetAttr(m, y, bI)
	a = m.M
	d = es
	goto at
au:
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = m.G36
	eu = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[41])))
	if bM != et {
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ&1 == 0 {
		goto aw
	}
	ev = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	g = ev
d:
	if g != 0 {
		goto ax
	}
	dv = d
	dw = 170
ay:
	ay = 0
	aG = ay
	aH = ay
	aI = dv
	aJ = ay
	aK = dw
	aL = ay
	goto D
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bO != 0 {
		goto aA
	}
	bR = bQ
aB:
	eE = m.Env.PyLong_FromLong(m, bR+-1)
	a = m.M
	g = eE
	goto d
av:
	eB = m.G35
	if bM != eB {
		goto aC
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eC = m.Env.PyFloat_FromDouble(m, base.F64_add(fZ, float64(-1)))
	a = m.M
	g = eC
	goto d
aw:
	bO = aZ & 2
	bP = int32(uint32(aZ) >> 3)
	if bP == 1 {
		goto az
	}
	if bP != 2 {
		goto aD
	}
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dV = fX<<30 | fY
	if bO != 0 {
		goto aE
	}
	dW = dV
aF:
	ew = m.Env.PyLong_FromLongLong(m, dW+-1)
	a = m.M
	g = ew
	goto d
aD:
	ex = m.G36
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+48))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	eA = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	g = eA
	goto d
aE:
	dW = 0 - dV
	goto aF
aC:
	eD = m.Env.PyNumber_InPlaceSubtract(m, d, bN)
	a = m.M
	g = eD
	goto d
aA:
	bR = 0 - bQ
	goto aB
ax:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	eF = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[27])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bV == 0 {
		goto aG
	}
	eH = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	z = eH
aH:
	bW = 170
	if z != 0 {
		goto aI
	}
	P = g
	Q = bW
	R = 0
	goto c
aG:
	eI = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	z = eI
	goto aH
aI:
	eJ = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[40])))
	eK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	if bY == 0 {
		goto aJ
	}
	eL = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, z, bX, g)
	a = m.M
	bZ = eL
aK:
	b0 = 0
	if b0 <= bZ {
		goto aL
	}
	b1 = 0
	az = b1
	aA = g
	aB = b1
	aC = z
	aD = bW
	aE = b0
	goto h
aJ:
	eM = m.Env.PyObject_SetAttr(m, z, bX, g)
	a = m.M
	bZ = eM
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	eN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[27])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b7 == 0 {
		goto aM
	}
	eP = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	A = eP
aN:
	if A != 0 {
		goto aO
	}
	b8 = 0
	k = b8
	l = b
	n = f
	o = 171
	p = b8
	goto a
aM:
	eQ = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	A = eQ
	goto aN
aO:
	eR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[40])))
	eS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if ca == 0 {
		goto aP
	}
	eT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, A, b9)
	a = m.M
	r = eT
aQ:
	if r != 0 {
		goto aR
	}
	dv = A
	dw = 171
	goto ay
aP:
	eU = m.Env.PyObject_GetAttr(m, A, b9)
	a = m.M
	r = eU
	goto aQ
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	eV = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[42])))
	if r != cd {
		goto aS
	}
	ao = 1
o:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ch {
		goto M
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	if ao != 0 {
		goto aT
	}
	cj = 0
	F = cj
	v = cj
aU:
	fk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[43])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cO == 0 {
		goto aV
	}
	fm = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	H = fm
aW:
	if H != 0 {
		goto aX
	}
	k = F
	l = b
	n = f
	o = 176
	p = v
	goto a
aS:
	ce = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eW = m.G36
	if ce == eW {
		eX = *(*int32)(unsafe.Add(a, uint32(r)+8))
		ao = eX & 1
		goto o
	}
	eY = m.G35
	if ce == eY {
		f0 = *(*float64)(unsafe.Add(a, uint32(r)+8))
		ao = base.F64_eq(f0, float64(0))
		goto o
	}
	cf = 0
	eZ = m.Env.PyObject_RichCompare(m, r, cd, int32(2))
	a = m.M
	cg = Fn7690(m, eZ)
	a = m.M
	if cf <= cg {
		ao = cg
		goto o
	}
	P = r
	Q = 171
	R = cf
	goto c
aT:
	e0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[27])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cl == 0 {
		goto aY
	}
	e2 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	B = e2
aZ:
	if B != 0 {
		goto a0
	}
	cv = 0
a1:
	k = cv
	l = b
	n = f
	o = 172
	p = 0
	goto a
aY:
	e3 = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	B = e3
	goto aZ
a2:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = m.G20
	if fa != fb {
		goto N
	}
	fc = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, j)
	a = m.M
	if fc == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 <= 1073741823 {
		goto a3
	}
	t = j
	a6 = a3
O:
	fe = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 <= fe {
		goto a4
	}
	cL = 0
	a9 = a6
a5:
	if 1073741823 < a9 {
		goto P
	}
	cM = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	F = cL
	v = t
	goto aU
a0:
	e4 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[28])))
	e5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cn == 0 {
		goto a6
	}
	e6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, B, cm)
	a = m.M
	s = e6
a7:
	if s != 0 {
		goto a8
	}
	a0 = 0
	aM = a0
	aN = b
	aO = a0
	aP = B
	aQ = f
	aR = 172
	aS = a0
	goto C
a6:
	e7 = m.Env.PyObject_GetAttr(m, B, cm)
	a = m.M
	s = e7
	goto a7
a8:
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto Q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cq + 1
a9:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	j = m.Env.PyObject_VectorcallMethod(m, e9, b+64, int32(-2147483647), a1)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto p
	}
	a2 = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		ct = a2
		goto ba
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs
ba:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if j != 0 {
		goto a2
	}
	cv = a1
	goto a1
R:
	if 1073741823 < a4 {
		goto S
	}
	cy = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a5 {
		t = L
		a6 = a5
		goto O
	}
	cz = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cz
	t = L
	a6 = cz
	goto O
N:
	cx = m.Env.PySequence_List(m, j)
	a = m.M
	if cx != 0 {
		goto bb
	}
	P = j
	Q = 172
	R = 0
	goto c
a3:
	cw = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cw
	a4 = cw
	L = j
	goto R
bb:
	fd = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = fd
	L = cx
	goto R
a4:
	a7 = 0
	N = a7
	a8 = a7
	cA = a7
bc:
	ff = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ff+a8)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cB + 1
bd:
	if N == 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cE + 1
be:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto T
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if ap != 0 {
		goto bf
	}
	ad = u
	ae = b
	af = t
	ag = f
	ah = 174
	ai = t
	goto n
bg:
	fj = *(*int32)(unsafe.Add(a, uint32(t)))
	cL = u
	a9 = fj
	goto a5
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	cK = cA + 1
	fi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cK < fi {
		N = u
		a8 = a8 + 4
		cA = cK
		goto bc
	}
	goto bg
aV:
	fn = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	H = fn
	goto aW
aX:
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	fo = m.G5
	if H == fo {
		aT = F
		aU = v
		goto m
	}
	fp = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[43])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cS == 0 {
		goto bh
	}
	fr = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	h = fr
bi:
	if h != 0 {
		goto bj
	}
	k = F
	l = b
	n = f
	o = 177
	p = v
	goto a
bh:
	fs = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	h = fs
	goto bi
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ft = m.G20
	if cT == ft {
		goto bk
	}
	fu = m.G21
	if cT != fu {
		goto bl
	}
bk:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bm
	}
	e = h
	O = 0
	au = 0
r:
	x = F
	C = au
s:
	if O != 0 {
		goto bn
	}
	fx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fy = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fx != fy {
		goto bo
	}
	if cZ <= C {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(fz+C<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c0 < 1073741824 {
		bd = bb
		c2 = c0
		goto W
	}
	be = bb
X:
	i = be
	av = C + 1
bp:
	if x == 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	fJ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[27])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if dd == 0 {
		goto bq
	}
	fL = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	D = fL
br:
	bf = 178
	bg = 0
	if D == bg {
		bi = bf
		goto u
	}
	fN = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[45])))
	fO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if df == 0 {
		goto bs
	}
	fP = m.T0[df].(func(*base.Module, int32, int32) int32)(m, D, de)
	a = m.M
	w = fP
bt:
	if w != 0 {
		goto bu
	}
	bj = i
	aF = e
	bk = 0
	bl = bg
	bm = D
	bn = bf
	bo = v
	goto E
Y:
	if 1073741823 < ba {
		e = ar
		O = as
		au = at
		goto r
	}
	cY = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		e = ar
		O = as
		au = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ar
	O = as
	au = at
	goto r
bl:
	aq = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aq != 0 {
		goto bv
	}
	ad = F
	ae = b
	af = h
	ag = f
	ah = 177
	ai = v
	goto n
bm:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = 0
	ar = h
	ba = cV
	as = cW
	at = cW
	goto Y
bv:
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fv)+112))
	if cX == 0 {
		az = F
		aA = aq
		aB = h
		aC = 0
		aD = 177
		aE = v
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = aq
	ba = fw
	as = cX
	at = -1
	goto Y
bw:
	az = i
	aA = e
	aB = 0
	aC = bg
	aD = bi
	aE = v
	goto h
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto Z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if c6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	fD = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[43])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fE)+76))
	if c8 == 0 {
		goto bx
	}
	fF = m.G5
	fG = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c, c7, fF)
	a = m.M
	c9 = fG
by:
	if 0 <= c9 {
		aT = x
		aU = v
		goto m
	}
	k = x
	l = b
	n = f
	o = 181
	p = v
	goto a
bn:
	c3 = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if c3 != 0 {
		i = c3
		av = C
		goto bp
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto i
	}
	fA = m.G22
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn7590(m, c4, fB)
	a = m.M
	if fC != 0 {
		goto bz
	}
	dx = x
	dy = e
	dz = 177
	dA = v
	goto G
W:
	*(*int32)(unsafe.Add(a, uint32(bd))) = c2 + 1
	be = bd
	goto X
bo:
	if cZ <= C {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c1 {
		be = bc
		goto X
	}
	bd = bc
	c2 = c1
	goto W
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bx:
	fH = m.G5
	fI = m.Env.PyObject_SetAttr(m, c, c7, fH)
	a = m.M
	c9 = fI
	goto by
bq:
	fM = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	D = fM
	goto br
u:
	goto bw
bs:
	fQ = m.Env.PyObject_GetAttr(m, D, de)
	a = m.M
	w = fQ
	goto bt
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = di + 1
bA:
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aw = m.Env.PyObject_VectorcallMethod(m, fT, b+64, int32(-2147483645), int32(0))
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto v
	}
	bh = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		dl = bh
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto v
	}
	dl = dk
bB:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if aw == 0 {
		bi = bf
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		goto ab
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ab:
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dp + 1
bC:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ax = m.Env.PyObject_VectorcallMethod(m, fV, b+64, int32(-2147483647), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ac
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	if ax == 0 {
		bi = 179
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		x = i
		C = av
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		x = i
		C = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	x = i
	C = av
	goto s
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, Q, dj, ao, ap, aQ, aq, aR, ar, aS, as, dk, dl, aT, dm int32
	var aU, dn, aV, at, aW, do, aX, dp, aY, au, aZ, dq, a0, dr, a1, av int32
	var a2, ds, a3, dt, a4, aw, a5, du, a6, dv, a7, ax, dw, R, dx, dy int32
	var dz, S, a8, a9, ay, T, ba, bb, U, bc, az, aA, aB, bd, dA, be int32
	var dB, bf, bg, dC, bh, dD, bi, bj, dE, bk, dF, dG, dH, bl, dI, dJ int32
	var dK, bm, dL, aC, dM, C, D, E, h, F, bn, V, G, bo, dN, bp int32
	var bq, o, dO, x, dP, br, bs, bt, dQ, dR, dS, W, bu, bv, X, bw int32
	var bx, Y, by, bz, Z, bA, bB, aa, bC, bD, bE, dT, bF, bG, bH, bI int32
	var bJ, d, bK, bL, bM, bN, bO, dU, dV, y, aD, aE, bP, dW, dX, c int32
	var H, bQ, bR, bS, dY, dZ, d0, d1, bT, bU, bV, d2, d3, e, bW, d4 int32
	var d5, z, p, bX, bY, bZ, b0, d6, b1, aF, d7, b2, I, b3, q, J int32
	var b4, b5, j, b6, b7, b8, b9, ca, cb, cc, cd, d8, ce, d9, cf, ea int32
	var eb, aG, cg, ch, ci, K, ec, ed, ee, ef, aH, eg, aI, cj, ck, eh int32
	var aJ, ei, L, cl, cm, ej, ek, el, cn, aK, co, cp, r, cq, cr, cs int32
	var em, ct, en, cu, eo, ep, f, eq, cv, er, cw, es, et, i, ab, cx int32
	var eu, aL, ev, cy, ew, ex, ey, ez, A, cz, cA, cB, eA, eB, N, cC int32
	var cD, ac, cE, cF, cG, s, eC, O, eD, eE, eF, eG, eH, eI, eJ, cH int32
	var aM, cI, cJ, eK, aN, B, cK, ad, cL, cM, cN, cO, g, cP, cQ, t int32
	var k, u, cR, cS, ae, af, cT, cU, cV, cW, v, cX, cY, ag, cZ, c0 int32
	var c1, aO, l, c2, c3, w, n, c4, c5, ah, c6, c7, ai, c8, c9, aj int32
	var da, db, ak, dc, dd, al, de, df, am, dg, dh, P int32
	var aP, eL, eM, eN, an int64
	_, _, _, _ = dz, dO, dP, dS
	di = m.G0
	b = di - 128
	m.G0 = b
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Q = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	eL = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto i
	}
	if ao == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 43726
	dP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	br = x + 6331
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 1 {
		goto af
	}
	bs = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	if l2 < 1 {
		goto ah
	}
	bt = x + 30434
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, x+123345, b)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	bE = m.G1
	Fn8628(m, bE+43722, 117, bE+775)
	a = m.M
	P = 0
h:
	m.G0 = b + 128
	return P
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto s
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		P = n
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		P = n
		goto h
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = n
	goto h
aj:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[53])))
	c = Fn8772(m, y, dX)
	a = m.M
	if c != 0 {
		goto ak
	}
	cY = 144
	ag = y
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	c1 = m.G1
	Fn8628(m, c1+43722, cY, c1+775)
	a = m.M
	aO = 0
	if c == aO {
		w = d
		n = aO
		goto d
	}
	l = aO
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		w = d
		n = l
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		w = d
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = d
	n = l
	goto d
t:
	bP = m.G1
	Fn8628(m, bP+43722, aE, bP+775)
	a = m.M
	w = aD
	n = 0
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bN + 1
ap:
	bO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[54])))
	y = Fn8617(m, dV, b+64, 1)
	a = m.M
	if y != 0 {
		goto aj
	}
	aD = d
	aE = 144
	goto t
F:
	dT = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bF = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bF != 0 {
		d = bF
		goto E
	}
	bG = 117
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		aD = bH
		aE = bG
		goto t
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	aD = bJ
	aE = bG
	goto t
u:
	bn = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[51])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[52])))
	if bo < 1 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dN != 32 {
		goto F
	}
	bp = m.G1
	bq = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[52]))) = bq
	o = *(*int32)(unsafe.Add(a, uint32(bp+961236+bq<<2)+1836))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(o))) = an
	dO = m.Env.PyObject_Init(m, o, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
	goto E
y:
	ay = 0
	switch l2 + -1 {
	case 0:
		az = ay
		aA = ay
		goto G
	case 1:
		bb = ay
		goto H
	case 2:
		goto aq
	default:
		goto ac
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto g
z:
	as = 0
	dk = m.G1
	dl = Fn8746(m, l3, l1+l2<<2, b+64, as, b+96, l2, ao, dk+43726, as)
	a = m.M
	if dl < as {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aT != 0 {
		at = aT
		goto ar
	}
	dm = m.G31
	aU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aU {
		goto as
	}
	dn = m.G31
	*(*int32)(unsafe.Add(a, uint32(dn))) = aU + 1
as:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	at = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		au = aW
		goto at
	}
	do = m.G30
	aX = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aX {
		goto au
	}
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(dp))) = aX + 1
au:
	aY = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	au = aY
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ != 0 {
		av = aZ
		goto av
	}
	dq = m.G30
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a0 {
		goto aw
	}
	dr = m.G30
	*(*int32)(unsafe.Add(a, uint32(dr))) = a0 + 1
aw:
	a1 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	av = a1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 0 {
		aw = a2
		goto ax
	}
	ds = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < a3 {
		goto ay
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = a3 + 1
ay:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	aw = a4
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 != 0 {
		ax = a5
		goto az
	}
	du = m.G30
	a6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a6 {
		goto aA
	}
	dv = m.G30
	*(*int32)(unsafe.Add(a, uint32(dv))) = a6 + 1
aA:
	a7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	ax = a7
az:
	if l2 != 0 {
		C = ax
		D = at
		E = au
		h = av
		F = aw
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dw != 0 {
		C = ax
		D = at
		E = au
		h = av
		F = aw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 43726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 123923
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, R+123345, b+32)
	a = m.M
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	goto z
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	goto A
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	goto B
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	if az != 0 {
		bg = az
		goto aF
	}
	dA = m.G31
	be = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < be {
		goto aG
	}
	dB = m.G31
	*(*int32)(unsafe.Add(a, uint32(dB))) = be + 1
aG:
	bf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = bf
aF:
	if aA != 0 {
		bj = aA
		goto aH
	}
	dC = m.G30
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto aI
	}
	dD = m.G30
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
aI:
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = bi
aH:
	dE = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bk {
		goto aJ
	}
	dF = m.G30
	*(*int32)(unsafe.Add(a, uint32(dF))) = bk + 1
aJ:
	dG = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	dH = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bl {
		goto aK
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bl + 1
aK:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = m.G30
	bm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bm {
		goto aL
	}
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(dL))) = bm + 1
aL:
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	dM = m.G5
	C = aC
	D = bg
	E = bj
	h = aC
	F = dM
	goto u
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bc + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	az = U
	aA = bb
	goto G
aq:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ba {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ba + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bb = T
	goto H
ad:
	br = x + 7301
	goto ae
af:
	bs = 1
	goto ag
ah:
	bt = x + 123923
	goto ai
ak:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	if H == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aO:
	dY = m.G31
	if h == dY {
		goto J
	}
	dZ = m.G30
	if h == dZ {
		goto J
	}
	d0 = m.G5
	if h != d0 {
		goto aP
	}
J:
	d1 = m.G31
	bV = base.B2i32(h == d1)
aQ:
	d2 = m.G31
	d3 = m.G30
	if bV != 0 {
		goto aR
	}
	e = d2
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
aT:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G43
	if d4 != d5 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + 1
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bY + 1
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d6 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[55])))
	if b1 == 0 {
		goto aX
	}
	I = z
	b3 = b + 64
	q = b1
	J = p
	b4 = 1
aY:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b5 + 1
aZ:
	j = m.Env.PyObject_Vectorcall(m, I, b3, b4, q)
	a = m.M
	if J == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto L
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if j != 0 {
		goto a0
	}
	v = 146
b:
	cX = m.G1
	Fn8628(m, cX+43722, v, cX+775)
	a = m.M
	l = 0
	goto e
O:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	v = cW
	goto b
P:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		v = af
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		v = af
		goto b
	}
	cV = ae
	cW = af
	goto O
c:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if t == 0 {
		v = u
		goto b
	}
	ae = t
	af = u
	goto P
R:
	t = cQ
	k = c
	u = 146
	goto c
aP:
	bT = 0
	bU = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bU < bT {
		cQ = bT
		goto R
	}
	bV = bU
	goto aQ
aR:
	e = d3
	goto aS
a:
	cP = m.G1
	Fn8628(m, cP+43722, g, cP+775)
	a = m.M
	l = ci
	goto e
x:
	cq = m.Env.PyObject_IsInstance(m, G, r)
	a = m.M
	if cq != -1 {
		goto a1
	}
	t = 0
	k = r
	u = 222
	goto c
aX:
	aK = 146
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		t = e
		k = z
		u = aK
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		t = e
		k = z
		u = aK
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = e
	k = z
	u = aK
	goto c
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	d7 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[55])))
	if b2 == aF {
		cQ = e
		goto R
	}
	I = c
	b3 = b + 68
	q = b2
	J = aF
	b4 = -2147483648
	goto aY
a0:
	d8 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[56])))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cf == 0 {
		goto a2
	}
	ea = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, j, ce)
	a = m.M
	aG = ea
a3:
	if aG != 0 {
		goto a4
	}
	cY = 146
	ag = j
	goto al
a2:
	eb = m.Env.PyObject_GetAttr(m, j, ce)
	a = m.M
	aG = eb
	goto a3
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	ci = 0
	K = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
	aH = Fn8619(m, K+803260, ci, ec, d, ed, ee, ef)
	a = m.M
	if aH == 0 {
		g = 148
		goto a
	}
	eg = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(aH)+64)) = aI
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cj + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	ck = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[58])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[61])))
	ei = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aJ, ei)
	a = m.M
	if L == 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		r = L
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cl + 1
	r = L
	goto x
a6:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto T
	}
	ej = m.G11
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, cm, ek)
	a = m.M
	if el != 0 {
		goto a7
	}
	g = 222
	goto a
T:
	cn = Fn8635(m, aJ)
	a = m.M
	if cn != 0 {
		r = cn
		goto x
	}
	g = 222
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if cq != 0 {
		goto a8
	}
	em = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[62])))
	en = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cu == 0 {
		goto a9
	}
	eo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, G, ct)
	a = m.M
	f = eo
ba:
	if f != 0 {
		goto bb
	}
	g = 223
	goto a
bc:
	if ab <= 1073741823 {
		goto bd
	}
	v = 223
	goto b
a8:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eC = m.G5
	if s == eC {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O < 1073741824 {
		goto be
	}
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+87)))
	if eE&16 == 0 {
		goto V
	}
f:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	B = Fn8626(m, eK, b+68, -2147483647, aN)
	a = m.M
	if B != 0 {
		goto bf
	}
	g = 226
	goto a
a9:
	ep = m.Env.PyObject_GetAttr(m, G, ct)
	a = m.M
	f = ep
	goto ba
bb:
	eq = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[63])))
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cw == 0 {
		goto bg
	}
	es = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, cv)
	a = m.M
	i = es
bh:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto bc
	}
	if 1073741823 < ab {
		goto W
	}
	cx = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	eu = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[64])))
	ev = m.G5
	if aL == ev {
		goto bi
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	ex = m.G17
	if cy == ex {
		goto X
	}
	if ew&268435456 == 0 {
		goto X
	}
bi:
	ey = m.Env.PyNumber_Remainder(m, aL, i)
	a = m.M
	A = ey
bj:
	if A != 0 {
		goto bk
	}
	ae = i
	af = 223
	goto P
bg:
	et = m.Env.PyObject_GetAttr(m, f, cv)
	a = m.M
	i = et
	goto bh
X:
	ez = m.Env.PyUnicode_Format(m, aL, i)
	a = m.M
	A = ez
	goto bj
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	N = Fn8626(m, eB, b+68, -2147483647, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	ac = 223
	if N == 0 {
		g = ac
		goto a
	}
	cE = 0
	Fn8661(m, N, cE, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cF {
		g = ac
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cG
	if cG != 0 {
		g = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = ac
	goto a
V:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[65])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = m.Env.PyNumber_Multiply(m, eI, eJ)
	a = m.M
	if cH != 0 {
		goto bl
	}
	g = 225
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
	eF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+84))
	if O == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if eG&268435456 != 0 {
		goto f
	}
	goto V
bl:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto f
bf:
	cK = 0
	ad = Fn8773(m, B, cK, cK)
	a = m.M
	if ad == 0 {
		t = aN
		k = B
		u = 226
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		l = ad
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	if cM != 0 {
		l = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = ad
	goto e
bd:
	cN = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	cO = 223
	if cN != 0 {
		v = cO
		goto b
	}
	cV = f
	cW = cO
	goto O
}
func Fn9422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, dg, b, c, dh, di, aW, dj, dk, dl, aX, dm, ar, r, dn, aY int32
	var as, aZ, at, a0, do, y, i, j, s, a1, dp, dq, dr, a2, F, a3 int32
	var a4, a5, a6, Q, ds, a7, dt, R, a8, du, au, dv, G, a9, ba, dw int32
	var dx, dy, bb, k, dz, bc, dA, bd, dB, dC, g, be, bf, bg, dD, dE int32
	var z, H, bh, bi, av, bj, bk, n, S, t, T, aw, U, bl, bm, bn int32
	var bo, ax, dF, V, bp, bq, br, ay, az, bs, dG, l, dH, dI, A, B int32
	var bt, bu, aA, bv, bw, o, u, W, X, aB, aC, bx, by, bz, bA, v int32
	var bB, aD, dJ, dK, aE, bC, bD, I, dL, dM, dN, dO, bE, bF, bG, bH int32
	var bI, bJ, Y, dP, dQ, bK, bL, bM, bN, dR, J, h, bO, dS, bP, dT int32
	var dU, dV, dW, dX, dY, dZ, p, bQ, d0, d1, aF, bR, bS, bT, bU, bV int32
	var w, bW, d2, d3, d4, d5, q, d6, bX, d7, d8, aG, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, d9, aH, x, ea, ca, aI, cb, aJ int32
	var cc, eb, Z, aa, ab, ec, cd, aK, ce, cf, K, L, N, cg, ch, ci int32
	var cj, ck, cl, ac, aL, aM, cm, cn, ad, co, cp, aN, aO, aP, aQ, cq int32
	var ae, cr, cs, ed, ee, af, ct, cu, ef, cv, eg, aR, eh, cw, cx, ei int32
	var ej, ek, el, aS, aT, cy, em, cz, aU, cA, en, cB, ag, cC, cD, d int32
	var e, cE, ah, cF, cG, cH, ai, cI, cJ, cK, cL, cM, cN, C, cO, cP int32
	var eo, ep, aj, cQ, cR, cS, cT, cU, D, ak, al, eq, er, am, cV, cW int32
	var cX, cY, cZ, c0, aV, O, c1, an, c2, c3, c4, c5, c6, c7, f, ao int32
	var c8, c9, P, ap, da, db, aq, dc, dd, es, de, et, df int32
	var eu int64
	_ = er
	E = 0
	dg = m.G0
	b = dg - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dh {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		df = E
	}
ab:
	m.G0 = b + 64
	return df
A:
	et = *(*int32)(unsafe.Add(a, uint32(b)+60))
	df = et
	goto ab
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto A
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = db
	if db != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
f:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if es == 0 {
		goto c
	}
	de = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, de+8094, P, de+967)
	a = m.M
	goto c
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		P = f
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		P = f
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		P = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	P = f
	goto d
a:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == cE {
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == cH {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	if d == cK {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	cN = m.G1
	Fn8947(m, cN+8060, e, cN+967)
	a = m.M
	Fn8948(m, l1, b+56, b+48, b+52)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cO + 1
ac:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b, int32(-2147483647), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if aj != 0 {
		goto ad
	}
	O = 1239
ae:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = y
	if an == 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c3
	if c3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		f = O
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		f = O
		goto b
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		f = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = O
	goto b
C:
	d = 0
	e = 1223
	goto a
af:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cy {
		cz = aT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cy + 1
	em = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cz = em
ag:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cz
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cA {
		cB = aU
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cA + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = en
ah:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cB
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if ag == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
D:
	aQ = 0
	Fn8899(m, aQ)
	a = m.M
	Fn8899(m, aQ)
	a = m.M
	Fn8899(m, aQ)
	a = m.M
	cq = m.G1
	Fn8947(m, cq+8060, 1243, cq+967)
	a = m.M
	Fn8948(m, l1, b+52, b+48, b+56)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr + 1
ai:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[66])))
	af = m.Env.PyObject_VectorcallMethod(m, ee, b, int32(-2147483647), cs)
	a = m.M
	Fn8899(m, ae)
	a = m.M
	if af != 0 {
		goto aj
	}
	Fn8949(m, l1, aN, aO, aP)
	a = m.M
	f = 1245
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
al:
	aL = 1229
	aM = 0
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		d = aM
		e = aL
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		d = aM
		e = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = aM
	e = aL
	goto a
E:
	if K == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	ac = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ac != 0 {
		goto af
	}
	P = 1249
	goto d
F:
	if bJ == 0 {
		goto am
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dQ = m.G59
	if dP != dQ {
		goto an
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		J = bK
		goto p
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	J = bM
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		bP = J
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = dS
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eu = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dY
	dZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p == 0 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + 1
ap:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[68])))
	aF = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483643), p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto G
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if aF != 0 {
		b2 = aF
		goto I
	}
	d = bT
	e = 1229
	goto a
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	if l2 != 0 {
		K = bI
		L = bG
		N = bH
		goto E
	}
	aN = bI
	aO = bG
	aP = bH
	goto D
Z:
	di = m.G5
	if l2 == di {
		goto aq
	}
	aW = 1215
	if l2 == 0 {
		f = aW
		goto b
	}
	dj = m.G1
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetString(m, dl, dj+78268)
	a = m.M
	f = aW
	goto b
aq:
	aX = b + 4
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ar = dm
ar:
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	if r == 0 {
		goto as
	}
	dn = m.G5
	if r != dn {
		goto at
	}
as:
	aY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aY != 0 {
		ar = aY
		goto ar
	}
	as = 0
	y = as
	i = as
	j = as
au:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
av:
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	a2 = 0
	F = m.Env.PyObject_VectorcallMethod(m, dr, b, int32(-2147483646), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if F != 0 {
		goto aw
	}
	d = a2
	e = 1222
	goto a
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ + 1
ax:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ay:
	do = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	y = r
	i = at
	j = do
	goto au
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = m.G5
	if Q == ds {
		goto az
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a7 {
		R = Q
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = dt
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	V = R
	bp = R
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		l = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = dG
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dI = m.G43
	if dH == dI {
		goto aD
	}
	o = ay
	u = l
	W = aX
	X = -2147483648
q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aC = Fn8957(m, u, W, X, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if o == aB {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if aC != 0 {
		goto aE
	}
	d = 0
	e = 1225
	goto a
az:
	a8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[70])))
	au = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[71])))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, du, au, dv)
	a = m.M
	if G == 0 {
		goto aF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		k = G
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	k = G
N:
	dz = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[72])))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bd == 0 {
		goto aG
	}
	dB = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, k, bc)
	a = m.M
	g = dB
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	be = 1223
	if g == 0 {
		d = k
		e = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = m.G43
	if dD == dE {
		goto aI
	}
	n = 0
	S = aX
	t = g
	T = -2147483648
s:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	U = Fn8957(m, t, S, T, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	if n == aw {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	if U == ax {
		d = ax
		e = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = dF
	bp = U
	goto aB
aF:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aJ
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, ba, dx)
	a = m.M
	if dy == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bb = Fn8967(m, au)
	a = m.M
	if bb == 0 {
		goto C
	}
	k = bb
	goto N
aG:
	dC = m.Env.PyObject_GetAttr(m, k, bc)
	a = m.M
	g = dC
	goto aH
aI:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	av = 1
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		n = H
		S = b
		t = z
		T = av
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		n = H
		S = b
		t = z
		T = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = H
	S = b
	t = z
	T = av
	goto s
aD:
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	aA = 1
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		o = A
		u = B
		W = b
		X = aA
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		o = A
		u = B
		W = b
		X = aA
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = A
	u = B
	W = b
	X = aA
	goto q
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bB + 1
aO:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aE = m.Env.PyObject_VectorcallMethod(m, dK, b, int32(-2147483647), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if aE == 0 {
		d = aD
		e = 1226
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dL = m.G31
	if I == dL {
		goto R
	}
	dM = m.G30
	if I == dM {
		goto R
	}
	dN = m.G5
	if I != dN {
		goto aP
	}
R:
	dO = m.G31
	bJ = base.B2i32(I == dO)
	goto F
aP:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if bE <= bF {
		bJ = bF
		goto F
	}
	d = bE
	e = 1227
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	if i == b3 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aH = d9
aQ:
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	if x == 0 {
		goto aR
	}
	ea = m.G5
	if x != ea {
		goto aS
	}
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if ca != 0 {
		aH = ca
		goto aQ
	}
	aI = 0
	Z = aI
	aa = aI
	ab = aI
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cd = Fn9287(m, l0, ec, b+60)
	a = m.M
	if cd == 1 {
		goto ak
	}
	if cd != 0 {
		aN = Z
		aO = aa
		aP = ab
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	K = Z
	L = aa
	N = ab
	goto E
am:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bW + 1
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	d5 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d6
	if q == 0 {
		goto aV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bX + 1
aW:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[75])))
	aG = m.Env.PyObject_VectorcallMethod(m, d8, b, int32(-2147483644), q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aG != 0 {
		b2 = aG
		goto I
	}
aV:
	d = 0
	e = 1236
	goto a
an:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		J = Y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = dR
	goto p
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cb + 1
aX:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cc + 1
aY:
	eb = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	Z = aJ
	aa = x
	ab = eb
	goto aT
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	ef = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < cv {
		goto aZ
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = cv + 1
aZ:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eh
	cw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	ei = m.Env.PyThreadState_Get(m)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+48))
	el = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8992(m, ei, ej, ek, el)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn8949(m, l1, aN, aO, aP)
	a = m.M
	f = 1247
	goto b
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	cU = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al == 0 {
		goto Y
	}
	eq = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if eq == D {
		goto Y
	}
	er = m.Env.PyException_SetTraceback(m, al, D)
	a = m.M
Y:
	am = *(*int32)(unsafe.Add(a, uint32(cU)+88))
	*(*int32)(unsafe.Add(a, uint32(cU)+88)) = al
	if am == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	O = 1240
	goto ae
}
func Fn9993(m *base.Module) int32 {
	a := m.M
	var a8, b, ad, c, B, a9, ba, bb, bc, bd, ae, d, be, bf, bg, bh int32
	var bi, bj, bk, bl, af, C, bm, bn, bo, bp, bq, ag, g, br, bs, ah int32
	var bt, bu, bv, bw, ai, o, bx, by, bz, bA, bB, bC, aj, e, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, ak, h, bL, bM, bN, bO, bP, bQ, bR, al int32
	var D, bS, bT, bU, bV, bW, am, p, bX, bY, bZ, b0, b1, b2, an, E int32
	var b3, b4, b5, b6, b7, ao, q, b8, b9, ca, cb, cc, cd, ap, r, ce int32
	var cf, cg, ch, ci, cj, aq, F, ck, cl, cm, cn, co, ar, as, Z, cp int32
	var cq, cr, cs, at, G, ct, cu, cv, cw, cx, au, H, cy, cz, cA, cB int32
	var cC, av, aw, aa, cD, cE, cF, cG, ax, I, cH, cI, cJ, cK, cL, ay int32
	var J, cM, cN, cO, cP, cQ, az, K, cR, cS, cT, cU, cV, aA, i, cW int32
	var cX, cY, cZ, c0, c1, c2, aB, L, c3, c4, c5, c6, c7, aC, N, c8 int32
	var c9, da, db, dc, aD, s, dd, de, df, dg, dh, di, aE, O, dj, dk int32
	var dl, dm, dn, aF, j, do, dp, dq, dr, ds, dt, du, aG, P, dv, dw int32
	var dx, dy, dz, aH, t, dA, dB, dC, dD, dE, dF, aI, Q, dG, dH, dI int32
	var dJ, dK, aJ, u, dL, dM, dN, dO, dP, dQ, aK, k, dR, dS, dT, dU int32
	var dV, dW, dX, aL, v, dY, dZ, d0, d1, d2, d3, aM, f, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, aN, R, ec, ed, ee, ef, eg, aO, w, eh, ei int32
	var ej, ek, el, em, aP, l, en, eo, ep, eq, er, es, et, aQ, x, eu int32
	var aR, ev, ew, ex, ey, aS, S, ez, eA, eB, eC, eD, aT, y, eE, eF int32
	var eG, eH, eI, eJ, aU, z, eK, eL, eM, eN, eO, eP, aV, T, eQ, eR int32
	var eS, eT, eU, aW, A, eV, eW, eX, eY, eZ, e0, aX, n, e1, e2, e3 int32
	var e4, e5, e6, e7, aY, U, e8, e9, fa, fb, fc, aZ, V, fd, fe, ff int32
	var fg, fh, a0, W, fi, fj, fk, fl, fm, a1, X, fn, fo, fp, fq, fr int32
	var a2, a3, a4, ab, a5, ac, a6, a7, Y int32
	a8 = m.G0
	b = a8 - 208
	m.G0 = b
	ad = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Y = ad
		goto b
	}
	B = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	ae = Fn10023(m, b+188, b+192, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81]))) = ae
	if ae == 0 {
		goto a
	}
	d = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	af = Fn10023(m, b+184, b+192, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[91])))
	ag = Fn10023(m, b+180, b+192, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	ai = Fn10023(m, b+176, b+192, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))) = ai
	if ai == 0 {
		goto a
	}
	o = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	aj = Fn10023(m, b+172, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	ak = Fn10023(m, b+168, b+192, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	al = Fn10023(m, b+164, b+192, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	am = Fn10023(m, b+160, b+192, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	an = Fn10023(m, b+156, b+192, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	ao = Fn10023(m, b+152, b+192, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	ap = Fn10023(m, b+148, b+192, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	aq = Fn10023(m, b+144, b+192, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[80])))
	ar = Fn10023(m, b+140, b+192, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[124]))) = ar
	if ar == 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = as
	Z = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	cr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	cs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[127])))
	at = Fn10023(m, b+136, b+192, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[128]))) = at
	if at == as {
		goto a
	}
	G = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[78])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[130])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	au = Fn10023(m, b+132, b+192, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131]))) = au
	if au == 0 {
		goto a
	}
	H = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	av = Fn10023(m, b+128, b+192, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134]))) = av
	if av == 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	aa = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[78])))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[126])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[136])))
	ax = Fn10023(m, b+124, b+192, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[137]))) = ax
	if ax == aw {
		goto a
	}
	I = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[139])))
	cL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	ay = Fn10023(m, b+120, b+192, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140]))) = ay
	if ay == 0 {
		goto a
	}
	J = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[78])))
	cP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	az = Fn10023(m, b+116, b+192, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[143]))) = az
	if az == 0 {
		goto a
	}
	K = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78])))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	aA = Fn10023(m, b+112, b+192, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147]))) = aA
	if aA == 0 {
		goto a
	}
	i = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	aB = Fn10023(m, b+108, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153]))) = aB
	if aB == 0 {
		goto a
	}
	L = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[78])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[156])))
	aC = Fn10023(m, b+104, b+192, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157]))) = aC
	if aC == 0 {
		goto a
	}
	N = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	db = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[159])))
	dc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[160])))
	aD = Fn10023(m, b+100, b+192, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	dh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	di = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	aE = Fn10023(m, b+96, b+192, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165]))) = aE
	if aE == 0 {
		goto a
	}
	O = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[145])))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[167])))
	aF = Fn10023(m, b+92, b+192, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[168]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	aG = Fn10023(m, b+88, b+192, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))) = aG
	if aG == 0 {
		goto a
	}
	P = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	dy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	dz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[156])))
	aH = Fn10023(m, b+84, b+192, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174]))) = aH
	if aH == 0 {
		goto a
	}
	t = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	aI = Fn10023(m, b+80, b+192, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178]))) = aI
	if aI == 0 {
		goto a
	}
	Q = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[78])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	aJ = Fn10023(m, b+76, b+192, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	dP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	aK = Fn10023(m, b+72, b+192, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186]))) = aK
	if aK == 0 {
		goto a
	}
	k = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	aL = Fn10023(m, b+68, b+192, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189]))) = aL
	if aL == 0 {
		goto a
	}
	v = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	aM = Fn10023(m, b+64, b+192, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194]))) = aM
	if aM == 0 {
		goto a
	}
	f = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	aN = Fn10023(m, b+60, b+192, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199]))) = aN
	if aN == 0 {
		goto a
	}
	R = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78])))
	ef = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[201])))
	eg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[202])))
	aO = Fn10023(m, b+56, b+192, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[203]))) = aO
	if aO == 0 {
		goto a
	}
	w = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78])))
	el = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	em = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	aP = Fn10023(m, b+52, b+192, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207]))) = aP
	if aP == 0 {
		goto a
	}
	l = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	aQ = Fn10023(m, b+48, b+192, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210]))) = aQ
	if aQ == 0 {
		goto a
	}
	x = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eu
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aR
	ev = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[78])))
	ex = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	ey = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	aS = Fn10023(m, b+44, b+192, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213]))) = aS
	if aS == 0 {
		goto a
	}
	S = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[78])))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[159])))
	eD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
	aT = Fn10023(m, b+40, b+192, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216]))) = aT
	if aT == 0 {
		goto a
	}
	y = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
	eI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218])))
	eJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	aU = Fn10023(m, b+36, b+192, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220]))) = aU
	if aU == 0 {
		goto a
	}
	z = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222])))
	aV = Fn10023(m, b+32, b+192, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[223]))) = aV
	if aV == 0 {
		goto a
	}
	T = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
	eT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	eU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[225])))
	aW = Fn10023(m, b+28, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[226]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[229])))
	aX = Fn10023(m, b+24, b+192, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[230]))) = aX
	if aX == 0 {
		goto a
	}
	n = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	aY = Fn10023(m, b+20, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233]))) = aY
	if aY == 0 {
		goto a
	}
	U = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[235])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[236])))
	aZ = Fn10023(m, b+16, b+192, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[237]))) = aZ
	if aZ == 0 {
		goto a
	}
	V = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[78])))
	fg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[227])))
	fh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[239])))
	a0 = Fn10023(m, b+12, b+192, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[240]))) = a0
	if a0 == 0 {
		goto a
	}
	W = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[78])))
	fl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[242])))
	fm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[243])))
	a1 = Fn10023(m, b+8, b+192, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[244]))) = a1
	if a1 == 0 {
		goto a
	}
	X = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[78])))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[246])))
	fr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[247])))
	a2 = Fn10023(m, b+4, b+192, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[248]))) = a2
	if a2 == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		Y = 0
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	ab = 0
	if a4 == ab {
		a7 = ab
		goto c
	}
	Y = ab
b:
	m.G0 = b + 208
	return Y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = a7
	goto b
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		Y = ad
		goto b
	}
	ac = -1
	a6 = a5 + ac
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		Y = ac
		goto b
	}
	a7 = ac
	goto c
}
func Fn10989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, bo, d2, aj, bp, aQ, bq, aR, br, d3, d4, aS, bs, aT, bt int32
	var ak, d5, d6, d7, d8, d9, bu, aU, aV, bv, ea, bw, bx, aW, B, C int32
	var eb, ec, ed, ee, by, f, bz, aX, al, ef, eg, o, bA, bB, eh, ei int32
	var ej, ek, bC, bD, bE, bF, bG, bH, bI, bJ, el, bK, em, bL, en, eo int32
	var k, aY, bM, aZ, ep, eq, p, bN, a0, bO, bP, bQ, bR, er, es, a1 int32
	var c, bS, a2, bT, bU, bV, et, bW, bX, eu, bY, ev, ew, bZ, ex, b0 int32
	var ey, ez, h, b1, eA, b2, eB, b3, eC, eD, d, D, b4, eE, eF, b5 int32
	var b6, am, b7, eG, b8, a3, b9, ca, L, eH, eI, eJ, eK, a4, cb, cc int32
	var cd, eL, eM, eN, an, ce, a5, cf, cg, ch, a6, N, O, ci, cj, j int32
	var ck, cl, eO, a7, t, P, cm, eP, eQ, cn, co, cp, cq, cr, cs, e int32
	var g, ct, eR, a8, eS, Q, cu, cv, eT, eU, eV, cw, q, eW, cx, eX int32
	var cy, eY, eZ, u, cz, cA, E, cB, cC, cD, l, cE, cF, cG, cH, e0 int32
	var e1, e2, e3, cI, cJ, e4, ao, e5, ap, e6, e7, n, cK, cL, e8, e9 int32
	var aq, cM, a9, cN, cO, cP, cQ, cR, fa, fb, i, cS, v, cT, fc, cU int32
	var fd, fe, cV, ff, fg, ar, cW, cX, cY, cZ, c0, c1, c2, c3, c4, fh int32
	var c5, c6, fi, fj, as, c7, c8, c9, da, db, dc, dd, de, df, fk, dg int32
	var fl, dh, di, dj, R, dk, dl, dm, dn, fm, do, dp, fn, fo, fp, ba int32
	var bb, dq, dr, ds, dt, at, au, bc, bd, be, bf, bg, s, S, T, F int32
	var U, V, W, X, Y, Z, du, dv, dw, dx, dy, dz, dA, dB, av, dC int32
	var dD, dE, bh, bi, bj, bk, bl, bm, bn, aa, ab, ac, ad, ae, af, ag int32
	var dF, dG, aw, ax, ay, az, aA, w, dH, dI, G, H, I, J, K, dJ int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, dK, dL, x, y, z, A int32
	var dM, dN, dO, dP, dQ, dR, r, aL, dS, dT, aM, dU, dV, ah, aN, fq int32
	var fr, fs, aO, dW, dX, aP, dY, dZ, d0, ai int32
	var ft int64
	_, _, _, _, _ = d7, eK, eN, fp, fs
	d1 = m.G0
	b = d1 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bo = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	ft = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	if l3 == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto y
	}
	bp = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto z
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 41440
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 30434
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ak+123345, b+48)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == 0 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dY {
		goto m
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dZ
	if dZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	d0 = m.G1
	Fn10781(m, d0+41394, 296, d0+933)
	a = m.M
	ai = 0
f:
	m.G0 = b + 128
	return ai
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aO == 0 {
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dW {
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dX
	if dX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 41440
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN + 30434
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+123345, b+80)
	a = m.M
	goto d
al:
	ah = B + 2
	goto a
am:
	ah = B + 3
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	o = m.Env.PyObject_VectorcallMethod(m, eg, b+112, int32(-2147483647), al)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if o != 0 {
		goto ao
	}
	at = al
	au = 297
n:
	bc = 0
	G = bc
	H = at
	I = bc
	J = bc
	K = au
b:
	dJ = m.G1
	Fn10781(m, dJ+41394, K, dJ+933)
	a = m.M
	aB = 0
	aC = G
	aD = H
	aE = I
	aF = J
B:
	if aC == 0 {
		x = aB
		y = aD
		z = aE
		A = aF
		goto o
	}
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dK {
		x = aG
		y = aI
		z = aJ
		A = aK
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dL
	if dL != 0 {
		x = aG
		y = aI
		z = aJ
		A = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	x = aG
	y = aI
	z = aJ
	A = aK
o:
	if z == 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto p
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	if dP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if y == 0 {
		r = x
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		r = x
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		r = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dS {
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dT
	if dT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		ai = r
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		ai = r
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dV
	if dV != 0 {
		ai = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ai = r
	goto f
C:
	bu = (2 - l2) & 3
	if bu == 0 {
		aW = l2
		goto aq
	}
	aU = l2
	aV = b + 104 + l2<<2
	bv = bu
ar:
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ea == 0 {
		ah = aU
		goto a
	}
	bw = aU + 1
	bx = bv + -1
	if bx != 0 {
		aU = bw
		aV = aV + 4
		bv = bx
		goto ar
	}
	aW = bw
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aW
	C = b + 104 + aW<<2
as:
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if eb == 0 {
		ah = B
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if ec != 0 {
		goto at
	}
	ah = B + 1
	goto a
ai:
	d8 = m.G1
	d9 = Fn10947(m, l3, bp, b+112, b+104, l2, aj, d8+41440)
	a = m.M
	if d9 < 0 {
		goto d
	}
	goto C
y:
	if l2 != 2 {
		goto ak
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bs {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bs + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bt {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bt + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	goto g
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = br + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	d3 = m.G1
	d4 = Fn10947(m, l3, bp, b+112, b+104, l2, aj, d3+41440)
	a = m.M
	if d4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bq + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto z
at:
	ed = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ed == 0 {
		goto al
	}
	ee = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if ee == 0 {
		goto am
	}
	by = B + 4
	if by != 2 {
		B = by
		C = C + 16
		goto as
	}
	goto g
h:
	if w == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	G = ax
	H = aw
	I = az
	J = ay
	K = aA
	goto b
t:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		aw = aa
		ax = ab
		ay = ac
		az = ad
		aA = af
		w = ag
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		aw = aa
		ax = ab
		ay = ac
		az = ad
		aA = af
		w = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aw = aa
	ax = ab
	ay = ac
	az = ad
	aA = af
	w = ag
	goto h
D:
	if bl == 0 {
		aw = bh
		ax = bi
		ay = bj
		az = bk
		aA = bm
		w = bn
		goto h
	}
	aa = bh
	ab = bi
	ac = bj
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto t
E:
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	bh = dw
	bi = dx
	bj = dy
	bk = dz
	bl = dA
	bm = dB
	bn = dC
	goto D
i:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto G
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Y == 0 {
		bh = S
		bi = T
		bj = U
		bk = V
		bl = W
		bm = X
		bn = Z
		goto D
	}
	dw = S
	dx = T
	dy = U
	dz = V
	dA = W
	dB = X
	av = Y
	dC = Z
	goto E
H:
	s = 0
	if be == s {
		G = bd
		H = s
		I = bf
		J = s
		K = bg
		goto b
	}
	S = s
	T = bd
	F = be
	U = s
	V = bf
	W = s
	X = bg
	Y = s
	Z = s
	goto i
ao:
	eh = m.G31
	if o == eh {
		goto I
	}
	ei = m.G30
	if o == ei {
		goto I
	}
	ej = m.G5
	if o != ej {
		goto ay
	}
I:
	ek = m.G31
	bE = base.B2i32(o == ek)
az:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if bE == 0 {
		goto aA
	}
	bH = m.G30
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		r = bH
		goto c
	}
	bJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	r = bJ
	goto c
ay:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bC <= bD {
		bE = bD
		goto az
	}
	bd = 0
	be = o
	bf = bC
	bg = 297
	goto H
aA:
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[252])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bL == 0 {
		goto aB
	}
	en = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	k = en
aC:
	aY = 299
	if k == 0 {
		at = al
		au = aY
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
aD:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	p = m.Env.PyObject_VectorcallMethod(m, eq, b+112, int32(-2147483647), aZ)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto u
	}
	a0 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		bP = a0
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
aE:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if p == 0 {
		at = aZ
		au = aY
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	a1 = 0
	c = m.Env.PyObject_VectorcallMethod(m, es, b+112, int32(-2147483646), a1)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto v
	}
	a2 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		bU = a2
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT
aG:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if c == 0 {
		at = a1
		au = aY
		goto n
	}
	et = m.G5
	if c != et {
		goto aH
	}
	bW = m.G30
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	eu = m.G5
	if 1073741823 < bX {
		dr = bW
		ds = eu
		goto aI
	}
	bY = m.G30
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	ev = m.G5
	dr = bY
	ds = ev
aI:
	dt = 0
	aG = dr
	aH = ds
	aI = dt
	aJ = 0
	aK = dt
	goto ap
aB:
	eo = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	k = eo
	goto aC
aH:
	ew = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[255])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b0 == 0 {
		goto aJ
	}
	ey = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	h = ey
aK:
	if h != 0 {
		goto aL
	}
	b1 = 0
	G = c
	H = a1
	I = b1
	J = b1
	K = 302
	goto b
aJ:
	ez = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	h = ez
	goto aK
aL:
	eA = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[256])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b3 == 0 {
		goto aM
	}
	eC = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	d = eC
aN:
	if d != 0 {
		goto aO
	}
	D = 0
	S = D
	T = c
	F = h
	U = D
	V = D
	W = D
	X = 302
	Y = D
	Z = D
	goto i
aM:
	eD = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	d = eD
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = m.G21
	if b4 == eE {
		goto aP
	}
	eF = m.G20
	if b4 != eF {
		goto aQ
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 != 2 {
		L = b5
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b7 {
		b8 = b6
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b7 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = eG
aR:
	a3 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b9 <= 1073741823 {
		cg = am
		ch = b9
		a6 = a3
		goto L
	}
	N = am
	O = a3
M:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		e = N
		g = O
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj == 0 {
		cq = N
		cr = d
		cs = O
		goto N
	}
	e = N
	g = O
j:
	ct = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[257])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[258])))
	eS = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a8, eS)
	a = m.M
	if Q == 0 {
		goto aS
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cu {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu + 1
	q = Q
O:
	eW = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[259])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cy == 0 {
		goto aT
	}
	eY = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, q, cx)
	a = m.M
	u = eY
aU:
	if u == 0 {
		dk = q
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto Q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	E = m.Env.PyNumber_Invert(m, u)
	a = m.M
	if E != 0 {
		goto aV
	}
	cB = 0
	dw = g
	dx = c
	dy = e
	dz = h
	dA = cB
	dB = 303
	av = u
	dC = cB
	goto E
w:
	dq = 0
	aa = dq
	ab = c
	ac = ba
	ad = h
	ae = d
	af = bb
	ag = dq
	goto t
R:
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	fm = Fn10962(m)
	a = m.M
	if fm != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	do = m.G1
	if t != 0 {
		goto aX
	}
	dp = 30434
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + dp
	fn = m.G25
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, do+59554, b+32)
	a = m.M
aW:
	bd = c
	be = t
	bf = h
	bg = 302
	goto H
N:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	e = cq
	g = cs
	goto j
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	t = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto a0
	}
	dl = 0
	goto R
U:
	ba = 0
	bb = 302
	goto w
aQ:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aZ
	}
	goto U
L:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ch + 1
	N = cg
	O = a6
	goto M
a1:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ce + 1
a2:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= cf {
		N = an
		O = a5
		goto M
	}
	cg = an
	ch = cf
	a6 = a5
	goto L
K:
	if L < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eH = m.G1
	eI = m.G25
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, eH+123429, b)
	a = m.M
	goto U
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 2 {
		goto a1
	}
	L = ca
	goto K
a3:
	a4 = 0
	cb = 302
	if L < a4 {
		ba = a4
		bb = cb
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cc = m.G1
	if L == 1 {
		goto a4
	}
	cd = 30434
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	eL = m.G25
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cc+59554, b+16)
	a = m.M
	ba = a4
	bb = cb
	goto w
a4:
	cd = 123923
	goto a5
a0:
	P = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		dl = 1
		goto R
	}
	cm = 0
	eP = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eQ = Fn10961(m, eP, 2)
	a = m.M
	if !(cm <= eQ) {
		cn = 0
		S = cn
		T = c
		F = t
		U = cm
		V = h
		W = cn
		X = 302
		Y = P
		Z = j
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		e = t
		g = P
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		e = t
		g = P
		goto j
	}
	cq = t
	cr = j
	cs = P
	goto N
V:
	G = c
	H = g
	I = h
	J = e
	K = 303
	goto b
aS:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a6
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cv, eU)
	a = m.M
	if eV == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cw = Fn10802(m, a8)
	a = m.M
	if cw == 0 {
		goto V
	}
	q = cw
	goto O
aT:
	eZ = m.Env.PyObject_GetAttr(m, q, cx)
	a = m.M
	u = eZ
	goto aU
P:
	aa = g
	ab = c
	ac = e
	ad = h
	ae = dk
	af = 303
	ag = 0
	goto t
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	l = Fn10948(m, h, E, 1)
	a = m.M
	if l == 0 {
		dk = E
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	e0 = m.G31
	if l == e0 {
		goto Z
	}
	e1 = m.G30
	if l == e1 {
		goto Z
	}
	e2 = m.G5
	if l != e2 {
		goto a7
	}
Z:
	e3 = m.G31
	cJ = base.B2i32(l == e3)
a8:
	e4 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[252])))
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cJ != 0 {
		goto a9
	}
	if ap == 0 {
		goto ba
	}
	e6 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	n = e6
bb:
	cK = 305
	if n == 0 {
		R = cK
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cL + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	aq = m.Env.PyObject_VectorcallMethod(m, e9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto x
	}
	a9 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		cO = a9
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto x
	}
	cO = cN
bd:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if aq == 0 {
		R = cK
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR == 0 {
		c4 = aq
		goto aa
	}
l:
	fh = m.G5
	if e == fh {
		goto be
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
bf:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	as = m.Env.PyObject_VectorcallMethod(m, fj, b+112, int32(-2147483647), c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	if as != 0 {
		goto bg
	}
	R = 310
k:
	G = c
	H = g
	I = l
	J = e
	K = R
	goto b
a7:
	cI = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cI {
		cJ = cI
		goto a8
	}
	R = 304
	goto k
ac:
	R = 307
	goto k
aa:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto l
a9:
	if ap == 0 {
		goto bh
	}
	fa = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	i = fa
bi:
	if i == 0 {
		goto ac
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cS + 1
bj:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto bk
	}
	cT = 0
	S = g
	T = c
	F = i
	U = e
	V = l
	W = i
	X = 307
	Y = cT
	Z = cT
	goto i
ba:
	e7 = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	n = e7
	goto bb
bh:
	fb = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	i = fb
	goto bi
bk:
	fc = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < cU {
		goto bl
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = cU + 1
bl:
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fe
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, fg, b+112, int32(-2147483644), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ar == 0 {
		goto ac
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto l
	}
	c4 = ar
	goto aa
ag:
	aB = dj
	aC = c
	aD = g
	aE = l
	aF = e
	goto B
be:
	de = m.G30
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	fk = m.G5
	if 1073741823 < df {
		dh = de
		di = fk
		goto bn
	}
	dg = m.G30
	*(*int32)(unsafe.Add(a, uint32(dg))) = df + 1
	fl = m.G5
	dh = dg
	di = fl
bn:
	aB = dh
	aC = c
	aD = g
	aE = l
	aF = di
	goto B
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	db = m.G31
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		dj = db
		goto ag
	}
	dd = m.G31
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	dj = dd
	goto ag
aX:
	dp = 123923
	goto aY
}
func Fn10991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, bq, d1, aj, br, aN, bs, aO, bt, d2, d3, aP, bu, aQ, bv int32
	var ak, d4, d5, d6, d7, d8, bw, aR, aS, bx, d9, by, bz, aT, B, C int32
	var ea, eb, ec, ed, bA, f, bB, aU, al, ee, ef, n, bC, bD, eg, eh int32
	var ei, ej, bE, bF, bG, bH, bI, bJ, bK, bL, ek, bM, el, bN, em, en int32
	var k, aV, bO, aW, eo, ep, o, bP, aX, bQ, bR, bS, bT, eq, er, aY int32
	var c, bU, aZ, bV, bW, bX, es, bY, bZ, et, b0, eu, ev, b1, ew, b2 int32
	var ex, ey, g, b3, ez, b4, eA, b5, eB, eC, e, D, b6, eD, eE, b7 int32
	var b8, am, b9, eF, ca, a0, cb, cc, L, eG, eH, eI, eJ, a1, cd, ce int32
	var cf, eK, eL, eM, an, cg, a2, ch, ci, cj, a3, N, O, ck, cl, j int32
	var cm, cn, eN, a4, t, P, co, eO, eP, cp, cq, cr, cs, ct, cu, h int32
	var d, cv, eQ, a5, eR, Q, cw, cx, eS, eT, eU, cy, q, eV, cz, eW int32
	var cA, eX, eY, u, cB, cC, E, cD, cE, cF, p, cG, cH, cI, cJ, eZ int32
	var e0, e1, e2, cK, cL, e3, ao, e4, ap, e5, e6, l, cM, cN, e7, e8 int32
	var aq, cO, a6, cP, cQ, cR, cS, cT, e9, fa, i, cU, v, cV, cW, fb int32
	var cX, fc, fd, fe, ff, ar, cY, cZ, c0, c1, c2, c3, c4, c5, c6, fg int32
	var c7, c8, fh, fi, as, c9, da, db, dc, dd, de, df, dg, dh, fj, di int32
	var fk, at, au, R, dj, dk, dl, dm, fl, dn, do, fm, fn, fo, a7, a8 int32
	var dp, dq, dr, ds, av, aw, a9, ba, bb, bc, bd, s, S, T, F, U int32
	var V, W, X, Y, Z, dt, du, dv, dw, dx, dy, dz, dA, ax, dB, dC int32
	var dD, be, bf, bg, bh, bi, bj, bk, aa, ab, ac, ad, ae, af, ag, dE int32
	var dF, ay, az, aA, aB, aC, w, dG, dH, G, H, I, J, K, dI, bl int32
	var bm, bn, bo, bp, aD, aE, aF, aG, aH, dJ, dK, x, y, z, A, dL int32
	var dM, dN, dO, dP, dQ, r, aI, dR, dS, aJ, dT, dU, ah, aK, fp, fq int32
	var fr, aL, dV, dW, aM, dX, dY, dZ, ai int32
	var fs int64
	_, _, _, _, _ = d6, eJ, eM, fo, fr
	d0 = m.G0
	b = d0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bq = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d1
	fs = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fs
	if l3 == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto A
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 36614
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 30434
	d4 = m.G10
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ak+123345, b+48)
	a = m.M
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	dZ = m.G1
	Fn10781(m, dZ+36568, 330, dZ+933)
	a = m.M
	ai = 0
f:
	m.G0 = b + 128
	return ai
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dV {
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dW
	if dW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 36614
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 30434
	fp = m.G10
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aK+123345, b+80)
	a = m.M
	goto d
ak:
	ah = B + 2
	goto a
al:
	ah = B + 3
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n = m.Env.PyObject_VectorcallMethod(m, ef, b+112, int32(-2147483647), al)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if n != 0 {
		goto an
	}
	av = al
	aw = 332
o:
	a9 = 0
	G = a9
	H = av
	I = a9
	J = a9
	K = aw
b:
	dI = m.G1
	Fn10781(m, dI+36568, K, dI+933)
	a = m.M
	bl = 0
	bm = G
	bn = H
	bo = I
	bp = J
ao:
	if bm == 0 {
		x = bl
		y = bn
		z = bo
		A = bp
		goto p
	}
	aD = bl
	aE = bm
	aF = bn
	aG = bo
	aH = bp
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		x = aD
		y = aF
		z = aG
		A = aH
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		x = aD
		y = aF
		z = aG
		A = aH
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	x = aD
	y = aF
	z = aG
	A = aH
p:
	if z == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dN {
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	if dO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		r = x
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dP {
		r = x
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dQ
	if dQ != 0 {
		r = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		ai = r
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		ai = r
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		ai = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ai = r
	goto f
C:
	bw = (2 - l2) & 3
	if bw == 0 {
		aT = l2
		goto aq
	}
	aR = l2
	aS = b + 104 + l2<<2
	bx = bw
ar:
	d9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if d9 == 0 {
		ah = aR
		goto a
	}
	by = aR + 1
	bz = bx + -1
	if bz != 0 {
		aR = by
		aS = aS + 4
		bx = bz
		goto ar
	}
	aT = by
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aT
	C = b + 104 + aT<<2
as:
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if ea == 0 {
		ah = B
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if eb != 0 {
		goto at
	}
	ah = B + 1
	goto a
ah:
	d7 = m.G1
	d8 = Fn10947(m, l3, br, b+112, b+104, l2, aj, d7+36614)
	a = m.M
	if d8 < 0 {
		goto d
	}
	goto C
z:
	if l2 != 2 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto g
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	d2 = m.G1
	d3 = Fn10947(m, l3, br, b+112, b+104, l2, aj, d2+36614)
	a = m.M
	if d3 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto A
at:
	ec = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ec == 0 {
		goto ak
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if ed == 0 {
		goto al
	}
	bA = B + 4
	if bA != 2 {
		B = bA
		C = C + 16
		goto as
	}
	goto g
h:
	if w == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	G = az
	H = ay
	I = aB
	J = aA
	K = aC
	goto b
u:
	dE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dE {
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = af
		w = ag
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF
	if dF != 0 {
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = af
		w = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = af
	w = ag
	goto h
D:
	if bi == 0 {
		ay = be
		az = bf
		aA = bg
		aB = bh
		aC = bj
		w = bk
		goto h
	}
	aa = be
	ab = bf
	ac = bg
	ad = bh
	ae = bi
	af = bj
	ag = bk
	goto u
E:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	be = dv
	bf = dw
	bg = dx
	bh = dy
	bi = dz
	bj = dA
	bk = dB
	goto D
i:
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Y == 0 {
		be = S
		bf = T
		bg = U
		bh = V
		bi = W
		bj = X
		bk = Z
		goto D
	}
	dv = S
	dw = T
	dx = U
	dy = V
	dz = W
	dA = X
	ax = Y
	dB = Z
	goto E
H:
	s = 0
	if bb == s {
		G = ba
		H = s
		I = bc
		J = s
		K = bd
		goto b
	}
	S = s
	T = ba
	F = bb
	U = s
	V = bc
	W = s
	X = bd
	Y = s
	Z = s
	goto i
an:
	eg = m.G31
	if n == eg {
		goto I
	}
	eh = m.G30
	if n == eh {
		goto I
	}
	ei = m.G5
	if n != ei {
		goto ay
	}
I:
	ej = m.G31
	bG = base.B2i32(n == ej)
az:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if bG == 0 {
		goto aA
	}
	bJ = m.G30
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		r = bJ
		goto c
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	r = bL
	goto c
ay:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bE <= bF {
		bG = bF
		goto az
	}
	ba = 0
	bb = n
	bc = bE
	bd = 332
	goto H
aA:
	ek = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[252])))
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bN == 0 {
		goto aB
	}
	em = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, f, bM)
	a = m.M
	k = em
aC:
	aV = 334
	if k == 0 {
		av = al
		aw = aV
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
aD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	o = m.Env.PyObject_VectorcallMethod(m, ep, b+112, int32(-2147483647), aW)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto v
	}
	aX = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		bR = aX
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ
aE:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if o == 0 {
		av = aW
		aw = aV
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bT + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	aY = 0
	c = m.Env.PyObject_VectorcallMethod(m, er, b+112, int32(-2147483646), aY)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto w
	}
	aZ = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		bW = aZ
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV
aG:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if c == 0 {
		av = aY
		aw = aV
		goto o
	}
	es = m.G5
	if c != es {
		goto aH
	}
	bY = m.G30
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	et = m.G5
	if 1073741823 < bZ {
		dq = bY
		dr = et
		goto aI
	}
	b0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	eu = m.G5
	dq = b0
	dr = eu
aI:
	ds = 0
	aD = dq
	aE = dr
	aF = ds
	aG = 0
	aH = ds
	goto ap
aB:
	en = m.Env.PyObject_GetAttr(m, f, bM)
	a = m.M
	k = en
	goto aC
aH:
	ev = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[255])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b2 == 0 {
		goto aJ
	}
	ex = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	g = ex
aK:
	if g != 0 {
		goto aL
	}
	b3 = 0
	G = c
	H = aY
	I = b3
	J = b3
	K = 337
	goto b
aJ:
	ey = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	g = ey
	goto aK
aL:
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[256])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b5 == 0 {
		goto aM
	}
	eB = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, c, b4)
	a = m.M
	e = eB
aN:
	if e != 0 {
		goto aO
	}
	D = 0
	S = D
	T = c
	F = g
	U = D
	V = D
	W = D
	X = 337
	Y = D
	Z = D
	goto i
aM:
	eC = m.Env.PyObject_GetAttr(m, c, b4)
	a = m.M
	e = eC
	goto aN
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = m.G21
	if b6 == eD {
		goto aP
	}
	eE = m.G20
	if b6 != eE {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 != 2 {
		L = b7
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		ca = b8
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b9 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ca = eF
aR:
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cb <= 1073741823 {
		ci = am
		cj = cb
		a3 = a0
		goto L
	}
	N = am
	O = a0
M:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		h = N
		d = O
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl == 0 {
		cs = N
		ct = e
		cu = O
		goto N
	}
	h = N
	d = O
j:
	cv = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[257])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[258])))
	eR = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, a5, eR)
	a = m.M
	if Q == 0 {
		goto aS
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw + 1
	q = Q
O:
	eV = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[263])))
	eW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cA == 0 {
		goto aT
	}
	eX = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, q, cz)
	a = m.M
	u = eX
aU:
	if u == 0 {
		dj = q
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	E = m.Env.PyNumber_Invert(m, u)
	a = m.M
	if E != 0 {
		goto aV
	}
	cD = 0
	dv = d
	dw = c
	dx = h
	dy = g
	dz = cD
	dA = 339
	ax = u
	dB = cD
	goto E
x:
	dp = 0
	aa = dp
	ab = c
	ac = a7
	ad = g
	ae = e
	af = a8
	ag = dp
	goto u
R:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto S
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	fl = Fn10962(m)
	a = m.M
	if fl != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk
	dn = m.G1
	if t != 0 {
		goto aX
	}
	do = 30434
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn + do
	fm = m.G25
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, dn+59554, b+32)
	a = m.M
aW:
	ba = c
	bb = t
	bc = g
	bd = 337
	goto H
N:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	h = cs
	d = cu
	goto j
aZ:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	t = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto a0
	}
	dk = 0
	goto R
U:
	a7 = 0
	a8 = 337
	goto x
aQ:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto aZ
	}
	goto U
L:
	*(*int32)(unsafe.Add(a, uint32(a3))) = cj + 1
	N = ci
	O = a3
	goto M
a1:
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cg + 1
a2:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741824 <= ch {
		N = an
		O = a2
		goto M
	}
	ci = an
	cj = ch
	a3 = a2
	goto L
K:
	if L < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eG = m.G1
	eH = m.G25
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+123429, b)
	a = m.M
	goto U
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc == 2 {
		goto a1
	}
	L = cc
	goto K
a3:
	a1 = 0
	cd = 337
	if L < a1 {
		a7 = a1
		a8 = cd
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ce = m.G1
	if L == 1 {
		goto a4
	}
	cf = 30434
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	eK = m.G25
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, ce+59554, b+16)
	a = m.M
	a7 = a1
	a8 = cd
	goto x
a4:
	cf = 123923
	goto a5
a0:
	P = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		dk = 1
		goto R
	}
	co = 0
	eO = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eP = Fn10961(m, eO, 2)
	a = m.M
	if !(co <= eP) {
		cp = 0
		S = cp
		T = c
		F = t
		U = co
		V = g
		W = cp
		X = 337
		Y = P
		Z = j
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		h = t
		d = P
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		h = t
		d = P
		goto j
	}
	cs = t
	ct = j
	cu = P
	goto N
V:
	G = c
	H = d
	I = g
	J = h
	K = 339
	goto b
aS:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto a6
	}
	eS = m.G11
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cx, eT)
	a = m.M
	if eU == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cy = Fn10802(m, a5)
	a = m.M
	if cy == 0 {
		goto V
	}
	q = cy
	goto O
aT:
	eY = m.Env.PyObject_GetAttr(m, q, cz)
	a = m.M
	u = eY
	goto aU
P:
	aa = d
	ab = c
	ac = h
	ad = g
	ae = dj
	af = 339
	ag = 0
	goto u
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	p = Fn10948(m, g, E, 1)
	a = m.M
	if p == 0 {
		dj = E
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eZ = m.G31
	if p == eZ {
		goto Z
	}
	e0 = m.G30
	if p == e0 {
		goto Z
	}
	e1 = m.G5
	if p != e1 {
		goto a7
	}
Z:
	e2 = m.G31
	cL = base.B2i32(p == e2)
a8:
	e3 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[252])))
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cL != 0 {
		goto a9
	}
	if ap == 0 {
		goto ba
	}
	e5 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	l = e5
bb:
	cM = 341
	if l == 0 {
		R = cM
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cN + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aq = m.Env.PyObject_VectorcallMethod(m, e8, b+112, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto y
	}
	a6 = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		cQ = a6
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP
bd:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aq == 0 {
		R = cM
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT == 0 {
		c6 = aq
		goto aa
	}
l:
	fg = m.G5
	if d == fg {
		goto be
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
bf:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	as = m.Env.PyObject_VectorcallMethod(m, fi, b+112, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if as != 0 {
		goto bg
	}
	R = 346
k:
	G = c
	H = d
	I = p
	J = h
	K = R
	goto b
a7:
	cK = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto a8
	}
	R = 340
	goto k
ac:
	R = 343
	goto k
aa:
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto l
a9:
	if ap == 0 {
		goto bh
	}
	e9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	i = e9
bi:
	if i == 0 {
		goto ac
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cU + 1
bj:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto bk
	}
	cV = 0
	S = d
	T = c
	F = i
	U = h
	V = p
	W = i
	X = 343
	Y = cV
	Z = cV
	goto i
ba:
	e6 = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	l = e6
	goto bb
bh:
	fa = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	i = fa
	goto bi
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cW + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	fb = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < cX {
		goto bm
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = cX + 1
bm:
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, ff, b+112, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ar == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto l
	}
	c6 = ar
	goto aa
m:
	bl = at
	bm = c
	bn = au
	bo = p
	bp = h
	goto ao
be:
	dg = m.G30
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	fj = m.G5
	if 1073741823 < dh {
		at = dg
		au = fj
		goto m
	}
	di = m.G30
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	fk = m.G5
	at = di
	au = fk
	goto m
bg:
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	dd = m.G31
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if !(de <= 1073741823) {
		at = dd
		au = d
		goto m
	}
	df = m.G31
	*(*int32)(unsafe.Add(a, uint32(df))) = de + 1
	at = df
	au = d
	goto m
aX:
	do = 123923
	goto aY
}
func Fn11283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dW, b, dX, aN, aO, be, dY, dZ, O, aw, d0, d1, d2, ax, bf int32
	var d, d3, aP, bg, d4, d5, bh, H, d6, aQ, P, d7, bi, aR, ay, d8 int32
	var d9, ea, bj, bk, bl, aS, bm, eb, Q, u, w, az, h, I, f, J int32
	var v, i, C, j, s, k, e, l, ec, bn, ed, bo, ee, ef, q, bp int32
	var eg, bq, eh, br, ei, ej, aa, ek, el, c, bs, bt, bu, bv, bw, bx int32
	var by, bz, em, en, eo, ep, bA, bB, aT, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, eq, er, es, R, bO, bP, bQ, et, bR, aA, ag int32
	var bS, bT, bU, eu, ev, ew, bV, aB, bW, bX, ex, bY, ey, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, D, E, F, K, L, ah, N int32
	var cb, ai, cc, aj, cd, G, n, ce, ez, aU, eA, ak, cf, cg, eB, eC int32
	var eD, ch, r, eE, eF, eG, eH, ci, eI, cj, aV, ck, aW, aX, cl, cm int32
	var aY, cn, eJ, al, co, aZ, a0, cp, eK, cq, a1, ab, eL, eM, eN, aC int32
	var a2, cr, a3, cs, eO, ct, a4, cu, eP, cv, am, a5, eQ, aD, cw, cx int32
	var eR, eS, aE, cy, cz, cA, cB, cC, cD, a6, aF, cE, cF, cG, cH, aG int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, g, o, p, S, T int32
	var eT, cT, eU, cU, eV, eW, x, cV, eX, eY, eZ, aH, cW, a7, cX, cY int32
	var cZ, c0, c1, e0, c2, e1, c3, e2, e3, t, c4, e4, e5, e6, an, e7 int32
	var e8, aI, c5, c6, c7, c8, c9, da, db, dc, dd, e9, fa, fb, fc, de int32
	var df, dg, dh, fd, fe, aJ, di, dj, dk, dl, dm, dn, ff, fg, aK, do int32
	var dp, dq, dr, ds, dt, du, dv, a8, dw, dx, dy, fh, fi, fj, fk, a9 int32
	var ba, bb, bc, dz, aL, dA, dB, dC, dD, dE, dF, ao, ap, aq, ar, as int32
	var at, au, dG, dH, U, V, W, X, Y, Z, dI, dJ, dK, dL, y, z int32
	var A, B, dM, ac, ad, ae, af, dN, dO, dP, dQ, dR, dS, aM, dT, dU int32
	var dV, av int32
	var fl int64
	_, _, _, _, _, _ = d2, ea, es, ew, eS, fk
	bd = 0
	dW = m.G0
	b = dW - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	dX = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fl
	if l3 == bd {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto d
	}
	if aN == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 90324
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 123923
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ay+123345, b+48)
	a = m.M
d:
	dV = m.G1
	Fn11106(m, dV+90295, 786, dV+2272)
	a = m.M
	av = 0
k:
	m.G0 = b + 112
	return av
L:
	az = 0
	I = az
	J = az
	i = bh
	j = 1
	k = az
	l = az
	h = I
	f = J
	v = i
	C = j
	s = k
	e = l
b:
	ec = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[265])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bo == 0 {
		goto am
	}
	ee = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	q = ee
an:
	if q == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp + 1
ao:
	eg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[266])))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if br == 0 {
		goto ap
	}
	ei = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	aa = ei
aq:
	if aa == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	c = m.Env.PyObject_VectorcallMethod(m, el, b+104, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if c == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	em = m.G31
	if c == em {
		goto Q
	}
	en = m.G30
	if c == en {
		goto Q
	}
	eo = m.G5
	if c != eo {
		goto as
	}
Q:
	ep = m.G31
	bF = base.B2i32(c == ep)
at:
	if bF == 0 {
		goto au
	}
	if e&1 != 0 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aw:
	bH = 1
	if h == 0 {
		I = c
		i = c
		j = e
		k = bH
		l = bH
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		I = c
		i = c
		j = e
		k = bI
		l = bI
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	bL = 1
	if bK != 0 {
		I = c
		i = c
		j = e
		k = bL
		l = bL
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bM = 1
	I = c
	i = c
	j = e
	k = bM
	l = bM
	h = I
	v = i
	C = j
	s = k
	e = l
	goto b
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
az:
	eb = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	u = aS
	w = eb
	goto L
aA:
	if O == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
n:
	d3 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[268])))
	bg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bg {
		bh = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bg + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[268])))
	bh = d5
aB:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aQ = d6
aC:
	P = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if P == 0 {
		goto aD
	}
	d7 = m.G5
	if P != d7 {
		goto ax
	}
aD:
	bi = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bi != 0 {
		aQ = bi
		goto aC
	}
	aR = 0
	Q = aR
	u = aR
	w = aR
	goto L
J:
	if l2 != 1 {
		goto al
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	d = ax
	goto n
K:
	dY = m.G1
	dZ = Fn11177(m, l3, l1+l2<<2, b+104, b+100, l2, aN, dY+90324)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ < 0 {
		goto aA
	}
	if l2 != 0 {
		d = O
		goto n
	}
	if O != 0 {
		d = O
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + 90324
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw + 123923
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aw+123345, b+80)
	a = m.M
	goto d
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = be + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto K
o:
	if ad == 0 {
		goto p
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto p
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dP {
		goto q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dQ
	if dQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		av = ac
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dT {
		av = ac
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU
	if dU != 0 {
		av = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	av = ac
	goto k
a:
	dM = m.G1
	Fn11106(m, dM+90295, B, dM+2272)
	a = m.M
	ac = 0
	ad = y
	ae = z
	af = A
	goto o
l:
	if V == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dI {
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dJ
	if dJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	y = W
	z = X
	A = Y
	B = Z
	goto a
t:
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dG {
		U = ao
		V = ap
		W = aq
		X = ar
		Y = as
		Z = au
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dH
	if dH != 0 {
		U = ao
		V = ap
		W = aq
		X = ar
		Y = as
		Z = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	U = ao
	V = ap
	W = aq
	X = ar
	Y = as
	Z = au
	goto l
R:
	dz = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = Q
	if aL == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dA {
		goto u
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dB
	if dB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if bb == 0 {
		U = a9
		V = ba
		W = D
		X = E
		Y = F
		Z = bc
		goto l
	}
	ao = a9
	ap = ba
	aq = D
	ar = E
	as = F
	at = bb
	au = bc
	goto t
c:
	if S == 0 {
		goto aG
	}
	eT = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[269])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cU == 0 {
		goto aH
	}
	eV = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, d, cT)
	a = m.M
	x = eV
aI:
	if x != 0 {
		goto aJ
	}
	y = g
	z = o
	A = p
	B = 808
	goto a
S:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = cO
	o = cP
	p = cQ
	S = cR
	T = cS
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = 0
	if N != 0 {
		goto aK
	}
	cb = 0
	G = cb
	n = cb
x:
	ce = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[270])))
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[271])))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aU, eA)
	a = m.M
	if ak == 0 {
		goto aL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		r = ak
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf + 1
	r = ak
T:
	if n == r {
		aD = 1
		goto y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	if -1 < eF {
		goto z
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if eG&64 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eH)+84))
	if -1 < ci {
		goto U
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if eI&64 == 0 {
		goto U
	}
	cj = 1
	if n == r {
		al = cj
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if aV == 0 {
		goto aM
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 1 <= ck {
		goto aN
	}
	co = 0
aO:
	aD = co
y:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if N == 0 {
		goto W
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eR == G {
		goto W
	}
	eS = m.Env.PyException_SetTraceback(m, N, G)
	a = m.M
W:
	aE = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = N
	if aE == 0 {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if aD != 0 {
		goto aP
	}
	a6 = 0
	a9 = a6
	ba = a6
	bb = a6
	bc = ah
	goto R
aQ:
	D = c
	E = b8
	F = b9
	K = 0
	L = 1
	ah = ca
	goto g
am:
	ef = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	q = ef
	goto an
e:
	D = v
	E = f
	F = h
	K = s
	L = e
	ah = 793
	goto g
ap:
	ej = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	aa = ej
	goto aq
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto e
	}
	aT = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		bD = aT
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC
aR:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
as:
	bA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bA {
		bF = bA
		goto at
	}
	D = c
	E = f
	F = h
	K = s
	L = e
	ah = 794
	goto g
X:
	goto aQ
Y:
	J = b5
	i = c
	j = e
	k = b6
	l = b7
	f = J
	v = i
	C = j
	s = k
	e = l
	goto b
au:
	if u == 0 {
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto E
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if w == 0 {
		g = c
		o = f
		p = h
		S = s
		T = e
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		g = c
		o = f
		p = h
		S = s
		T = e
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 == 0 {
		cO = c
		cP = f
		cQ = h
		cR = s
		cS = e
		goto S
	}
	g = c
	o = f
	p = h
	S = s
	T = e
	goto c
av:
	if C&1 != 0 {
		goto aS
	}
	if h != 0 {
		goto aT
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 6325
	eq = m.G27
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, bN+11168, b+32)
	a = m.M
	b8 = f
	b9 = 0
	ca = 802
	goto X
aS:
	if f != 0 {
		goto aU
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU + 93400
	eu = m.G27
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bU+11168, b+16)
	a = m.M
	b8 = 0
	b9 = h
	ca = 804
	goto X
aT:
	R = m.Env.PyList_New(m, int32(2))
	a = m.M
	if R == 0 {
		D = c
		E = f
		F = h
		K = 0
		L = 1
		ah = 802
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(bP))) = h
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		bR = bP
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	et = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bR = et
aW:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = c
	aA = 1
	ag = 0
	if f == ag {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b5 = R
	b6 = ag
	b7 = aA
	goto Y
aU:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bV <= aB {
		goto Z
	}
	if aB <= bV>>1 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aX:
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB + bX
	ex = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ex+aB<<2))) = c
	b5 = f
	b6 = 0
	b7 = bX
	goto Y
Z:
	bY = 0
	ey = m.Env.PyList_Append(m, f, c)
	a = m.M
	if ey != -1 {
		i = c
		j = e
		k = bY
		l = 1
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	D = c
	E = f
	F = h
	K = bY
	L = 1
	ah = 804
	goto g
aK:
	ai = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cc + 1
aY:
	aj = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aj == 0 {
		G = 0
		n = ai
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		G = aj
		n = ai
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cd + 1
	G = aj
	n = ai
	goto x
aL:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aZ
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cg, eC)
	a = m.M
	if eD == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ch = Fn11122(m, aU)
	a = m.M
	if ch != 0 {
		r = ch
		goto T
	}
a0:
	a9 = G
	ba = N
	bb = n
	bc = 805
	goto R
z:
	eQ = m.Env.PyErr_GivenExceptionMatches(m, n, r)
	a = m.M
	aD = eQ
	goto y
U:
	if ci&67108864 == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= aZ {
		goto a1
	}
	a5 = 0
aa:
	aD = a5
	goto y
h:
	co = al
	goto aO
aM:
	aY = n
a2:
	if aY == 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cn != r {
		aY = cn
		goto a2
	}
	al = cj
	goto h
aN:
	aW = aV + 16
	aX = ck + -1
a4:
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	cm = base.B2i32(cl == r)
	if cl == r {
		al = cm
		goto h
	}
	if aX != 0 {
		aW = aW + 4
		aX = aX + -1
		goto a4
	}
	al = cm
	goto h
a3:
	eJ = m.G14
	al = base.B2i32(r == eJ)
	goto h
a1:
	a0 = r + 16
	cp = aZ
a5:
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if n == eK {
		goto a6
	}
	cq = cp + -1
	if cq != 0 {
		a0 = a0 + 4
		cp = cq
		goto a5
	}
	a1 = 0
a7:
	ab = *(*int32)(unsafe.Add(a, uint32(r+16+a1<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto i
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if eN&64 == 0 {
		goto i
	}
	aC = 1
	if n == ab {
		am = aC
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if a2 == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cr < 1 {
		goto i
	}
	a3 = a2 + 16
	cs = cr
a9:
	eO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eO == ab {
		am = aC
		goto j
	}
	ct = cs + -1
	if ct == 0 {
		goto i
	}
	a3 = a3 + 4
	cs = ct
	goto a9
a6:
	a5 = 1
	goto aa
j:
	a5 = am
	goto aa
ba:
	am = 0
	goto j
i:
	cv = a1 + 1
	if cv != aZ {
		a1 = cv
		goto a7
	}
	goto ba
a8:
	a4 = n
bb:
	if a4 == 0 {
		goto bc
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cu != ab {
		a4 = cu
		goto bb
	}
	am = aC
	goto j
bc:
	eP = m.G14
	if ab == eP {
		am = aC
		goto j
	}
	goto i
aP:
	aF = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cE
	if aF == cE {
		goto F
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = Q
	if aG == 0 {
		goto G
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if u == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if w == 0 {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cO = D
	cP = E
	cQ = F
	cR = K
	cS = L
	goto S
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	fh = m.G1
	fi = m.G27
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, fh+11168, b)
	a = m.M
	ao = 0
	ap = a8
	aq = g
	ar = dw
	as = dx
	at = a8
	au = dy
	goto t
f:
	e9 = m.G31
	if g == e9 {
		goto ac
	}
	fa = m.G30
	if g == fa {
		goto ac
	}
	fb = m.G5
	if g != fb {
		goto bd
	}
ac:
	fc = m.G31
	df = base.B2i32(g == fc)
be:
	if df != 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
bf:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aJ = m.Env.PyObject_VectorcallMethod(m, fe, b+104, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto ad
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if aJ != 0 {
		goto bg
	}
	y = g
	z = o
	A = p
	B = 813
	goto a
ae:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	goto f
aG:
	if T&1 == 0 {
		goto f
	}
	e0 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[269])))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if c3 == 0 {
		goto bh
	}
	e2 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	t = e2
bi:
	if t != 0 {
		goto bj
	}
	y = g
	z = o
	A = p
	B = 810
	goto a
aH:
	eW = m.Env.PyObject_GetAttr(m, d, cT)
	a = m.M
	x = eW
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cV + 1
bk:
	eX = m.G1
	if p == 0 {
		dv = eX + 6325
		a8 = x
		dw = o
		dx = 0
		dy = 808
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aH = m.Env.PyObject_VectorcallMethod(m, eZ, b+104, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto I
	}
	a7 = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		cY = a7
		goto bl
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX
bl:
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if aH == 0 {
		y = g
		z = o
		A = p
		B = 808
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	if c1 == 0 {
		dd = aH
		goto ae
	}
	goto f
bh:
	e3 = m.Env.PyObject_GetAttr(m, d, c2)
	a = m.M
	t = e3
	goto bi
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c4 + 1
bm:
	e4 = m.G1
	if o == 0 {
		dv = e4 + 93400
		a8 = t
		dw = 0
		dx = p
		dy = 810
		goto ab
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[274])))
	an = m.Env.PyBytes_Join(m, e6, o)
	a = m.M
	if an == 0 {
		ao = 0
		ap = t
		aq = g
		ar = o
		as = p
		at = t
		au = 810
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aI = m.Env.PyObject_VectorcallMethod(m, e8, b+104, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto af
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ag:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	if aI == 0 {
		y = g
		z = o
		A = p
		B = 810
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto f
	}
	dd = aI
	goto ae
bd:
	de = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= de {
		df = de
		goto be
	}
	y = g
	z = o
	A = p
	B = 811
	goto a
m:
	ds = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < dt {
		ac = ds
		ad = g
		ae = o
		af = p
		goto o
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = dt + 1
	ac = du
	ad = g
	ae = o
	af = p
	goto o
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bn:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dn
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aK = m.Env.PyObject_VectorcallMethod(m, fg, b+104, int32(-2147483647), dn)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if aK == 0 {
		y = g
		z = o
		A = p
		B = 814
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto m
}
func Fn11955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, c2, b, c3, ao, ap, aK, aq, c4, c5, v, X, c6, c7, c8, Y int32
	var aL, ar, aM, Z, aN, c9, aO, aP, w, da, aa, db, dc, dd, aQ, aR int32
	var as, de, aS, aT, aU, aV, aW, aX, c, aY, df, at, dg, J, aZ, a0 int32
	var dh, di, dj, a1, l, dk, dl, au, av, a2, a3, a4, a5, K, x, a6 int32
	var a7, a8, s, a9, ba, bb, bc, bd, ab, dm, dn, i, be, bf, ac, do int32
	var dp, dq, dr, ad, bg, bh, bi, bj, aw, bk, ds, bl, dt, ax, du, L int32
	var bm, bn, dv, dw, dx, bo, n, dy, bp, dz, bq, dA, dB, o, br, bs int32
	var dC, dD, ay, az, bt, bu, bv, bw, N, bx, y, by, dE, bz, d, bA int32
	var bB, bC, bD, bE, O, dF, dG, bF, bG, bH, dH, bI, dI, aA, dJ, P int32
	var bJ, bK, dK, dL, dM, bL, bM, bN, p, dN, dO, aB, aC, bO, bP, bQ int32
	var bR, Q, bS, z, bT, bU, q, bV, bW, bX, bY, A, bZ, b0, b1, dP int32
	var dQ, b2, dR, aD, dS, R, b3, b4, dT, dU, dV, b5, j, dW, b6, dX int32
	var b7, dY, dZ, k, ae, b8, d0, b9, d1, d2, d3, af, ag, ah, ca, d4 int32
	var d5, aE, aF, cb, cc, cd, ce, cf, S, B, cg, ch, ai, ci, cj, ck int32
	var cl, cm, cn, co, aG, cp, d6, cq, d7, aj, d8, cr, cs, ct, cu, T int32
	var d9, ea, eb, ec, cv, cw, U, ed, ee, ef, eg, cx, cy, V, eh, ei int32
	var ej, ek, t, cz, cA, el, em, en, eo, C, cB, ep, eq, er, ak, cC int32
	var cD, cE, cF, D, cG, es, et, eu, al, cH, cI, cJ, cK, E, cL, ev int32
	var ew, am, cM, cN, cO, cP, aH, cQ, ex, cR, cS, e, f, g, h, cT int32
	var F, G, H, I, cU, cV, cW, cX, r, u, cY, cZ, an, c0, c1, W int32
	var ey, aI, ez int64
	_, _, _, _, _ = c8, da, dd, d3, en
	aJ = 0
	c2 = m.G0
	b = c2 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	c3 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	if l3 == aJ {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 86449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 123923
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, aa+123345, b+32)
	a = m.M
b:
	aX = m.G1
	Fn11698(m, aX+86435, 942, aX+1714)
	a = m.M
	W = 0
e:
	m.G0 = b + 112
	return W
c:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto s
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		W = r
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		W = r
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		W = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = r
	goto e
g:
	if G == 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if I == 0 {
		r = F
		u = H
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		r = F
		u = H
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		r = F
		u = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = F
	u = H
	goto c
a:
	cT = m.G1
	Fn11698(m, cT+86435, e, cT+1714)
	a = m.M
	F = 0
	G = f
	H = g
	I = h
	goto g
t:
	aY = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[279])))
	at = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[280])))
	dg = *(*int32)(unsafe.Add(a, uint32(at)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, df, at, dg)
	a = m.M
	if J == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		l = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ + 1
	l = J
u:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = m.G43
	if dk == dl {
		goto ab
	}
	K = l
	x = 0
	a6 = b + 100
	a7 = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a8 = 0
	s = Fn11686(m, K, a6, a7, a8)
	a = m.M
	if x == a8 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
ad:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	i = m.Env.PyObject_VectorcallMethod(m, dn, b+96, int32(-2147483647), ab)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	ac = 976
	if i != 0 {
		goto ae
	}
	e = ac
	f = ab
	g = c
	h = 0
	goto a
x:
	as = 0
	de = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	aS = m.T0[de].(func(*base.Module, int32, int32) int32)(m, Z, as)
	a = m.M
	if aS != 0 {
		c = aS
		goto t
	}
	aT = 942
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= 1073741823 {
		goto af
	}
	e = aT
	f = as
	g = aU
	h = 0
	goto a
ag:
	if v == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
k:
	aM = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[277])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[278])))
	if aN < 1 {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if c9 != 28 {
		goto x
	}
	aO = m.G1
	aP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[278]))) = aP
	w = *(*int32)(unsafe.Add(a, uint32(aO+985988+aP<<2)+2528))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(w))) = aI
	da = m.Env.PyObject_Init(m, w, Z)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	c = w
	goto t
q:
	if l2 != 1 {
		goto Z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	ar = Y
	goto k
r:
	aq = 0
	c4 = m.G1
	c5 = Fn11866(m, l3, l1+l2<<2, b+96, aq, b+92, l2, ao, c4+86449, aq)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c5 < aq {
		goto ag
	}
	if l2 != 0 {
		ar = v
		goto k
	}
	if v != 0 {
		ar = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 86449
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 123923
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, X+123345, b+64)
	a = m.M
	goto b
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto r
af:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	e = aT
	f = as
	g = aW
	h = 0
	goto a
y:
	cS = 0
	e = cR
	f = cS
	g = c
	h = cS
	goto a
j:
	cR = 975
	goto y
aa:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aj
	}
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a0, di)
	a = m.M
	if dj == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a1 = Fn11701(m, at)
	a = m.M
	if a1 == 0 {
		goto j
	}
	l = a1
	goto u
ab:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	K = au
	x = av
	a6 = b + 96
	a7 = 2
	goto ac
ae:
	do = m.G31
	if i == do {
		goto A
	}
	dp = m.G30
	if i == dp {
		goto A
	}
	dq = m.G5
	if i != dq {
		goto am
	}
A:
	dr = m.G31
	bh = base.B2i32(i == dr)
an:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if bh == 0 {
		goto ao
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bk {
		r = aw
		u = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bk + 1
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = ds
	u = c
	goto c
C:
	e = 979
	f = ab
	g = c
	h = 0
	goto a
d:
	cu = 0
	T = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[282])))
	ea = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[283])))
	eb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[279])))
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[284])))
	cv = Fn11687(m, T+858872, cu, d9, c, ea, eb, ec)
	a = m.M
	if cv != 0 {
		goto ap
	}
	e = 987
	f = d
	g = c
	h = cu
	goto a
D:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto d
l:
	d6 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < cq {
		goto aq
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = cq + 1
aq:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8
	if aj == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto d
	}
	ct = aj
	goto D
ar:
	aG = 983
	if 1073741823 < ae {
		e = aG
		f = d
		g = c
		h = A
		goto a
	}
	cp = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		e = aG
		f = d
		g = c
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = aG
	f = d
	g = c
	h = A
	goto a
as:
	co = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co == 0 {
		goto at
	}
	e = af
	f = ag
	g = c
	h = 0
	goto a
au:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d5 = m.G43
	if d4 == d5 {
		goto av
	}
	cf = b + 100
	S = k
	B = 0
	cg = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	ez = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(ez, int64(32))
	ch = 0
	ai = Fn11686(m, S, cf, cg, ch)
	a = m.M
	if B == ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if ai != 0 {
		goto ax
	}
	e = 983
	f = d
	g = c
	h = 0
	goto a
F:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca <= 1073741823 {
		goto as
	}
	e = af
	f = ag
	g = c
	h = 0
	goto a
n:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dO = m.G43
	if dN == dO {
		goto ay
	}
	Q = p
	bS = b + 100
	z = 0
	bT = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	bU = 0
	q = Fn11686(m, Q, bS, bT, bU)
	a = m.M
	if z == bU {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto G
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	A = 0
	if q != 0 {
		goto aA
	}
	e = 982
	f = d
	g = c
	h = A
	goto a
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if bM <= 1073741823 {
		goto aC
	}
	e = ac
	f = 0
	g = c
	h = ad
	goto a
am:
	ad = 0
	bg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bg < ad {
		goto aB
	}
	bh = bg
	goto an
ao:
	bl = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[279])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[285])))
	du = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ax, du)
	a = m.M
	if L == 0 {
		goto aD
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		n = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	n = L
H:
	dy = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[286])))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bq == 0 {
		goto aE
	}
	dA = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	o = dA
aF:
	if o != 0 {
		goto aG
	}
	af = 979
	ag = 0
	ah = n
	goto F
aD:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aH
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bn, dw)
	a = m.M
	if dx == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bo = Fn11701(m, ax)
	a = m.M
	if bo == 0 {
		goto C
	}
	n = bo
	goto H
aE:
	dB = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	o = dB
	goto aF
aG:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dD = m.G43
	if dC == dD {
		goto aI
	}
	N = o
	bx = b + 100
	y = 0
	by = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	bz = 0
	d = Fn11686(m, N, bx, by, bz)
	a = m.M
	if y == bz {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if d != 0 {
		goto aK
	}
	cR = 979
	goto y
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bu + 1
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	N = ay
	bx = b + 96
	y = az
	by = 2
	goto aJ
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
aN:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bF = m.Env.PyObject_VectorcallMethod(m, dG, b+96, int32(-2147483647), O)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if bF == 0 {
		e = 980
		f = d
		g = c
		h = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	dH = m.G5
	if d == dH {
		goto l
	}
	bI = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[279])))
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[288])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aA, dJ)
	a = m.M
	if P == 0 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		p = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	p = P
	goto n
aO:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto M
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bK, dL)
	a = m.M
	if dM != 0 {
		goto aP
	}
	e = 982
	f = d
	g = c
	h = O
	goto a
M:
	bL = Fn11701(m, aA)
	a = m.M
	if bL != 0 {
		p = bL
		goto n
	}
	e = 982
	f = d
	g = c
	h = O
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		e = ac
		f = 0
		g = c
		h = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = ac
	f = 0
	g = c
	h = ad
	goto a
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bO + 1
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bP {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bP + 1
aR:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	Q = aB
	bS = b + 96
	z = aC
	bT = 2
	goto az
aA:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dP = m.G5
	if q == dP {
		goto l
	}
aT:
	b2 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[279])))
	aD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[285])))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aD, dS)
	a = m.M
	if R == 0 {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		j = R
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b3 + 1
	j = R
P:
	dW = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[289])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b7 == 0 {
		goto aV
	}
	dY = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, j, b6)
	a = m.M
	k = dY
aW:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ar
	}
	if 1073741823 < ae {
		goto Q
	}
	b8 = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d0 != 0 {
		goto au
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9 + 57754
	d1 = m.G27
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, b9+11168, b+16)
	a = m.M
	af = 983
	ag = d
	ah = k
	goto F
O:
	dQ = m.G5
	if q == dQ {
		goto l
	}
	goto aT
aU:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto R
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b4, dU)
	a = m.M
	if dV != 0 {
		goto aX
	}
	e = 983
	f = d
	g = c
	h = A
	goto a
R:
	b5 = Fn11701(m, aD)
	a = m.M
	if b5 != 0 {
		j = b5
		goto P
	}
	e = 983
	f = d
	g = c
	h = A
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aV:
	dZ = m.Env.PyObject_GetAttr(m, j, b6)
	a = m.M
	k = dZ
	goto aW
av:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cb + 1
aY:
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cc {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cc + 1
aZ:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cf = b + 96
	S = aE
	B = aF
	cg = 3
	goto aw
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cm {
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto d
	}
	ct = ai
	goto D
at:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = af
	f = ag
	g = c
	h = 0
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	cw = 0
	U = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[290])))
	ee = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[283])))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[279])))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[291])))
	cx = Fn11687(m, U+858888, cw, ed, c, ee, ef, eg)
	a = m.M
	if cx == 0 {
		e = 990
		f = d
		g = c
		h = cw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	cy = 0
	V = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[292])))
	ei = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[283])))
	ej = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[279])))
	ek = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[293])))
	t = Fn11687(m, V+858904, cy, eh, c, ei, ej, ek)
	a = m.M
	if t == 0 {
		e = 1003
		f = d
		g = c
		h = cy
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cz == 0 {
		cA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cA + 57754
		el = m.G27
		em = *(*int32)(unsafe.Add(a, uint32(el)))
		en = m.Env.PyErr_Format(m, em, cA+11168, b)
		a = m.M
		e = 1010
		f = d
		g = c
		h = t
		goto a
	}
	eo = m.G5
	if cz == eo {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cB + 1
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	ak = m.Env.PyObject_VectorcallMethod(m, er, b+96, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if ak != 0 {
		goto a1
	}
	e = 1011
	f = d
	g = c
	h = t
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cG + 1
a2:
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = es
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	al = m.Env.PyObject_VectorcallMethod(m, eu, b+96, int32(-2147483646), int32(0))
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	if al != 0 {
		goto a3
	}
	e = 1014
	f = d
	g = c
	h = t
	goto a
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	am = m.Env.PyObject_VectorcallMethod(m, ew, b+96, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto W
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	if am == 0 {
		e = 1015
		f = d
		g = c
		h = t
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto X
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(cQ <= 1073741823) {
		F = aH
		G = d
		H = c
		I = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cQ + 1
	ex = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = ex
	G = d
	H = c
	I = t
	goto g
}
func Fn12325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, de, c, aZ, ao, ap, a0, aq, a1, ar, a2, df, dg, a3, dh, a4 int32
	var di, a5, as, a6, dj, a7, dk, a8, at, dl, S, dm, dn, do, T, a9 int32
	var ba, U, bb, bc, V, bd, au, av, aw, be, dp, bf, dq, bg, ax, dr int32
	var bh, ds, bi, e, o, t, bj, ay, bk, az, dt, du, dv, aA, bl, dw int32
	var dx, W, dy, bm, dz, bn, dA, u, dB, bo, bp, bq, dC, dD, dE, X int32
	var br, bs, Y, bt, bu, bv, bw, dF, dG, bx, aB, by, bz, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, B, dP, dQ, f, dR, dS, dT, bA, aC, bB, bC int32
	var bD, dU, dV, dW, dX, dY, dZ, bE, aD, bF, d0, C, d1, D, d2, bG int32
	var d3, bH, E, d4, bI, d5, bJ, bK, bL, d6, b, d, F, d7, bM, d8 int32
	var d9, ea, eb, bN, ec, G, aE, bO, aF, bP, bQ, bR, bS, H, bT, aG int32
	var aH, aI, ed, ee, aJ, bU, ef, aK, eg, bV, l, eh, ei, ej, ek, el int32
	var Z, bW, bX, em, en, eo, bY, ep, eq, bZ, er, aa, aL, ab, es, et int32
	var aM, b0, eu, ac, b1, ev, ew, ex, b2, ey, ez, eA, eB, n, eC, eD int32
	var eE, eF, eG, ad, b3, b4, p, eH, eI, I, b5, ae, v, eJ, r, eK int32
	var b6, eL, eM, eN, J, aN, b7, aO, b8, b9, ca, cb, K, cc, aP, aQ int32
	var aR, eO, eP, aS, cd, eQ, eR, aT, eS, eT, L, ce, af, cf, eU, cg int32
	var eV, ch, eW, eX, ci, eY, cj, eZ, ck, e0, e1, cl, cm, cn, co, e2 int32
	var cp, ag, e3, e4, e5, cq, k, e6, aU, ah, e7, e8, e9, cr, q, ai int32
	var fa, fb, fc, cs, fd, fe, ct, cu, cv, cw, cx, cy, cz, cA, aV, ff int32
	var j, aj, cB, cC, fg, cD, cE, cF, w, aW, N, O, aX, cG, fh, cH int32
	var cI, cJ, fi, cK, cL, cM, cN, cO, cP, fj, fk, P, cQ, cR, ak, cS int32
	var cT, g, h, i, cU, fl, fm, fn, cV, cW, x, cX, cY, cZ, c0, c1 int32
	var s, y, z, c2, c3, c4, c5, al, c6, c7, am, c8, c9, an, da, db int32
	var Q int32
	var fo, fp, fq, fr, dc, aY, dd int64
	var fs, ft, fu, A float64
	_, _, _ = do, dB, dE
	R = 0
	de = m.G0
	c = de - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aZ = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fp
	if l3 == R {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto s
	}
	if ao == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 22282
	dB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	bo = u + 6331
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bo
	if l2 < 1 {
		goto ad
	}
	bp = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	if l2 < 1 {
		goto af
	}
	bq = u + 30434
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, u+123345, c)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if X == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if Y == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	bv = m.G1
	Fn12236(m, bv+22191, 316, bv+874)
	a = m.M
	Q = 0
i:
	m.G0 = c + 112
	return Q
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto H
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c4 {
		goto I
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c5
	if c5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		Q = s
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		Q = s
		goto i
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		Q = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = s
	goto i
x:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto J
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if x == 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	c1 = m.G1
	Fn12236(m, c1+22191, 327, c1+874)
	a = m.M
	s = 0
	y = b
	z = d
	goto j
k:
	x = q
	goto x
K:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
L:
	fl = m.G1
	fm = m.G44
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	m.Env.PyErr_SetString(m, fn, fl+63051)
	a = m.M
	goto K
a:
	cU = m.G1
	Fn12236(m, cU+22191, g, cU+874)
	a = m.M
	s = 0
	y = h
	z = i
	goto j
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = m.G35
	if F != d7 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = m.G35
	if bM != d8 {
		goto ai
	}
	ft = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(ft, fu) == 0 {
		goto c
	}
b:
	eJ = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[297])))
	eK = m.G5
	if r == eK {
		goto M
	}
	if b == r {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eL = m.G35
	if b6 != eL {
		goto aj
	}
	eM = Fn12326(m, b, r)
	a = m.M
	aT = eM
ak:
	if 0 <= aT {
		cf = aT
		goto N
	}
	g = 325
	h = b
	i = d
	goto a
O:
	d6 = m.G5
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	b = bK
	d = bL
	goto e
z:
	d4 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bI {
		b = e
		d = E
		goto e
	}
	d5 = m.G5
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = bJ
	if bJ != 0 {
		b = e
		d = E
		goto e
	}
	bK = e
	bL = E
	goto O
m:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G36
	dT = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[298])))
	if dR != dS {
		goto al
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aC&1 == 0 {
		goto am
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		D = f
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
	D = f
P:
	d2 = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bG {
		b = D
		d = f
		goto e
	}
	d3 = m.G5
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = bH
	if bH == 0 {
		bK = D
		bL = f
		goto O
	}
	b = D
	d = f
	goto e
an:
	dQ = m.G5
	if e != dQ {
		b = e
		d = o
		goto e
	}
	f = o
	goto m
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = m.G36
	dG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[298])))
	if bw != dF {
		goto ap
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB&1 == 0 {
		goto aq
	}
	if 1073741823 < az {
		E = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
	E = e
	goto z
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bj + 1
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		az = ay
		goto as
	}
	bk = ay + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	az = bk
as:
	dt = m.G5
	if o != dt {
		goto an
	}
	du = m.G5
	if e != du {
		goto ao
	}
	dv = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[299])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bl {
		W = aA
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bl + 1
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[299])))
	W = dx
at:
	dy = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bm {
		f = W
		goto m
	}
	dz = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = bn
	if bn != 0 {
		f = W
		goto m
	}
	dA = m.G5
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	f = W
	goto m
D:
	switch l2 + -1 {
	case 0:
		au = R
		av = 0
		goto Q
	case 1:
		bc = R
		goto R
	case 2:
		goto au
	default:
		goto aa
	}
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if T == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto h
E:
	df = m.G1
	dg = Fn12277(m, l3, l1+l2<<2, c+80, c+56, l2, ao, df+22282)
	a = m.M
	if dg < 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a3 != 0 {
		as = a3
		goto av
	}
	dh = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a4 {
		goto aw
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a4 + 1
aw:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a5
	as = a5
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a6 != 0 {
		at = a6
		goto ax
	}
	dj = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < a7 {
		goto ay
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = a7 + 1
ay:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a8
	at = a8
ax:
	if l2 != 0 {
		e = at
		o = as
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dl != 0 {
		e = at
		o = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S + 22282
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S + 7301
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S + 123923
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, S+123345, c+32)
	a = m.M
	goto s
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	goto E
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aq
	goto F
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	goto G
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = be + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	if av != 0 {
		ax = av
		goto aD
	}
	dp = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bf {
		goto aE
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = bf + 1
aE:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bg
	ax = bg
aD:
	if au != 0 {
		e = au
		o = ax
		goto n
	}
	dr = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bh {
		goto aF
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = bh + 1
aF:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bi
	e = bi
	o = ax
	goto n
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	au = bc
	av = V
	goto Q
au:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	bc = U
	goto R
ab:
	bo = u + 7301
	goto ac
ad:
	bp = 1
	goto ae
af:
	bq = u + 123923
	goto ag
o:
	dP = m.G5
	if B != 0 {
		E = B
		goto z
	}
	g = 321
	h = e
	i = dP
	goto a
ap:
	dM = m.G35
	if bw != dM {
		goto aI
	}
	fs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dN = m.Env.PyFloat_FromDouble(m, base.F64_mul(fs, float64(4)))
	a = m.M
	B = dN
	goto o
aq:
	if aB&-8 != 8 {
		goto aJ
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB&2 != 0 {
		goto aK
	}
	bz = by
aL:
	dH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bz)<<2)
	a = m.M
	B = dH
	goto o
aJ:
	dI = m.G36
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+48))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	dL = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, bx, e)
	a = m.M
	B = dL
	goto o
aK:
	bz = 0 - by
	goto aL
aI:
	dO = m.Env.PyNumber_Multiply(m, bx, e)
	a = m.M
	B = dO
	goto o
p:
	d1 = m.G5
	if C != 0 {
		D = C
		goto P
	}
	g = 323
	h = d1
	i = f
	goto a
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bC != 0 {
		goto aN
	}
	aD = bE
aO:
	bF = base.I32_div_s(aD, int32(4))
	d0 = m.Env.PyLong_FromLong(m, bF-base.B2i32(aD < bF<<2))
	a = m.M
	C = d0
	goto p
al:
	dZ = m.Env.PyNumber_FloorDivide(m, f, bA)
	a = m.M
	C = dZ
	goto p
am:
	bC = aC & 2
	bD = int32(uint32(aC) >> 3)
	if bD == 1 {
		goto aM
	}
	if bD != 2 {
		goto aP
	}
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	dc = fq<<30 | fr
	if bC != 0 {
		goto aQ
	}
	aY = dc
aR:
	dd = base.I64_div_s(aY, int64(4))
	dU = m.Env.PyLong_FromLongLong(m, dd-base.I64_extend_i32_u(base.B2i32(aY < dd<<2)))
	a = m.M
	C = dU
	goto p
aP:
	dV = m.G36
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+116))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, f, bA)
	a = m.M
	C = dY
	goto p
aQ:
	aY = 0 - dc
	goto aR
aN:
	aD = 0 - bE
	goto aO
c:
	e2 = m.G1
	cp = 327
	ag = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ag == 0 {
		g = cp
		h = b
		i = d
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[300])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e5 = m.G17
	if e4 == e5 {
		k = ag
		goto aS
	}
	cq = Fn12330(m, ag, e3)
	a = m.M
	if cq == 0 {
		g = cp
		h = b
		i = d
		goto a
	}
	k = cq
aS:
	e6 = m.G1
	aU = 0
	ah = m.Env.PyObject_Repr(m, b)
	a = m.M
	if ah == aU {
		x = aU
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[300])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e9 = m.G17
	if e8 == e9 {
		q = ah
		goto aT
	}
	cr = Fn12330(m, ah, e7)
	a = m.M
	if cr == 0 {
		x = aU
		goto x
	}
	q = cr
aT:
	ai = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = k
	cs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = q
	fd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ct = fd + fe + 38
	cu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cv = 25
	cw = 31
	cx = 2
	cy = 7
	cz = cu<<(uint(cv)%32)>>(uint(cw)%32) + int32(uint32(cu)>>(uint(cx)%32))&cy | (cs<<(uint(cv)%32)>>(uint(cw)%32) + int32(uint32(cs)>>(uint(cx)%32))&cy)
	cA = 4
	if cz < cA {
		goto aU
	}
	aV = cA
aV:
	ff = *(*int32)(unsafe.Add(a, uint32(ai+566112+aV<<2)))
	j = m.Env.PyUnicode_New(m, ct, ff)
	a = m.M
	if j == 0 {
		goto k
	}
	aj = aV >> 1
	cB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cB&32 == 0 {
		goto aW
	}
	if cB&64 != 0 {
		goto aX
	}
	cC = 28
aY:
	cD = j + cC
aZ:
	cE = int32(base.Ui32(int32(2147483647)) >> (uint(aj) % 32))
	if cE < ct {
		goto L
	}
	cF = 0
	w = cF
	aW = cF
a0:
	N = *(*int32)(unsafe.Add(a, uint32(c+80+aW)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O == 0 {
		cK = w
		goto a1
	}
	if cE-O < w {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if aX&32 == 0 {
		goto a2
	}
	if aX&64 != 0 {
		goto a3
	}
	cG = 28
a4:
	cH = N + cG
a5:
	if int32(uint32(aX)>>2)&7 != int32(1)<<(uint(aj)%32) {
		goto a6
	}
	cI = O << (uint(aj) % 32)
	if cI == 0 {
		goto A
	}
	base.MemoryCopy(m, int32(int64(cD)+int64(w<<(uint(aj)%32))), cH, cI)
A:
	cK = O + w
a1:
	cL = aW + 4
	if cL != 20 {
		w = cK
		aW = cL
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto S
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	P = Fn12243(m, fk, c+76, -2147483647)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	ak = 326
	if P == 0 {
		g = ak
		h = b
		i = d
		goto a
	}
	Fn12284(m, P)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		g = ak
		h = b
		i = d
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		g = ak
		h = b
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = ak
	h = b
	i = d
	goto a
f:
	if v == 0 {
		goto c
	}
	goto b
q:
	v = int32(uint32(ae^-1) >> 31)
	goto f
B:
	if I == 0 {
		goto b
	}
	if G&2 != 0 {
		goto a7
	}
	b5 = I
a8:
	ae = b5
	goto q
a9:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = eH - eI
	goto B
V:
	v = int32(uint32(bY^-1) >> 31)
	goto f
d:
	if 0 <= p {
		v = p
		goto f
	}
	g = 325
	h = b
	i = d
	goto a
g:
	n = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if n != 0 {
		goto ba
	}
	g = 325
	h = b
	i = d
	goto a
ah:
	eb = m.G36
	if F != eb {
		goto bb
	}
	if d == b {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ec = m.G36
	if bN != ec {
		goto bc
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != aE {
		goto bd
	}
	H = int32(uint32(G) >> 3)
be:
	if H == 0 {
		goto b
	}
	if H == 1 {
		goto a9
	}
	bT = H<<2 + 8
	aG = b + bT
	aH = H
	aI = d + bT
bf:
	ed = *(*int32)(unsafe.Add(a, uint32(aI)))
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = ed - ee
	if uint32(aH) < 2 {
		I = aJ
		goto B
	}
	bU = -4
	if aJ == 0 {
		aG = aG + bU
		aH = aH + -1
		aI = aI + bU
		goto bf
	}
	I = aJ
	goto B
ai:
	d9 = m.G36
	if bM != d9 {
		goto g
	}
	ea = Fn12326(m, d, b)
	a = m.M
	p = ea
	goto d
bb:
	em = m.G17
	if F != em {
		goto bg
	}
	if d == b {
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eo = m.G17
	if en != eo {
		goto g
	}
	bY = m.Env.PyUnicode_Compare(m, d, b)
	a = m.M
	if bY != -1 {
		goto V
	}
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto V
	}
	g = 325
	h = b
	i = d
	goto a
bc:
	ef = m.G35
	if bN != ef {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aK) {
		goto bh
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(A, base.F64_convert_i32_s(eg*(1-aK&3))) == 0 {
		goto c
	}
	goto b
bd:
	bO = 3
	aF = G & bO
	bP = aE & bO
	if !(uint32(aF) <= uint32(bP)) {
		ae = -1
		goto q
	}
	if !(uint32(bP) <= uint32(aF)) {
		ae = 1
		goto q
	}
	bQ = 3
	bR = int32(uint32(G) >> (uint(bQ) % 32))
	bS = (bR - int32(uint32(aE)>>(uint(bQ)%32))) * (1 - aF)
	if bS != 0 {
		ae = bS
		goto q
	}
	H = bR
	goto be
bh:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto bi
	}
	if base.F64_le(A, float64(0)) == 0 {
		goto c
	}
	goto b
bi:
	bV = aK & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(bV) {
		goto c
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		goto b
	}
bk:
	l = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if l != 0 {
		goto bl
	}
	g = 325
	h = b
	i = d
	goto a
bj:
	if bV == 0 {
		goto b
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bk
bl:
	eh = m.G31
	if l == eh {
		goto W
	}
	ei = m.G30
	if l == ei {
		goto W
	}
	ej = m.G5
	if l != ej {
		goto bm
	}
W:
	ek = m.G31
	Z = base.B2i32(l == ek)
bn:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		p = Z
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		p = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = Z
	goto d
bm:
	el = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Z = el
	goto bn
bg:
	eq = m.G37
	if F != eq {
		goto bo
	}
	if d == b {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	er = m.G37
	if bZ != er {
		goto bp
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa < aL {
		goto bq
	}
	ab = aL
br:
	if ab != 0 {
		goto bs
	}
	if aa == 0 {
		goto c
	}
	goto b
bo:
	ex = m.G38
	if F != ex {
		goto g
	}
	if d == b {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = m.G38
	if b2 != ey {
		goto bt
	}
	ez = Fn12328(m, d, b)
	a = m.M
	v = ez
	goto f
bp:
	ev = m.G38
	if bZ != ev {
		goto g
	}
	ew = Fn12327(m, d, b)
	a = m.M
	v = ew
	goto f
bs:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aM = es - et
	if ab < 2 {
		ac = aM
		goto X
	}
	if aM != 0 {
		ac = aM
		goto X
	}
	b0 = 16
	eu = m.Env.Memcmp(m, d+b0, b+b0, ab)
	a = m.M
	ac = eu
X:
	if ac != 0 {
		goto bu
	}
	b1 = aa - aL
bv:
	if -1 < b1 {
		goto b
	}
	goto c
bq:
	ab = aa
	goto br
bu:
	b1 = ac
	goto bv
bt:
	eA = m.G37
	if b2 != eA {
		goto g
	}
	eB = Fn12329(m, d, b)
	a = m.M
	v = eB
	goto f
ba:
	eC = m.G31
	if n == eC {
		goto Y
	}
	eD = m.G30
	if n == eD {
		goto Y
	}
	eE = m.G5
	if n != eE {
		goto bw
	}
Y:
	eF = m.G31
	ad = base.B2i32(n == eF)
bx:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		p = ad
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		p = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = ad
	goto d
bw:
	eG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ad = eG
	goto bx
a7:
	b5 = 0 - I
	goto a8
l:
	eU = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[304])))
	eV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eV)+76))
	if ch == 0 {
		goto by
	}
	eW = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, t, cg, d)
	a = m.M
	ci = eW
bz:
	if 0 <= ci {
		goto bA
	}
	g = 329
	h = b
	i = d
	goto a
N:
	if cf == 0 {
		goto c
	}
	goto l
r:
	cf = int32(uint32(af^-1) >> 31)
	goto N
C:
	if L == 0 {
		goto l
	}
	if J&2 != 0 {
		goto bB
	}
	ce = L
bC:
	af = ce
	goto r
bD:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = eS - eT
	goto C
M:
	eQ = m.Env.PyObject_RichCompare(m, b, r, int32(5))
	a = m.M
	eR = Fn12321(m, eQ)
	a = m.M
	aT = eR
	goto ak
aj:
	eN = m.G36
	if b6 != eN {
		goto M
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if J != aN {
		goto bE
	}
	K = int32(uint32(J) >> 3)
bF:
	if K == 0 {
		goto l
	}
	if K == 1 {
		goto bD
	}
	cc = K<<2 + 8
	aP = r + cc
	aQ = K
	aR = b + cc
bG:
	eO = *(*int32)(unsafe.Add(a, uint32(aR)))
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = eO - eP
	if uint32(aQ) < 2 {
		L = aS
		goto C
	}
	cd = -4
	if aS == 0 {
		aP = aP + cd
		aQ = aQ + -1
		aR = aR + cd
		goto bG
	}
	L = aS
	goto C
bE:
	b7 = 3
	aO = J & b7
	b8 = aN & b7
	if !(uint32(aO) <= uint32(b8)) {
		af = -1
		goto r
	}
	if !(uint32(b8) <= uint32(aO)) {
		af = 1
		goto r
	}
	b9 = 3
	ca = int32(uint32(J) >> (uint(b9) % 32))
	cb = (ca - int32(uint32(aN)>>(uint(b9)%32))) * (1 - aO)
	if cb != 0 {
		af = cb
		goto r
	}
	K = ca
	goto bF
bB:
	ce = 0 - L
	goto bC
by:
	eX = m.Env.PyObject_SetAttr(m, t, cg, d)
	a = m.M
	ci = eX
	goto bz
bA:
	eY = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[305])))
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if ck == 0 {
		goto bH
	}
	e0 = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, t, cj, b)
	a = m.M
	cl = e0
bI:
	if 0 <= cl {
		goto bJ
	}
	g = 330
	h = b
	i = d
	goto a
bH:
	e1 = m.Env.PyObject_SetAttr(m, t, cj, b)
	a = m.M
	cl = e1
	goto bI
bJ:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		s = cm
		y = b
		z = d
		goto j
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	s = co
	y = b
	z = d
	goto j
aU:
	aV = cz
	goto aV
aW:
	fg = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cD = fg
	goto aZ
aX:
	cC = 20
	goto aY
a2:
	fh = *(*int32)(unsafe.Add(a, uint32(N)+28))
	cH = fh
	goto a5
a3:
	cG = 20
	goto a4
a6:
	cJ = 0
	fi = m.Env.PyUnicode_CopyCharacters(m, j, w, N, cJ, O)
	a = m.M
	if fi < cJ {
		goto K
	}
	goto A
	goto A
}
func Fn12645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, di, c, dj, aM, aN, a0, aO, dk, dl, v, aq, dm, dn, do, ar int32
	var a1, d, dp, a2, dq, a3, dr, as, ds, dt, du, a4, a5, dv, n, a6 int32
	var dw, a7, dx, a8, dy, dz, at, a9, ba, b, bb, dA, dB, bc, dC, bd int32
	var dD, dE, H, be, bf, dF, bg, au, dG, av, bh, dH, dI, dJ, bi, dK int32
	var bj, dL, dM, l, dN, dO, dP, dQ, bk, bl, bm, bn, bo, aw, dR, ax int32
	var bp, dS, dT, dU, bq, dV, br, dW, dX, j, aP, dY, bs, bt, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ay, ea, az, aQ, bu, s, eb int32
	var ec, o, bv, bw, bx, by, aA, bz, ed, ee, bA, bB, ef, bC, eg, bD int32
	var eh, ei, w, U, ej, ek, el, em, bE, en, eo, bF, e, bG, bH, ep int32
	var bI, eq, bJ, er, es, I, bK, bL, et, eu, bM, ev, aR, ew, V, bN int32
	var bO, ex, ey, ez, bP, eA, bQ, eB, bR, eC, eD, J, bS, bT, bU, K int32
	var bV, eE, eF, aB, bW, bX, bY, eG, eH, aC, bZ, b0, b1, eI, p, eJ int32
	var b2, eK, b3, eL, eM, k, b4, b5, eN, b6, eO, b7, eP, eQ, t, b8 int32
	var b9, eR, aS, eS, W, ca, cb, eT, eU, eV, cc, q, eW, cd, eX, ce int32
	var eY, eZ, L, cf, cg, e0, e1, aT, aU, ch, ci, cj, ck, N, X, cl int32
	var cm, cn, i, co, cp, cq, cr, cs, ct, cu, cv, e2, e3, e4, e5, cw int32
	var cx, cy, O, cz, e6, aD, cA, e7, e8, aE, cB, e9, Y, aF, aG, aH int32
	var Z, P, aa, fa, r, fb, x, cC, fc, fd, ab, fe, ff, ac, cD, cE int32
	var cF, cG, cH, fg, cI, cJ, fh, fi, fj, fk, ad, ae, af, ag, cK, cL int32
	var cM, cN, aV, aI, aW, cO, cP, aX, ah, ai, aj, ak, cQ, cR, y, z int32
	var A, cS, cT, al, cU, f, g, h, cV, B, C, D, cW, cX, cY, aJ int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, aK, am, an, ao, c8, aY, Q int32
	var R, S, T, c9, da, E, F, G, db, dc, dd, de, u, aL, df, dg int32
	var dh, ap int32
	var fl int64
	_, _, _ = do, du, fk
	aZ = 0
	di = m.G0
	c = di - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aZ
	dj = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fl
	if l3 == aZ {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + 106629
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as + 123923
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, as+123345, c+16)
	a = m.M
b:
	dh = m.G1
	Fn12445(m, dh+105430, 527, dh+903)
	a = m.M
	ap = 0
f:
	m.G0 = c + 96
	return ap
v:
	if n != 0 {
		goto ag
	}
	a6 = m.G1
	Fn12445(m, a6+105430, 528, a6+903)
	a = m.M
	u = 0
g:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aL == 0 {
		ap = u
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < df {
		ap = u
		goto f
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dg
	if dg != 0 {
		ap = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ap = u
	goto f
ah:
	dv = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	n = dv
	goto v
ai:
	if v == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
l:
	dp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[307])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a3 == 0 {
		goto ah
	}
	dr = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	n = dr
	goto v
t:
	if l2 != 1 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	d = ar
	goto l
u:
	aO = 0
	dk = m.G1
	dl = Fn12564(m, l3, l1+l2<<2, c+80, aO, c+76, l2, aM, dk+106629, aO)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if dl < aO {
		goto ai
	}
	if l2 != 0 {
		d = v
		goto l
	}
	if v != 0 {
		d = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq + 106629
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aq + 123923
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aq+123345, c+48)
	a = m.M
	goto b
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	goto u
ag:
	dw = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[308])))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a8 == 0 {
		goto al
	}
	dy = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, a7)
	a = m.M
	at = dy
am:
	if at != 0 {
		goto an
	}
	B = 528
	C = 0
	D = n
h:
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if cW <= 1073741823 {
		goto ao
	}
	cX = 0
	aK = B
	am = C
	an = cX
	ao = cX
m:
	c8 = m.G1
	Fn12445(m, c8+105430, aK, c8+903)
	a = m.M
	aY = 0
	if am == aY {
		E = an
		F = ao
		G = aY
		goto n
	}
	Q = am
	R = an
	S = ao
	T = aY
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		E = R
		F = S
		G = T
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		E = R
		F = S
		G = T
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = R
	F = S
	G = T
n:
	if F == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if E == 0 {
		u = G
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		u = G
		goto g
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		u = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = G
	goto g
al:
	dz = m.Env.PyObject_GetAttr(m, n, a7)
	a = m.M
	at = dz
	goto am
w:
	aK = c4
	am = c5
	an = c7
	ao = c6
	goto m
x:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	c4 = cZ
	c5 = c0
	c6 = c2
	c7 = c3
	goto w
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b != 0 {
		goto ap
	}
	bb = 0
	ad = 528
	ae = at
	af = bb
	ag = bb
z:
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		c4 = ad
		c5 = b
		c6 = af
		c7 = ag
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL == 0 {
		cZ = ad
		c0 = b
		c1 = ae
		c2 = af
		c3 = ag
		goto x
	}
	aK = ad
	am = b
	an = ag
	ao = af
	goto m
a:
	cV = m.G1
	Fn12445(m, cV+105430, h, cV+903)
	a = m.M
	Q = b
	R = f
	S = g
	T = 0
	goto o
c:
	cU = 0
	f = cU
	g = cU
	h = al
	goto a
i:
	if y == 0 {
		f = z
		g = e
		h = A
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		f = z
		g = e
		h = A
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		f = z
		g = e
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = z
	g = e
	h = A
	goto a
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		y = ah
		z = aj
		A = ak
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		y = ah
		z = aj
		A = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = ah
	z = aj
	A = ak
	goto i
A:
	cO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cP
	if cP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	aX = 0
	if k == aX {
		y = aV
		z = aX
		A = aW
		goto i
	}
	ah = aV
	ai = k
	aj = aX
	ak = aW
	goto q
C:
	aV = 0
	aI = cM
	aW = cN
	goto A
D:
	cM = t
	cN = 537
	goto C
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dA))) = at
	dB = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[309])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bd == 0 {
		goto aq
	}
	dD = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	H = dD
ar:
	if H != 0 {
		goto as
	}
	al = 529
	goto c
aq:
	dE = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	H = dE
	goto ar
as:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	dF = m.G5
	if H != dF {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[316])))
	if bg <= au {
		goto F
	}
	if au <= bg>>1 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au + 1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dH+au<<2))) = av
j:
	dU = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[311])))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if br == 0 {
		goto av
	}
	dW = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	j = dW
aw:
	if j != 0 {
		goto ax
	}
	al = 533
	goto c
at:
	dJ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[310])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bj == 0 {
		goto ay
	}
	dL = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	l = dL
az:
	if l != 0 {
		goto aA
	}
	al = 531
	goto c
F:
	dI = m.Env.PyList_Append(m, b, av)
	a = m.M
	if dI != -1 {
		goto j
	}
	al = 530
	goto c
ay:
	dM = m.Env.PyObject_GetAttr(m, d, bi)
	a = m.M
	l = dM
	goto az
aA:
	dN = m.G31
	if l == dN {
		goto G
	}
	dO = m.G30
	if l == dO {
		goto G
	}
	dP = m.G5
	if l != dP {
		goto aB
	}
G:
	dQ = m.G31
	bl = base.B2i32(l == dQ)
aC:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bl == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[320])))
	if bo <= aw {
		goto I
	}
	if aw <= bo>>1 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dS+aw<<2))) = ax
	goto j
aB:
	bk = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto aC
	}
	B = 531
	C = b
	D = l
	goto h
I:
	dT = m.Env.PyList_Append(m, b, ax)
	a = m.M
	if dT != -1 {
		goto j
	}
	al = 532
	goto c
av:
	dX = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	j = dX
	goto aw
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = m.G17
	if aP != dY {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= 1073741823 {
		goto aF
	}
	s = j
r:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[313])))
	o = m.Env.PyUnicode_Concat(m, ec, s)
	a = m.M
	if o != 0 {
		goto aG
	}
	bv = 0
	ad = 533
	ae = s
	af = bv
	ag = bv
	goto z
J:
	if 1073741823 < aQ {
		s = az
		goto r
	}
	bu = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		s = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = az
	goto r
aE:
	dZ = m.G36
	if aP != dZ {
		goto aH
	}
	d0 = m.G36
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ay = d2
K:
	if ay != 0 {
		goto aI
	}
	B = 533
	C = b
	D = j
	goto h
aF:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	az = j
	aQ = bt
	goto J
aH:
	d3 = m.G35
	if aP == d3 {
		d4 = m.G35
		d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
		d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ay = d6
		goto K
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[312])))
	d9 = m.Env.PyObject_Format(m, j, d8)
	a = m.M
	ay = d9
	goto K
aI:
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	az = ay
	aQ = ea
	goto J
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if by <= aA {
		goto M
	}
	if aA <= by>>1 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bz + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+aA<<2))) = o
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	ef = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[314])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bD == 0 {
		goto aL
	}
	eh = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	w = eh
aM:
	U = 0
	if w != 0 {
		goto aN
	}
	f = U
	g = 0
	h = 534
	goto a
M:
	ee = m.Env.PyList_Append(m, b, o)
	a = m.M
	if ee != -1 {
		goto aK
	}
	B = 533
	C = b
	D = o
	goto h
aL:
	ei = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	w = ei
	goto aM
aN:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[315])))
	el = m.Env.PyObject_GetOptionalAttr(m, w, ek, c+80)
	a = m.M
	if el != 0 {
		goto aO
	}
	em = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bE {
		goto aP
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bE + 1
aP:
	eo = m.G5
	e = eo
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	ep = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[309])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bJ == 0 {
		goto aR
	}
	er = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	I = er
aS:
	if I != 0 {
		goto aT
	}
	f = U
	g = e
	h = 535
	goto a
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bF != 0 {
		e = bF
		goto aQ
	}
	B = 534
	C = b
	D = w
	goto h
aR:
	es = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	I = es
	goto aS
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	et = m.G5
	if e == et {
		goto Q
	}
	eu = m.G5
	if I == eu {
		goto Q
	}
	bM = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[321])))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[322])))
	ew = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ev, aR, ew)
	a = m.M
	if V == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		p = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	p = V
R:
	eJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[323])))
	eK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b3 == 0 {
		goto aV
	}
	eL = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	k = eL
aW:
	if k != 0 {
		goto aX
	}
	cM = p
	cN = 536
	goto C
d:
	fb = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[317])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cC + 1
aY:
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[318])))
	ab = m.Env.PyUnicode_Join(m, fd, b)
	a = m.M
	if ab != 0 {
		goto aZ
	}
	ah = 0
	ai = x
	aj = r
	ak = 546
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fa+P<<2))) = Z
	r = aa
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
	Z = Y
	P = aF
	aa = aH
	goto e
Q:
	eA = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[309])))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if bR == 0 {
		goto a0
	}
	eC = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	J = eC
a1:
	if J != 0 {
		goto a2
	}
	f = U
	g = e
	h = 542
	goto a
aU:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto S
	}
	ex = m.G11
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, bO, ey)
	a = m.M
	if ez != 0 {
		goto a3
	}
	f = U
	g = e
	h = 536
	goto a
S:
	bP = Fn12448(m, aR)
	a = m.M
	if bP != 0 {
		p = bP
		goto R
	}
	f = U
	g = e
	h = 536
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a0:
	eD = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	J = eD
	goto a1
a2:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = base.B2i32(K < bU) & base.B2i32(bU>>1 < K)
	eE = m.G5
	if J == eE {
		goto a4
	}
	eF = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[324])))
	if bV == 0 {
		goto a5
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bX < 1073741824 {
		Y = aB
		aF = K
		aG = bX
		aH = bW
		goto k
	}
	Z = aB
	P = K
	aa = bW
	goto e
a4:
	eH = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[316])))
	if bV == 0 {
		goto a6
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b0 < 1073741824 {
		Y = aC
		aF = K
		aG = b0
		aH = bZ
		goto k
	}
	Z = aC
	P = K
	aa = bZ
	goto e
a5:
	bY = 0
	eG = m.Env.PyList_Append(m, b, aB)
	a = m.M
	if eG != -1 {
		r = bY
		goto d
	}
	f = bY
	g = e
	h = 543
	goto a
a6:
	b1 = 0
	eI = m.Env.PyList_Append(m, b, aC)
	a = m.M
	if eI != -1 {
		r = b1
		goto d
	}
	f = b1
	g = e
	h = 545
	goto a
aV:
	eM = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	k = eM
	goto aW
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	eN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[311])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b7 == 0 {
		goto a7
	}
	eP = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, d, b6)
	a = m.M
	t = eP
a8:
	if t != 0 {
		goto a9
	}
	b8 = 0
	ah = b8
	ai = k
	aj = b8
	ak = 537
	goto q
a7:
	eQ = m.Env.PyObject_GetAttr(m, d, b6)
	a = m.M
	t = eQ
	goto a8
a9:
	b9 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[321])))
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[325])))
	eS = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aS, eS)
	a = m.M
	if W == 0 {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ca + 1
	q = W
V:
	eW = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[326])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if ce == 0 {
		goto bb
	}
	eY = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, q, cd)
	a = m.M
	L = eY
bc:
	if L != 0 {
		goto bd
	}
	aV = q
	aI = t
	aW = 537
	goto A
ba:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto be
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cb, eU)
	a = m.M
	if eV == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cc = Fn12448(m, aS)
	a = m.M
	if cc == 0 {
		goto D
	}
	q = cc
	goto V
bb:
	eZ = m.Env.PyObject_GetAttr(m, q, cd)
	a = m.M
	L = eZ
	goto bc
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G43
	if e0 == e1 {
		goto bf
	}
	N = 0
	X = k
	cl = c + 80 | 4
	cm = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	cn = 0
	i = Fn12434(m, X, cl, cm, cn)
	a = m.M
	if N == cn {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	if i != 0 {
		goto bh
	}
	f = 0
	g = e
	h = 536
	goto a
bf:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ch {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ch + 1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ci + 1
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	N = aU
	X = aT
	cl = c + 80
	cm = 4
	goto bg
bh:
	e2 = m.G31
	if i == e2 {
		goto ab
	}
	e3 = m.G30
	if i == e3 {
		goto ab
	}
	e4 = m.G5
	if i != e4 {
		goto bk
	}
ab:
	e5 = m.G31
	cx = base.B2i32(i == e5)
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cz = base.B2i32(O < cy) & base.B2i32(cy>>1 < O)
	if cx == 0 {
		goto bm
	}
	e6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[327])))
	if cz == 0 {
		goto bn
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= cA {
		Z = aD
		P = O
		aa = i
		goto e
	}
	Y = aD
	aF = O
	aG = cA
	aH = i
	goto k
bk:
	cw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bl
	}
	f = i
	g = e
	h = 538
	goto a
bm:
	e8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[328])))
	if cz == 0 {
		goto bo
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cB < 1073741824 {
		Y = aE
		aF = O
		aG = cB
		aH = i
		goto k
	}
	Z = aE
	P = O
	aa = i
	goto e
bn:
	e7 = m.Env.PyList_Append(m, b, aD)
	a = m.M
	if e7 != -1 {
		r = i
		goto d
	}
	f = i
	g = e
	h = 539
	goto a
bo:
	e9 = m.Env.PyList_Append(m, b, aE)
	a = m.M
	if e9 != -1 {
		r = i
		goto d
	}
	f = i
	g = e
	h = 541
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	ac = m.Env.PyObject_VectorcallMethod(m, ff, c+80, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	if ac == 0 {
		f = r
		g = e
		h = 546
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fg = m.G17
	if cH == fg {
		Q = b
		R = r
		S = e
		T = ac
		goto o
	}
	cI = m.G5
	if ac == cI {
		Q = b
		R = r
		S = e
		T = cI
		goto o
	}
	cJ = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 30500
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fh
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, cJ+30205, c)
	a = m.M
	ad = 546
	ae = ac
	af = e
	ag = r
	goto z
ao:
	cY = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cY
	aJ = 0
	if cY != 0 {
		aK = B
		am = C
		an = aJ
		ao = aJ
		goto m
	}
	cZ = B
	c0 = C
	c1 = D
	c2 = aJ
	c3 = aJ
	goto x
}
