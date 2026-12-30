//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p86"
	"unsafe"
)

func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G27
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, co, b, cp, ac, ad, aC, cq, cr, o, I, cs, ct, cu, J, aD int32
	var c, ae, aE, cv, af, cw, B, aF, K, cx, cy, cz, aG, aH, aI, cA int32
	var cB, cC, aJ, ag, aK, aL, l, aM, aN, cD, cE, aO, r, aP, aQ, i int32
	var cF, cG, L, ah, aR, aS, aT, aU, C, s, aV, aW, cH, cI, e, aX int32
	var aY, aZ, a0, N, a1, a2, a3, a4, cJ, cK, a5, cL, ai, a6, a7, aj int32
	var cM, cN, cO, cP, a8, a9, ba, cQ, cR, cS, ak, bb, bc, al, D, bd int32
	var be, g, bf, bg, am, cT, bh, an, ao, cU, cV, bi, bj, d, O, cW int32
	var ap, p, cX, bk, aq, bl, bm, bn, cY, bo, bp, cZ, c0, c1, bq, ar int32
	var br, c2, t, u, v, c3, bs, c4, bt, c5, c6, h, w, bu, bv, bw int32
	var bx, c7, c8, c9, da, f, db, by, bz, bA, dc, dd, bB, P, bC, de int32
	var bD, df, dg, dh, bE, Q, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, R, S, as, di, dj, dk, dl, bU, at, dm, bV int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, T, q, dy, dz, au int32
	var bW, bX, dA, dB, n, dC, dD, av, aw, bY, bZ, b0, b1, b2, E, ax int32
	var b3, F, b4, b5, G, dE, b6, b7, U, V, W, X, j, k, b8, ay int32
	var az, x, aA, Y, b9, ca, cb, cc, Z, cd, ce, aa, cf, cg, ch, y int32
	var z, A, ci, cj, ck, cl, ab, cm, cn, H int32
	var dF int64
	_, _, _, _, _ = cu, cz, cP, cS, c1
	aB = 0
	co = m.G0
	b = co - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	cp = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == aB {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 7630
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 104795
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+104387, b+48)
	a = m.M
b:
	aL = m.G1
	Fn886(m, aL+7612, 1768, aL+2447)
	a = m.M
	H = 0
c:
	m.G0 = b + 128
	return H
e:
	if A == 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto f
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab == 0 {
		H = y
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		H = y
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		H = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = y
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ch = m.G1
	Fn886(m, ch+7612, aA, ch+2447)
	a = m.M
	y = 0
	z = ay
	A = az
	goto e
a:
	b8 = 0
	ay = b8
	az = b8
	x = j
	aA = k
	goto h
x:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
V:
	aN = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aO = 0
	r = m.Env.PyObject_VectorcallMethod(m, cE, b+104, int32(-2147483646), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	i = 1769
	if r == 0 {
		j = aO
		k = i
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cG = m.G22
	if cF == cG {
		goto W
	}
	C = l
	s = 0
	aV = b + 108
	aW = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	e = Fn895(m, C, aV, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if s == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	if e == a3 {
		j = N
		k = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = m.G32
	if a4 == cJ {
		goto Y
	}
	cK = m.G37
	if a4 != cK {
		goto Z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 != 1 {
		aj = a5
		goto B
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a6 <= 1073741823 {
		bc = a6
		al = ai
		goto C
	}
	D = ai
D:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		d = D
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		d = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = D
n:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(O)+92))
	ap = cW
aa:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto ab
	}
	cX = m.G5
	if p != cX {
		goto ac
	}
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bk != 0 {
		ap = bk
		goto aa
	}
	aq = 0
	t = aq
	u = aq
	v = aq
ad:
	c3 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[4])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bt == 0 {
		goto ae
	}
	c5 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	h = c5
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	w = 0
	if h == w {
		R = w
		S = w
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+56))
	if bw == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if bx == 0 {
		goto E
	}
	c7 = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, d)
	a = m.M
	f = c7
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	if f != 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = 0
	S = db
o:
	Fn871(m, S)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	Fn871(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn871(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	dj = m.G51
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = Fn885(m, O, dk)
	a = m.M
	if dl != 0 {
		goto ah
	}
	V = w
	W = 0
	X = 1771
p:
	Fn888(m, O, u, t, v)
	a = m.M
	ay = V
	az = d
	x = W
	aA = X
	goto h
ai:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto G
	}
	cA = m.G17
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aI, cB)
	a = m.M
	if cC != 0 {
		goto aj
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = aJ
ak:
	j = aK
	k = 1769
	goto a
al:
	if o == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	aE = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	cw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cv, af, cw)
	a = m.M
	if B == ae {
		goto ai
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	l = B
	goto x
v:
	if l2 != 1 {
		goto U
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	c = J
	goto q
w:
	cq = m.G1
	cr = Fn978(m, l3, l1+l2<<2, b+104, b+100, l2, ac, cq+7630)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cr < 0 {
		goto al
	}
	if l2 != 0 {
		c = o
		goto q
	}
	if o != 0 {
		c = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I + 7630
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I + 104795
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, I+104387, b+80)
	a = m.M
	goto b
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto w
G:
	ag = Fn899(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	if ag != 0 {
		l = ag
		goto x
	}
	aK = 0
	goto ak
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
W:
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	C = L
	s = ah
	aV = b + 104
	aW = 3
	goto X
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + 1
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
as:
	c2 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	t = p
	u = ar
	v = c2
	goto ad
at:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	cY = Fn1027(m)
	a = m.M
	if cY != 0 {
		j = bn
		k = i
		goto a
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 21106
	cZ = m.G26
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, bp+41674, b+32)
	a = m.M
	j = bo
	k = i
	goto a
Z:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if g == 0 {
		j = N
		k = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	an = m.T0[bh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an == am {
		goto at
	}
	ao = 0
	cU = m.T0[bh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cV = Fn1032(m, cU, 1)
	a = m.M
	if cV < ao {
		ay = ao
		az = ao
		x = am
		aA = i
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = an
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
	D = al
	goto D
au:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= bb {
		D = ak
		goto D
	}
	bc = bb
	al = ak
	goto C
B:
	if aj < 2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cM = m.G1
	cN = m.G26
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, cM+104471, b)
	a = m.M
	j = N
	k = i
	goto a
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 == 1 {
		goto au
	}
	aj = a7
	goto B
av:
	a8 = 0
	if aj < a8 {
		j = a8
		k = i
		goto a
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 21106
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ba+41674, b+16)
	a = m.M
	j = a9
	k = i
	goto a
ae:
	c6 = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	h = c6
	goto af
E:
	if bv == 0 {
		goto aw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if c8 != 0 {
		c9 = Fn1023(m, h, d)
		a = m.M
		f = c9
		goto F
	}
aw:
	da = Fn1024(m, h, d)
	a = m.M
	f = da
	goto F
ag:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = m.G37
	if dc != dd {
		goto ax
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB <= P {
		goto M
	}
	if P <= bB>>1 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(de+P<<2))) = f
d:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if u == bJ {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bQ = 0
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		y = bR
		z = bQ
		A = d
		goto e
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	y = bT
	z = bQ
	A = d
	goto e
ax:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bE = 0
	Q = m.Env.PyObject_VectorcallMethod(m, dh, b+104, int32(-2147483646), bE)
	a = m.M
	if Q == bE {
		R = f
		S = bA
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
M:
	bD = 0
	df = m.Env.PyList_Append(m, c, f)
	a = m.M
	if df < bD {
		R = f
		S = bD
		goto o
	}
	goto d
ah:
	bU = m.G1
	Fn886(m, bU+7612, 1771, bU+2447)
	a = m.M
	Fn887(m, O, b+120, b+124, b+116)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G25
	if at != dm {
		goto az
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		q = d
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	q = d
O:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[8])))
	au = m.Env.PyUnicode_Concat(m, dz, q)
	a = m.M
	if au != 0 {
		goto aA
	}
	V = w
	W = q
	X = 1773
	goto p
az:
	dn = m.G24
	if at != dn {
		goto aB
	}
	do = m.G24
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = dq
P:
	if T != 0 {
		q = T
		goto O
	}
	V = w
	W = 0
	X = 1773
	goto p
aB:
	dr = m.G23
	if at == dr {
		ds = m.G23
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = du
		goto P
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[9])))
	dx = m.Env.PyObject_Format(m, d, dw)
	a = m.M
	T = dx
	goto P
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[10])))
	n = Fn883(m, dB)
	a = m.M
	if n == 0 {
		goto aC
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = m.G22
	if dC == dD {
		goto aD
	}
	b2 = -2147483647
	E = n
	ax = 0
	b3 = b + 108
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	F = Fn895(m, E, b3, b2)
	a = m.M
	Fn871(m, ax)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if F != 0 {
		goto aF
	}
aC:
	U = 0
u:
	V = au
	W = U
	X = 1774
	goto p
aF:
	G = 0
	dE = m.G5
	Fn934(m, F, G, G, dE)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		U = G
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		U = G
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	U = G
	goto u
aD:
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY + 1
aG:
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ + 1
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b2 = 2
	E = av
	ax = aw
	b3 = b + 104
	goto aE
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, aJ, cH, ah, aK, ar, aL, as, aM, cI, cJ, at, aN, au, aO int32
	var ai, cK, cL, cM, cN, cO, aP, av, aw, aQ, cP, aR, aS, ax, u, v int32
	var cQ, cR, cS, cT, aT, cU, aU, c, h, cV, aV, cW, cX, i, aW, cY int32
	var ay, cZ, C, aX, aY, c0, c1, c2, aZ, j, c3, a0, c4, a1, c5, c6 int32
	var s, a2, a3, a4, a5, a6, a7, a8, a9, c7, ba, c8, bb, c9, da, k int32
	var db, bc, dc, bd, dd, de, w, be, bf, df, dg, bg, bh, dh, bi, di int32
	var bj, dj, dk, q, bk, dl, az, dm, D, bl, bm, dn, do, dp, bn, l int32
	var dq, bo, dr, bp, ds, dt, x, bq, br, bs, bt, bu, bv, bw, du, aA int32
	var dv, E, bx, by, dw, dx, dy, bz, n, dz, bA, dA, bB, dB, dC, d int32
	var bC, bD, dD, bE, dE, bF, dF, dG, o, dH, bG, dI, bH, dJ, dK, y int32
	var bI, bJ, dL, dM, aB, aC, bK, bL, bM, bN, z, F, bO, bP, p, bQ int32
	var bR, bS, bT, bU, bV, dN, bW, dO, bX, dP, dQ, e, dR, dS, dT, dU int32
	var bY, bZ, b0, b1, b2, dV, b3, dW, b4, dX, dY, r, dZ, b5, d0, b6 int32
	var d1, d2, t, b7, b8, d3, b9, ca, cb, cc, d4, cd, d5, ce, d6, d7 int32
	var d8, d9, cf, cg, ch, ci, aD, cj, ck, cl, aE, aF, aG, G, H, I int32
	var J, aH, cm, cn, K, L, N, O, aI, P, Q, R, S, T, co, cp int32
	var U, V, W, X, Y, Z, aa, ab, cq, cr, ac, ad, ae, aj, ak, al int32
	var cs, ct, f, g, cu, A, B, cv, cw, am, cx, cy, an, cz, cA, af int32
	var ao, ea, eb, ec, ap, cB, cC, aq, cD, cE, cF, ag int32
	var ed int64
	_, _ = cM, ec
	cG = m.G0
	b = cG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	ed = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ed
	if l3 == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 29111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 21106
	cK = m.G13
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, ai+104387, b)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	cF = m.G1
	Fn2077(m, cF+29058, 29, cF+2055)
	a = m.M
	ag = 0
e:
	m.G0 = b + 80
	return ag
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 29111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21106
	ea = m.G13
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ao+104387, b+32)
	a = m.M
	goto c
X:
	af = u + 2
	goto b
Y:
	af = u + 3
	goto b
f:
	cU = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[13])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aV == 0 {
		goto Z
	}
	cW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	i = cW
aa:
	if i != 0 {
		goto ab
	}
	f = 0
	g = 31
a:
	cu = m.G1
	Fn2077(m, cu+29058, g, cu+2055)
	a = m.M
	A = 0
	B = f
t:
	if B == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		ag = A
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cz {
		ag = A
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cA
	if cA != 0 {
		ag = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ag = A
	goto e
u:
	aP = (2 - l2) & 3
	if aP == 0 {
		ax = l2
		goto ac
	}
	av = l2
	aw = b + 72 + l2<<2
	aQ = aP
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cP == 0 {
		af = av
		goto b
	}
	aR = av + 1
	aS = aQ + -1
	if aS != 0 {
		av = aR
		aw = aw + 4
		aQ = aS
		goto ad
	}
	ax = aR
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = ax
	v = b + 72 + ax<<2
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cQ == 0 {
		af = u
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cR != 0 {
		goto af
	}
	af = u + 1
	goto b
U:
	cN = m.G1
	cO = Fn2118(m, l3, aK, b+56, b+72, l2, ah, cN+29111)
	a = m.M
	if cO < 0 {
		goto c
	}
	goto u
r:
	if l2 != 2 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto f
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	cI = m.G1
	cJ = Fn2118(m, l3, aK, b+56, b+72, l2, ah, cI+29111)
	a = m.M
	if cJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto s
af:
	cS = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cS == 0 {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cT == 0 {
		goto Y
	}
	aT = u + 4
	if aT != 2 {
		u = aT
		v = v + 16
		goto ae
	}
	goto f
Z:
	cX = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	i = cX
	goto aa
ab:
	aW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[14])))
	ay = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ay, cZ)
	a = m.M
	if C == 0 {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		j = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	j = C
v:
	c3 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[16])))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if a1 == 0 {
		goto al
	}
	c5 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	s = c5
am:
	a2 = 31
	if s == 0 {
		aE = j
		aF = i
		aG = a2
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	a5 = m.Env.PyObject_IsInstance(m, i, s)
	a = m.M
	if a5 != -1 {
		goto an
	}
	G = 0
	H = s
	I = i
	J = a2
x:
	aH = 0
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		K = G
		L = H
		N = aH
		O = J
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		K = G
		L = H
		N = aH
		O = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	K = G
	L = H
	N = aH
	O = J
l:
	aI = 0
	if K == aI {
		U = L
		V = aI
		W = N
		X = O
		goto m
	}
	P = K
	Q = L
	R = aI
	S = N
	T = O
y:
	co = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < co {
		U = Q
		V = R
		W = S
		X = T
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cp
	if cp != 0 {
		U = Q
		V = R
		W = S
		X = T
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	U = Q
	V = R
	W = S
	X = T
m:
	if U == 0 {
		ac = V
		ad = W
		ae = X
		goto n
	}
	Y = U
	Z = V
	aa = W
	ab = X
z:
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		ac = Z
		ad = aa
		ae = ab
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		ac = Z
		ad = aa
		ae = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ac = Z
	ad = aa
	ae = ab
n:
	if ac == 0 {
		f = ad
		g = ae
		goto a
	}
	aj = ac
	ak = ad
	al = ae
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		f = ak
		g = al
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		f = ak
		g = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	f = ak
	g = al
	goto a
k:
	G = aE
	H = 0
	I = aF
	J = aG
	goto x
A:
	aE = 0
	aF = i
	aG = 31
	goto k
ak:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ap
	}
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aY, c1)
	a = m.M
	if c2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aZ = Fn2079(m, ay)
	a = m.M
	if aZ == 0 {
		goto A
	}
	j = aZ
	goto v
al:
	c6 = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	s = c6
	goto am
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if a5 == 0 {
		goto o
	}
	c7 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[13])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bb == 0 {
		goto aq
	}
	c9 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, h, ba)
	a = m.M
	k = c9
ar:
	if k != 0 {
		goto as
	}
	f = 0
	g = 32
	goto a
D:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		A = cj
		B = aD
		goto t
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	A = cl
	B = aD
	goto t
o:
	aD = 0
	goto D
aq:
	da = m.Env.PyObject_GetAttr(m, h, ba)
	a = m.M
	k = da
	goto ar
as:
	db = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[13])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bd == 0 {
		goto at
	}
	dd = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, k, bc)
	a = m.M
	w = dd
au:
	if w != 0 {
		goto av
	}
	cg = k
	ch = 32
aw:
	ci = 0
	Y = cg
	Z = ci
	aa = ci
	ab = ch
	goto z
at:
	de = m.Env.PyObject_GetAttr(m, k, bc)
	a = m.M
	w = de
	goto au
av:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	df = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if dg&268435456 == 0 {
		goto o
	}
	dh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[17])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bj == 0 {
		goto ax
	}
	dj = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	q = dj
ay:
	if q != 0 {
		goto az
	}
	f = 0
	g = 33
	goto a
ax:
	dk = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	q = dk
	goto ay
az:
	bk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[14])))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[15])))
	dm = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dl, az, dm)
	a = m.M
	if D == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		l = D
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bl + 1
	l = D
G:
	dq = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[18])))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bp == 0 {
		goto aB
	}
	ds = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l, bo)
	a = m.M
	x = ds
aC:
	if x != 0 {
		goto aD
	}
	G = 0
	H = l
	I = q
	J = 33
	goto x
H:
	aE = 0
	aF = q
	aG = 33
	goto k
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aE
	}
	dn = m.G17
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bm, do)
	a = m.M
	if dp == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bn = Fn2079(m, az)
	a = m.M
	if bn == 0 {
		goto H
	}
	l = bn
	goto G
aB:
	dt = m.Env.PyObject_GetAttr(m, l, bo)
	a = m.M
	x = dt
	goto aC
aD:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if q != x {
		goto o
	}
	bw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[19])))
	dv = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, du, aA, dv)
	a = m.M
	if E == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		n = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	n = E
L:
	dz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[20])))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bB == 0 {
		goto aG
	}
	dB = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	d = dB
aH:
	if d != 0 {
		goto aI
	}
	cg = n
	ch = 35
	goto aw
p:
	f = 0
	g = 35
	goto a
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aJ
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, by, dx)
	a = m.M
	if dy == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bz = Fn2079(m, aA)
	a = m.M
	if bz == 0 {
		goto p
	}
	n = bz
	goto L
aG:
	dC = m.Env.PyObject_GetAttr(m, n, bA)
	a = m.M
	d = dC
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[13])))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bF == 0 {
		goto aK
	}
	dF = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, h, bE)
	a = m.M
	o = dF
aL:
	if o != 0 {
		goto aM
	}
	aj = d
	ak = 0
	al = 35
	goto ao
aK:
	dG = m.Env.PyObject_GetAttr(m, h, bE)
	a = m.M
	o = dG
	goto aL
aM:
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[13])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bH == 0 {
		goto aN
	}
	dJ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	y = dJ
aO:
	if y != 0 {
		goto aP
	}
	Y = o
	Z = d
	aa = 0
	ab = 35
	goto z
aN:
	dK = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	y = dK
	goto aO
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = m.G22
	if dL == dM {
		goto aQ
	}
	z = 0
	F = d
	bO = b + 60
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	p = Fn2080(m, F, bO, bP)
	a = m.M
	if z == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	if p == 0 {
		goto p
	}
	dN = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[21])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bX == 0 {
		goto aS
	}
	dP = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	e = dP
aT:
	if e != 0 {
		goto aU
	}
	f = p
	g = 36
	goto a
aQ:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bK + 1
aV:
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bL + 1
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	z = aC
	F = aB
	bO = b + 56
	bP = 2
	goto aR
aS:
	dQ = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	e = dQ
	goto aT
aU:
	dR = m.G12
	if e == dR {
		goto R
	}
	dS = m.G11
	if e == dS {
		goto R
	}
	dT = m.G5
	if e != dT {
		goto aX
	}
R:
	dU = m.G12
	b0 = base.B2i32(e == dU)
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if b0 == 0 {
		goto g
	}
	dV = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[22])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b4 == 0 {
		goto aZ
	}
	dX = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	r = dX
a0:
	if r != 0 {
		goto a1
	}
	f = p
	g = 37
	goto a
aX:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aY
	}
	K = e
	L = bY
	N = p
	O = 36
	goto l
g:
	d4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[21])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ce == 0 {
		goto a2
	}
	d6 = m.G5
	d7 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, d6)
	a = m.M
	cf = d7
a3:
	if 0 <= cf {
		aD = p
		goto D
	}
	f = p
	g = 38
	goto a
aZ:
	dY = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	r = dY
	goto a0
a1:
	dZ = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[21])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b6 == 0 {
		goto a4
	}
	d1 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	t = d1
a5:
	b7 = 37
	b8 = 0
	if t != 0 {
		goto a6
	}
	P = r
	Q = b8
	R = 0
	S = p
	T = b7
	goto y
a4:
	d2 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	t = d2
	goto a5
a6:
	d3 = m.Env.PyObject_SetItem(m, r, t, p)
	a = m.M
	if d3 < 0 {
		P = r
		Q = b8
		R = t
		S = p
		T = b7
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
a2:
	d8 = m.G5
	d9 = m.Env.PyObject_SetAttr(m, c, cd, d8)
	a = m.M
	cf = d9
	goto a3
}
func Fn2344(m *base.Module, l0 int32) int32 {
	a := m.M
	var cf, e, cg, al, ch, ci, cj, am, an, G, Q, ao, ap, aq, ar, as int32
	var at, R, ck, cl, cm, cn, S, au, T, av, co, aw, U, cp, ax, cq int32
	var ay, az, aA, aB, V, aC, aD, W, H, X, Y, aE, cr, aF, aG, I int32
	var cs, J, ct, aH, aI, aJ, Z, aK, K, y, cu, aL, aM, cv, aN, aa int32
	var cw, cx, cy, aO, cz, cA, aP, z, aQ, aR, aS, aT, cB, cC, aU, cD int32
	var cE, cF, cG, ab, cH, cI, cJ, cK, ac, cL, cM, aV, cN, cO, cP, cQ int32
	var cR, aW, cS, r, cT, s, aX, cU, aY, u, aZ, cV, cW, cX, a0, a1 int32
	var a2, a3, a4, cY, cZ, t, a5, c0, a6, v, a7, c1, c2, c3, a8, a9 int32
	var ba, bb, bc, c4, c5, b, A, j, bd, be, c6, c7, c8, c9, da, db int32
	var bf, dc, dd, bg, bh, bi, bj, de, df, bk, bl, bm, dg, dh, bn, ad int32
	var bo, bp, ae, di, bq, dj, dk, o, dl, dm, dn, br, do, dp, bs, bt int32
	var bu, bv, k, bw, af, bx, dq, dr, ds, B, dt, du, dv, dw, l, dx int32
	var C, dy, dz, dA, by, dB, dC, bz, bA, bB, bC, D, dD, dE, dF, dG int32
	var p, bD, dH, dI, dJ, dK, bE, dL, dM, bF, bG, bH, bI, E, dN, dO int32
	var dP, dQ, q, bJ, dR, dS, dT, dU, bK, dV, dW, bL, bM, bN, bO, ag int32
	var bP, dX, dY, n, dZ, d0, d1, F, w, bQ, bR, bS, d2, d3, d4, bT int32
	var bU, bV, bW, bX, bY, x, bZ, b0, d5, d6, d7, b1, b2, ah, ai, L int32
	var N, O, i, f, g, h, b3, b4, b5, b6, b7, b8, b9, c, d, d8 int32
	var ca, d9, ea, aj, cb, P, eb, cc, cd, ec, ed, ee, ef, eg, eh, ce int32
	var ak int32
	_, _, _, _, _ = co, dx, dH, dR, dZ
	cf = m.G0
	e = cf - 256
	m.G0 = e
	cg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[23])))
	if al == 0 {
		goto z
	}
	if al != l0 {
		goto A
	}
	ak = 0
i:
	m.G0 = e + 256
	return ak
z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + 1
B:
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23]))) = l0
	G = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24]))) = G
	Q = 0
	if G != 0 {
		goto C
	}
	c = Q
	d = 1
a:
	d8 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[23])))
	if ca == 0 {
		goto D
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[24])))
	if c^1|base.B2i32(ea == 0) != 0 {
		P = ca
		goto E
	}
	aj = m.G1
	Fn2356(m, aj+45794, d, aj+2300)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[23])))
	if cb == 0 {
		goto d
	}
	P = cb
E:
	eb = m.G1
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[23]))) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
d:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[23])))
	if eh != 0 {
		goto F
	}
	ce = -1
G:
	ak = ce
	goto i
A:
	ch = m.G1
	ci = m.G6
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+103071)
	a = m.M
	ak = -1
	goto i
C:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
H:
	ap = m.G1
	aq = m.Env.PyImport_AddModuleRef(m, ap+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25]))) = aq
	if aq == 0 {
		c = Q
		d = 1
		goto a
	}
	ar = m.G1
	as = m.Env.PyImport_AddModuleRef(m, ar+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26]))) = as
	if as == 0 {
		c = Q
		d = 1
		goto a
	}
	at = 0
	R = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23])))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	cm = m.Env.PyObject_SetAttrString(m, ck, R+79008, cl)
	a = m.M
	if !(at <= cm) {
		c = at
		d = 1
		goto a
	}
	cn = m.G7
	S = *(*int32)(unsafe.Add(a, uint32(cn)))
	if S&-65536 == 51314688 {
		goto I
	}
	au = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(S) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(S)>>(uint(au)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T + 45799
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T + 43003
	av = e + 48
	co = m.Env.PyOS_snprintf(m, av, int32(200), T+57353, e+au)
	a = m.M
	aw = 1
	U = 0
	cp = m.Env.PyErr_WarnEx(m, U, av, aw)
	a = m.M
	if cp < U {
		c = U
		d = aw
		goto a
	}
I:
	ax = 0
	cq = m.G1
	ay = m.Env.PyTuple_New(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[27]))) = ay
	if ay == 0 {
		c = ax
		d = 1
		goto a
	}
	az = 0
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+104795, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28]))) = aB
	if aB == 0 {
		c = az
		d = 1
		goto a
	}
	V = 0
	aC = m.G1
	aD = m.Env.PyUnicode_FromStringAndSize(m, aC+104795, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[29]))) = aD
	if aD == V {
		c = V
		d = 1
		goto a
	}
	W = 0
	H = W
	X = W
	Y = W
J:
	aE = m.G1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aE+226928+H))))
	aF = cr & 63
	aG = 0
	I = m.Env.PyUnicode_DecodeUTF8(m, aE+227104+X, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = I
	if I == aG {
		J = I
		goto j
	}
	if uint32(Y) < 3 {
		J = I
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(e)+48))
	J = cs
j:
	if J != 0 {
		goto K
	}
	c = 0
	d = 1
	goto a
L:
	aJ = m.G1
	Z = aJ + 227104 + aH
	aK = m.Env.PyBytes_FromStringAndSize(m, Z, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[30]))) = aK
	K = 1
	y = 0
	if aK == y {
		c = y
		d = K
		goto a
	}
	cu = m.G1
	aL = 13
	aM = m.Env.PyBytes_FromStringAndSize(m, Z+aL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[31]))) = aM
	if aM == 0 {
		c = y
		d = K
		goto a
	}
	cv = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, Z+26, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[32]))) = aN
	if aN == 0 {
		c = y
		d = K
		goto a
	}
	aa = 96
M:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw+805588+aa)))
	cy = m.Env.PyObject_Hash(m, cx)
	a = m.M
	if cy == -1 {
		c = y
		d = K
		goto a
	}
	aO = aa + 4
	if aO != 280 {
		aa = aO
		goto M
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz != 0 {
		goto c
	}
	cA = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	aP = 1
	z = m.Env.PyTuple_Pack(m, aP, e)
	a = m.M
	if z == 0 {
		goto N
	}
	aQ = m.G1
	aR = Fn2345(m, 0, aQ+672624, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[33]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		aU = aR
		goto O
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[33])))
	aU = cC
O:
	if aU != 0 {
		goto k
	}
N:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto k
	}
	c = aP
	d = 1
	goto a
K:
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(ct+805588+H+96))) = J
	aH = X + aF
	aI = Y + 1
	if aI != 43 {
		H = H + 4
		X = aH
		Y = aI
		goto J
	}
	goto L
c:
	b9 = 1
	c = b9
	d = b9
	goto a
k:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE != 0 {
		goto c
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34])))
	if cG == 0 {
		goto Q
	}
	ab = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	cK = m.Env.PyObject_SetAttr(m, cH, cI, cJ)
	a = m.M
	if cK < 0 {
		goto c
	}
Q:
	ac = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ac == 0 {
		goto c
	}
	cL = m.G1
	cM = m.Env.PyDict_GetItemString(m, ac, cL+45799)
	a = m.M
	if cM != 0 {
		goto R
	}
	aV = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
	cO = m.Env.PyDict_SetItemString(m, ac, aV+45799, cN)
	a = m.M
	if cO < 0 {
		goto c
	}
R:
	cP = Fn2346(m)
	a = m.M
	if cP < 0 {
		goto c
	}
	cQ = Fn2347(m)
	a = m.M
	if cQ < 0 {
		goto c
	}
	cR = Fn2348(m)
	a = m.M
	if cR < 0 {
		goto c
	}
	aW = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cS
	r = 1
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	s = Fn2349(m, cT, e+48)
	a = m.M
	if s == 0 {
		c = r
		d = 3
		goto a
	}
	aX = 3
	cU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37])))
	u = Fn2350(m, s, aY)
	a = m.M
	if u == 0 {
		ah = s
		ai = aX
		goto f
	}
	aZ = 0
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[24])))
	cX = m.Env.PyDict_SetItem(m, cW, aY, u)
	a = m.M
	if cX < aZ {
		i = s
		f = aX
		g = u
		h = aZ
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a4 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[40])))
	t = Fn2349(m, cZ, e+48)
	a = m.M
	if t != 0 {
		goto S
	}
	c = r
	d = 4
	goto a
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto g
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		c = r
		d = f
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		c = r
		d = f
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		c = r
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = r
	d = f
	goto a
e:
	i = L
	f = N
	g = O
	h = 0
	goto b
f:
	L = ah
	N = ai
	O = 0
	goto e
S:
	a5 = 4
	c0 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[39])))
	v = Fn2350(m, t, a6)
	a = m.M
	if v == 0 {
		ah = t
		ai = a5
		goto f
	}
	a7 = 0
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[24])))
	c3 = m.Env.PyDict_SetItem(m, c2, a6, v)
	a = m.M
	if c3 < a7 {
		i = t
		f = a5
		g = v
		h = a7
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bc = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[42])))
	b = Fn2351(m, c4, c5)
	a = m.M
	if b == 0 {
		c = r
		d = 8
		goto a
	}
	A = 8
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		ah = b
		ai = A
		goto f
	}
	bd = 0
	be = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	c7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	c8 = m.Env.PyDict_SetItem(m, j, c6, c7)
	a = m.M
	if c8 < bd {
		i = b
		f = A
		g = j
		h = bd
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = m.G10
	db = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[45])))
	if c9 != da {
		goto T
	}
	dc = m.Env.PyDict_SetItem(m, b, bf, j)
	a = m.M
	bg = dc
U:
	bh = 0
	if bg < bh {
		i = b
		f = A
		g = j
		h = bh
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = m.G10
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[41])))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[35])))
	if de != df {
		goto V
	}
	dg = m.Env.PyDict_SetItem(m, b, bm, bl)
	a = m.M
	bn = dg
W:
	ad = 0
	if ad <= bn {
		goto X
	}
	L = b
	N = 11
	O = ad
	goto e
T:
	dd = m.Env.PyObject_SetItem(m, b, bf, j)
	a = m.M
	bg = dd
	goto U
V:
	dh = m.Env.PyObject_SetItem(m, b, bm, bl)
	a = m.M
	bn = dh
	goto W
X:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[46])))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[47])))
	di = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bq == 0 {
		goto Y
	}
	dj = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, ae, bp)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	i = b
	f = 12
	g = ad
	h = 0
	goto b
Y:
	dk = m.Env.PyObject_GetAttr(m, ae, bp)
	a = m.M
	o = dk
	goto Z
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = m.G10
	dn = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[46])))
	if dl != dm {
		goto ab
	}
	do = m.Env.PyDict_SetItem(m, b, br, o)
	a = m.M
	bs = do
ac:
	bt = 0
	if bt <= bs {
		goto ad
	}
	i = b
	f = 12
	g = o
	h = bt
	goto b
ab:
	dp = m.Env.PyObject_SetItem(m, b, br, o)
	a = m.M
	bs = dp
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bw = 0
		i = b
		f = 14
		g = bw
		h = bw
		goto b
	}
	af = 0
	bx = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[48])))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[49])))
	ds = m.Env.PyDict_SetItem(m, k, dq, dr)
	a = m.M
	if !(af <= ds) {
		i = b
		f = 14
		g = k
		h = af
		goto b
	}
	B = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	l = Fn2352(m, B+672576, dt, du, dv, dw)
	a = m.M
	if l == 0 {
		i = b
		f = 14
		g = k
		h = af
		goto b
	}
	dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = k
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	if C == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = m.G10
	dA = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[52])))
	if dy != dz {
		goto ae
	}
	dB = m.Env.PyDict_SetItem(m, b, by, l)
	a = m.M
	bz = dB
af:
	bA = 0
	if bA <= bz {
		goto ag
	}
	i = b
	f = 14
	g = bA
	h = l
	goto b
ae:
	dC = m.Env.PyObject_SetItem(m, b, by, l)
	a = m.M
	bz = dC
	goto af
ag:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	D = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[42])))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	dG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	p = Fn2352(m, D+672592, dD, dE, dF, dG)
	a = m.M
	if p == 0 {
		bD = 0
		i = b
		f = 19
		g = bD
		h = bD
		goto b
	}
	dH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = m.G10
	dK = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[55])))
	if dI != dJ {
		goto ah
	}
	dL = m.Env.PyDict_SetItem(m, b, bE, p)
	a = m.M
	bF = dL
ai:
	bG = 0
	if bG <= bF {
		goto aj
	}
	i = b
	f = 19
	g = bG
	h = p
	goto b
ah:
	dM = m.Env.PyObject_SetItem(m, b, bE, p)
	a = m.M
	bF = dM
	goto ai
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	E = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	dO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	dP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	q = Fn2352(m, E+672608, dN, dO, dP, dQ)
	a = m.M
	if q == 0 {
		bJ = 0
		i = b
		f = 22
		g = bJ
		h = bJ
		goto b
	}
	dR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = m.G10
	dU = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[58])))
	if dS != dT {
		goto ak
	}
	dV = m.Env.PyDict_SetItem(m, b, bK, q)
	a = m.M
	bL = dV
al:
	bM = 0
	if bM <= bL {
		goto am
	}
	i = b
	f = 22
	g = bM
	h = q
	goto b
ak:
	dW = m.Env.PyObject_SetItem(m, b, bK, q)
	a = m.M
	bL = dW
	goto al
am:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	ag = 0
	bP = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[41])))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	n = Fn2353(m, dX, dY, b)
	a = m.M
	if n == ag {
		L = b
		N = A
		O = ag
		goto e
	}
	dZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[37])))
	F = Fn2354(m, d1)
	a = m.M
	if F == 0 {
		i = b
		f = 7
		g = ag
		h = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	w = Fn2355(m, F, e+52, -2147483647)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if w == 0 {
		i = b
		f = 7
		g = 0
		h = n
		goto b
	}
	bS = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[24])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[41])))
	d4 = m.Env.PyDict_SetItem(m, d2, d3, w)
	a = m.M
	if d4 < 0 {
		i = b
		f = A
		g = w
		h = n
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		goto c
	}
	bZ = 0
	b0 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[24])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[59])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, x)
	a = m.M
	if !(bZ <= d7) {
		L = x
		N = 1
		O = bZ
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
D:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		goto d
	}
	ed = m.G1
	ee = m.G3
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+45794)
	a = m.M
	goto d
F:
	ce = 0
	goto G
}
func Fn2903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cK, b, cL, am, an, aP, cM, cN, t, ad, cO, cP, cQ, ae, aQ int32
	var O, cR, cS, cT, cU, aR, cV, cW, af, cX, cY, cZ, aS, aT, aU, aV int32
	var aW, j, ag, c0, c1, c2, aX, c3, ao, c4, P, aY, aZ, c5, c6, c7 int32
	var a0, l, c8, c9, ap, aq, a1, a2, a3, a4, a5, Q, A, a6, a7, d int32
	var a8, a9, ba, bb, da, db, bc, dc, dd, de, df, dg, bd, dh, di, be int32
	var bf, dj, bg, bh, bi, bj, ar, n, dk, bk, dl, bl, dm, dn, o, as int32
	var do, bm, dp, bn, dq, dr, p, at, bo, bp, bq, br, bs, bt, bu, au int32
	var bv, bw, bx, by, ds, dt, av, bz, du, aw, ax, bA, bB, dv, dw, dx int32
	var dy, bC, dz, dA, bD, dB, c, bE, dC, ay, dD, R, bF, bG, dE, dF int32
	var dG, dH, dI, bH, e, dJ, dK, dL, dM, bI, bJ, dN, bK, az, dO, bL int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, ah, d0, d1, aA, bM int32
	var d2, d3, q, bN, d4, d5, bO, d6, d7, ai, bP, bQ, r, d8, d9, ea int32
	var k, bR, bS, bT, bU, eb, ec, bV, ed, ee, B, bW, bX, ef, eg, aB int32
	var aC, bY, bZ, b0, b1, b2, C, u, b3, b4, eh, v, b5, S, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ei, ce, aD, cf, ej, cg, ch, ci, ek, aE int32
	var aF, aG, aH, aj, aI, cj, ck, D, E, F, G, H, cl, cm, T, U int32
	var V, W, aJ, aK, aL, aM, aN, I, J, K, L, X, N, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, f, g, h, i, cA, el int32
	var Y, Z, ak, aa, ab, cB, w, x, y, z, cC, cD, cE, cF, cG, cH int32
	var s, al, cI, cJ, ac int32
	var em int64
	_, _ = cQ, cZ
	aO = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	cL = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	if l3 == aO {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 64735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 104795
	cX = m.G13
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, af+104387, b)
	a = m.M
b:
	aW = m.G1
	Fn2460(m, aW+64699, 2793, aW+2690)
	a = m.M
	ac = 0
e:
	m.G0 = b + 96
	return ac
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		ac = s
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		ac = s
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		ac = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ac = s
	goto e
s:
	ag = 0
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[62])))
	c2 = m.Env.PyObject_HasAttrWithError(m, O, c1)
	a = m.M
	switch c2 + 1 {
	case 0:
		f = ag
		g = ag
		h = ag
		i = 2797
		goto a
	case 1:
		goto V
	default:
	}
	aX = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[63])))
	ao = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[64])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ao, c4)
	a = m.M
	if P == 0 {
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		l = P
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
	l = P
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c9 = m.G22
	if c8 == c9 {
		goto X
	}
	a5 = b + 84
	Q = l
	A = 0
	a6 = -2147483648
Y:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	d = Fn2447(m, Q, a5, a6)
	a = m.M
	if A == a7 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	if d == 0 {
		goto i
	}
	da = m.G5
	if j != da {
		goto Z
	}
	db = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bc {
		goto v
	}
	dc = m.G11
	*(*int32)(unsafe.Add(a, uint32(dc))) = bc + 1
v:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[65])))
	dx = m.Env.PyObject_GetOptionalAttr(m, O, dw, b+80)
	a = m.M
	if dx != 0 {
		goto aa
	}
	dy = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bC {
		goto ab
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bC + 1
ab:
	dA = m.G5
	c = dA
ac:
	bE = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[63])))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[66])))
	dD = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dC, ay, dD)
	a = m.M
	if R == 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		e = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bF + 1
	e = R
w:
	dJ = m.G12
	if c == dJ {
		goto x
	}
	dK = m.G11
	if c == dK {
		goto x
	}
	dL = m.G5
	if c != dL {
		goto ae
	}
x:
	dM = m.G12
	bK = base.B2i32(c == dM)
af:
	if bK == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G25
	if az != dO {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		q = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
	q = c
y:
	bN = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	bO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d7 = m.G11
	ai = Fn2671(m, b+80, 3, d6+12, bO<<25>>31+int32(uint32(bO)>>2)&7)
	a = m.M
	if ai != 0 {
		goto ai
	}
	I = c
	J = 0
	K = d7
	L = 2810
	X = e
	N = q
z:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if N == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if J == 0 {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	ct = I
	cu = J
	cv = K
	cw = L
aj:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	f = d
	g = ct
	h = cv
	i = cw
a:
	cA = m.G1
	Fn2460(m, cA+64699, i, cA+2690)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = f
	Z = g
	ak = el
	aa = h
	ab = ag
B:
	if 1073741823 < ak {
		w = Y
		x = Z
		y = aa
		z = ab
		goto k
	}
	cB = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		w = Y
		x = Z
		y = aa
		z = ab
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = Y
	x = Z
	y = aa
	z = ab
k:
	if w == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if x == 0 {
		s = z
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		s = z
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		s = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = z
	goto c
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU != 0 {
		j = aU
		goto s
	}
	aV = m.G1
	Fn2460(m, aV+64699, 2795, aV+2690)
	a = m.M
	s = 0
	goto c
al:
	if t == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
n:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[61])))
	cT = m.Env.PyObject_GetOptionalAttr(m, O, cS, b+80)
	a = m.M
	if cT != 0 {
		goto ak
	}
	cU = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aR {
		goto am
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aR + 1
am:
	cW = m.G5
	j = cW
	goto s
q:
	if l2 != 1 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	O = ae
	goto n
r:
	cM = m.G1
	cN = Fn2662(m, l3, l1+l2<<2, b+80, b+64, l2, am, cM+64735)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cN < 0 {
		goto al
	}
	if l2 != 0 {
		O = t
		goto n
	}
	if t != 0 {
		O = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 64735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 104795
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, ad+104387, b+32)
	a = m.M
	goto b
T:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto r
C:
	cz = 0
	f = cx
	g = cz
	h = cz
	i = cy
	goto a
i:
	cx = 0
	cy = 2798
	goto C
o:
	I = aJ
	J = aK
	K = aL
	L = aM
	X = aN
	N = 0
	goto z
f:
	if W == 0 {
		f = d
		g = T
		h = U
		i = V
		goto a
	}
	aJ = T
	aK = 0
	aL = U
	aM = V
	aN = W
	goto o
g:
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		T = D
		U = E
		V = F
		W = G
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		T = D
		U = E
		V = F
		W = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = D
	U = E
	V = F
	W = G
	goto f
D:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if aI == 0 {
		T = aE
		U = aF
		V = aG
		W = aH
		goto f
	}
	D = aE
	E = aF
	F = aG
	G = aH
	H = aI
	goto g
F:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if bA <= 1073741823 {
		goto ap
	}
	w = aw
	x = 0
	y = ax
	z = j
	goto k
G:
	dk = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[61])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bl == 0 {
		goto aq
	}
	dm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, bk)
	a = m.M
	o = dm
ar:
	if o != 0 {
		goto as
	}
	as = 0
	D = as
	E = as
	F = 2802
	G = as
	H = n
	goto g
V:
	bf = 0
	dj = m.G5
	if j != dj {
		aw = bf
		ax = bf
		goto F
	}
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		s = bg
		goto c
	}
	bi = m.G5
	bj = bh + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	ar = 0
	Y = ar
	Z = ar
	ak = bj
	aa = ar
	ab = bi
	goto B
W:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto at
	}
	c5 = m.G17
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, aZ, c6)
	a = m.M
	if c7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a0 = Fn2463(m, ao)
	a = m.M
	if a0 == 0 {
		goto i
	}
	l = a0
	goto t
X:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
au:
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2 + 1
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	a5 = b + 80
	Q = ap
	A = aq
	a6 = 1
	goto Y
Z:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[69])))
	df = m.Env.PyObject_GetOptionalAttr(m, j, de, b+80)
	a = m.M
	if df != 0 {
		goto aw
	}
	dg = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bd {
		goto ax
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = bd + 1
ax:
	di = m.G5
	n = di
	goto G
aw:
	be = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if be != 0 {
		n = be
		goto G
	}
	cx = d
	cy = 2803
	goto C
aq:
	dn = m.Env.PyObject_GetAttr(m, d, bk)
	a = m.M
	o = dn
	goto ar
as:
	do = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[69])))
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bn == 0 {
		goto ay
	}
	dq = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, o, bm)
	a = m.M
	p = dq
az:
	if p != 0 {
		goto aA
	}
	at = 0
	aE = at
	aF = at
	aG = 2802
	aH = at
	aj = o
	aI = n
	goto D
ay:
	dr = m.Env.PyObject_GetAttr(m, o, bm)
	a = m.M
	p = dr
	goto az
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bq = 0
	br = 2803
	bs = Fn2858(m, p, j)
	a = m.M
	if !(bq <= bs) {
		D = bq
		E = 0
		F = br
		G = p
		H = n
		goto g
	}
	if bs != 0 {
		goto aB
	}
	au = 0
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ds = m.G11
	dt = m.G12
	if au != 0 {
		goto aD
	}
	av = ds
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bz + 1
aF:
	du = m.G12
	if au == 0 {
		goto v
	}
	aw = d
	ax = du
	goto F
aB:
	bt = 0
	bu = Fn2858(m, p, n)
	a = m.M
	if bt <= bu {
		au = bu
		goto aC
	}
	D = bt
	E = 0
	F = br
	G = p
	H = n
	goto g
aD:
	av = dt
	goto aE
ap:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	Y = aw
	Z = 0
	ak = bB
	aa = ax
	ab = j
	goto B
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dB = m.G11
	if bD != 0 {
		c = bD
		goto ac
	}
	f = d
	g = 0
	h = dB
	i = 2807
	goto a
ad:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	dE = m.G17
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.G11
	dH = m.Env.PyErr_GivenExceptionMatches(m, bG, dF)
	a = m.M
	if dH != 0 {
		goto aG
	}
	f = d
	g = c
	h = dG
	i = 2808
	goto a
L:
	dI = m.G11
	bH = Fn2463(m, ay)
	a = m.M
	if bH != 0 {
		e = bH
		goto w
	}
	f = d
	g = c
	h = dI
	i = 2808
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ae:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	dN = m.G11
	if bI <= bJ {
		bK = bJ
		goto af
	}
	aJ = c
	aK = bI
	aL = dN
	aM = 2810
	aN = e
	goto o
d:
	d8 = m.G5
	if r != d8 {
		k = r
		goto aH
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[70])))
	k = ea
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bR + 1
aI:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bU = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ee = m.G11
	B = Fn2671(m, b+80, 3, ed+107, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if B != 0 {
		goto aJ
	}
	I = c
	J = k
	K = ee
	L = 2809
	X = e
	N = 0
	goto z
ag:
	d1 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[73])))
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bM {
		r = aA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bM + 1
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[73])))
	r = d3
	goto d
ah:
	dP = m.G24
	if az != dP {
		goto aK
	}
	dQ = m.G24
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	dS = m.T0[dR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = dS
N:
	d0 = m.G11
	if ah != 0 {
		q = ah
		goto y
	}
	aJ = c
	aK = 0
	aL = d0
	aM = 2810
	aN = e
	goto o
aK:
	dT = m.G23
	if az == dT {
		dU = m.G23
		dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
		dW = m.T0[dV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ah = dW
		goto N
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[74])))
	dZ = m.Env.PyObject_Format(m, c, dY)
	a = m.M
	ah = dZ
	goto N
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		r = ai
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		r = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = ai
	goto d
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G22
	if ef == eg {
		goto aL
	}
	b2 = b + 72
	C = e
	u = 0
	b3 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	b4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	v = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[76])))
	if v == 0 {
		goto aN
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b5 + 1
aO:
	S = m.Env.PyObject_Vectorcall(m, C, b2, b3, v)
	a = m.M
	if u == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ei = m.G11
	ce = 2808
	if S == 0 {
		f = d
		g = c
		h = ei
		i = ce
		goto a
	}
	aD = 0
	Fn2495(m, S, aD, aD, aD)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	ej = m.G11
	if 1073741823 < cf {
		f = d
		g = c
		h = ej
		i = ce
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	ch = m.G11
	ci = 2808
	if cg == 0 {
		ct = c
		cu = S
		cv = ch
		cw = ci
		goto aj
	}
	f = d
	g = c
	h = ch
	i = ci
	goto a
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bY {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bY + 1
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bZ + 1
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	b2 = b + 68
	C = aB
	u = aC
	b3 = 2
	goto aM
aN:
	ek = m.G11
	aE = c
	aF = ek
	aG = 2808
	aH = C
	aj = B
	aI = u
	goto D
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, b, aO, cP, k, aP, K, aQ, aB, cQ, cR, cS, cT, aC, cU, aR int32
	var aS, cV, af, cW, cX, cY, aT, aD, cZ, aE, ag, aU, ah, c0, e, aV int32
	var aW, c1, aX, c2, aY, c3, c4, g, ai, aj, c5, aZ, c6, c7, c8, a0 int32
	var c9, da, a1, db, a2, a3, a4, a5, x, a6, a7, dc, dd, aF, aG, a8 int32
	var a9, de, ak, al, aH, aI, L, ba, bb, t, bc, bd, n, h, i, c int32
	var df, B, be, bf, bg, d, bh, bi, dg, bj, dh, bk, di, dj, o, bl int32
	var dk, dl, dm, dn, bm, bn, bo, bp, bq, br, do, dp, u, dq, dr, N int32
	var O, bs, bt, aJ, aK, bu, bv, y, P, am, an, ds, dt, bw, ao, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, du, bG, dv, bH, dw, dx, j, Q int32
	var dy, dz, dA, dB, dC, dD, dE, dF, ap, bI, bJ, aL, dG, aq, bK, bL int32
	var bM, l, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, R, dS, z int32
	var bN, dT, dU, dV, bO, bP, bQ, bR, bS, bT, S, bU, bV, bW, bX, dW int32
	var dX, A, bY, dY, dZ, C, bZ, b0, b1, b2, b3, b4, b5, b6, f, b7 int32
	var d0, aM, d1, T, b8, b9, ca, d2, d3, d4, cb, ar, d5, aN, U, cc int32
	var cd, d6, ce, cf, V, W, X, Y, cg, ch, ci, cj, p, q, r, s int32
	var as, at, au, av, aw, ax, ck, cl, D, E, F, cm, cn, co, cp, cq int32
	var cr, cs, Z, aa, ab, v, ac, ad, w, ay, ct, cu, az, cv, cw, cx int32
	var cy, cz, cA, cB, G, H, I, ae, J, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, aA int32
	_, _, _ = cY, c8, dQ
	cO = m.G0
	b = cO - 96
	m.G0 = b
	if l3 == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto y
	}
	if aO == 0 {
		goto x
	}
	cP = m.G1
	Fn3438(m, cP+18401, l3)
	a = m.M
y:
	aT = m.G1
	Fn3304(m, aT+18362, 361, aT+2006)
	a = m.M
	aA = 0
i:
	m.G0 = b + 96
	return aA
j:
	if H == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if I == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto m
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if J == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cM {
		aA = ae
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cN
	if cN != 0 {
		aA = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aA = ae
	goto i
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	cB = m.G1
	Fn3304(m, cB+18362, ac, cB+2006)
	a = m.M
	G = Z
	H = aa
	I = ab
	ae = 0
	J = ad
	goto j
A:
	cs = 0
	Z = cn
	aa = co
	ab = cp
	v = cs
	ac = cq
	ad = cr
	w = cs
	goto d
c:
	cm = 0
	cn = D
	co = E
	cp = cm
	cq = F
	cr = cm
	goto A
B:
	if 1073741823 < aE {
		goto C
	}
	aU = aE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	ah = 0
	c0 = m.G5
	if ag != c0 {
		V = ah
		W = ah
		X = ah
		Y = ah
		goto f
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto X
	}
	aV = 0
	D = aV
	E = aV
	F = 371
	goto c
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD != 0 {
		goto Z
	}
	D = 0
	E = aB
	F = 370
	goto c
x:
	if l2 != 2 {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
ab:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
ac:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[77])))
	cS = m.Env.PyObject_GetOptionalAttr(m, k, cR, b+64)
	a = m.M
	if cS != 0 {
		goto Y
	}
	cT = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aC {
		aS = aC
		goto ad
	}
	cU = m.G5
	aR = aC + 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = aR
	aS = aR
ad:
	cV = m.G5
	aE = aS
	ag = cV
	goto B
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 18401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21106
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, af+104387, b+32)
	a = m.M
	goto y
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cZ
	ag = aD
	goto B
D:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		Z = as
		aa = e
		ab = at
		v = au
		ac = av
		ad = aw
		w = ax
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		Z = as
		aa = e
		ab = at
		v = au
		ac = av
		ad = aw
		w = ax
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = as
	aa = e
	ab = at
	v = au
	ac = av
	ad = aw
	w = ax
	goto d
a:
	as = B
	at = d
	au = p
	av = q
	aw = r
	ax = s
	goto D
E:
	p = 0
	q = cj
	r = c
	s = n
	goto a
F:
	p = 0
	q = Q
	r = c
	s = j
	goto a
f:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		G = V
		H = W
		I = X
		ae = cg
		J = Y
		goto j
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	G = V
	H = W
	I = X
	ae = ci
	J = Y
	goto j
X:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	c1 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[78])))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aY == aW {
		goto ae
	}
	c3 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	g = c3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	ai = 372
	aj = 0
	if g == aj {
		D = aj
		E = e
		F = ai
		goto c
	}
	c5 = m.G5
	if g != c5 {
		goto ag
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 14935
	c6 = m.G4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aZ+104551, b)
	a = m.M
	D = aj
	E = e
	F = ai
	goto c
ae:
	c4 = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	g = c4
	goto af
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = m.G10
	da = m.G1
	if a0 == c9 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[79])))
	db = m.G38
	if a0 != db {
		goto ai
	}
ah:
	a2 = m.Env.PyDict_Size(m, g)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3 <= 1073741823 {
		goto aj
	}
	aH = a2
	aI = 1
	L = g
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	if L == 0 {
		D = aj
		E = e
		F = ai
		goto c
	}
	ba = aH
	bb = aI
	t = L
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	h = n
	i = n
	c = n
g:
	df = Fn3422(m, t, ba, b+92, b+84, b+88, bb)
	a = m.M
	switch df + 1 {
	case 0:
		as = h
		at = i
		au = 0
		av = 372
		aw = c
		ax = n
		goto D
	case 1:
		goto al
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == bg {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dg = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[80])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bk == 0 {
		goto am
	}
	di = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	o = di
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	bl = 374
	if o == 0 {
		cj = bl
		goto E
	}
	dk = m.G12
	if o == dk {
		goto I
	}
	dl = m.G11
	if o == dl {
		goto I
	}
	dm = m.G5
	if o != dm {
		goto ao
	}
I:
	dn = m.G12
	bB = base.B2i32(o == dn)
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	if bB == bE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
ar:
	du = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[81])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bH == 0 {
		goto as
	}
	dw = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	j = dw
at:
	Q = 376
	if j == 0 {
		cj = Q
		goto E
	}
	dy = m.G5
	if j != dy {
		goto au
	}
	dz = m.G1
	dA = m.G13
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+49899)
	a = m.M
	dC = m.G5
	p = 0
	q = Q
	r = c
	s = dC
	goto a
K:
	ba = 0
	bb = a5
	t = x
	goto ak
ai:
	if a1 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a5 = 0
	x = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), a5)
	a = m.M
	if x != 0 {
		goto aw
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	D = a6
	E = e
	F = ai
	goto c
aj:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + a4
	aH = a2
	aI = a4
	L = g
	goto G
h:
	aH = ak
	aI = 0
	L = al
	goto G
av:
	de = m.Env.PyObject_GetIter(m, g)
	a = m.M
	ak = 0
	al = de
	goto h
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dc = m.G32
	if a7 == dc {
		goto K
	}
	dd = m.G37
	if a7 == dd {
		goto K
	}
	aF = m.Env.PyObject_GetIter(m, x)
	a = m.M
	aG = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		ak = aG
		al = aF
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		ak = aG
		al = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ak = aG
	al = aF
	goto h
L:
	p = ce
	q = cf
	r = f
	s = 0
	goto a
ax:
	ce = cd
	cf = 381
	goto L
al:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = 382
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[82])))
	u = Fn3294(m, dp)
	a = m.M
	if u != 0 {
		goto ay
	}
	Z = h
	aa = e
	ab = i
	v = 0
	ac = br
	ad = c
	w = bq
	goto d
am:
	dj = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	o = dj
	goto an
ao:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bm <= bn {
		bB = bn
		goto ap
	}
	p = bm
	q = bl
	r = c
	s = 0
	goto a
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dr = m.G22
	if dq == dr {
		goto az
	}
	y = u
	P = 0
	am = b + 64 | 4
	an = -2147483645
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	bw = 0
	ao = Fn3295(m, y, am, an, bw)
	a = m.M
	Fn3280(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	if ao == 0 {
		cn = h
		co = e
		cp = i
		cq = br
		cr = c
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		V = h
		W = e
		X = i
		Y = c
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA
	if bA != 0 {
		V = h
		W = e
		X = i
		Y = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = h
	W = e
	X = i
	Y = c
	goto f
az:
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bt + 1
aB:
	aJ = 4
	aK = b + 64
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		y = N
		P = O
		am = aK
		an = aJ
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		y = N
		P = O
		am = aK
		an = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = N
	P = O
	am = aK
	an = aJ
	goto u
b:
	b7 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[83])))
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[84])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if T == 0 {
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b8 < 1073741824 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == T {
		h = B
		i = d
		c = f
		goto g
	}
v:
	cd = 0
	d6 = m.Env.PyDict_SetItem(m, e, B, f)
	a = m.M
	if cd <= d6 {
		h = B
		i = d
		c = f
		goto g
	}
	goto ax
O:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = b6
	goto b
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
aE:
	dW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dX = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[85])))
	if A != 0 {
		goto aF
	}
	b3 = d
aG:
	p = 0
	q = 379
	r = c
	s = b3
	goto a
as:
	dx = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	j = dx
	goto at
au:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dE = m.G10
	if dD != dE {
		goto aH
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if dF != 1 {
		goto aI
	}
	l = j
e:
	dH = m.Env.PyDict_Update(m, l, e)
	a = m.M
	if -1 < dH {
		goto aJ
	}
	dI = m.G4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_ExceptionMatches(m, dJ)
	a = m.M
	if dK == 0 {
		p = l
		q = Q
		r = c
		s = n
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = m.G1
	dO = m.G13
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+43708, b+16)
	a = m.M
	p = l
	q = Q
	r = c
	s = n
	goto a
P:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = bM
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	dG = m.G10
	aq = Fn3295(m, dG, b+68, -2147483647, aL)
	a = m.M
	if aq == aL {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		l = aq
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		l = aq
		goto e
	}
	bM = aq
	goto P
aI:
	ap = m.Env.PyDict_Copy(m, j)
	a = m.M
	if ap == 0 {
		goto F
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		l = ap
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ == 0 {
		bM = ap
		goto P
	}
	l = ap
	goto e
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	dR = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	dS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[86])))
	if z == 0 {
		bU = l
		goto aK
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aL:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[87])))
	dV = m.Env.PyObject_VectorcallMethod(m, dU, b+64, int32(-2147483647), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if R == 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		goto aM
	}
	bU = 0
aK:
	p = bU
	q = 375
	r = c
	s = n
	goto a
aM:
	if c == 0 {
		f = S
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		f = S
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW == 0 {
		b6 = S
		goto O
	}
	f = S
	goto b
aN:
	if c == 0 {
		f = C
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		f = C
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		f = C
		goto b
	}
	b6 = C
	goto O
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bY + 1
aO:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[87])))
	C = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483647), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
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
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	if C != 0 {
		goto aN
	}
	b3 = 0
	goto aG
U:
	if 1073741823 < aN {
		goto V
	}
	cc = aN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == U {
		h = B
		i = d
		c = f
		goto g
	}
	goto v
aC:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto W
	}
	d2 = m.G17
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, ca, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	ce = cb
	cf = 380
	goto L
aD:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	aN = b9
	U = T
	goto U
W:
	ar = Fn3307(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ar != 0 {
		goto aQ
	}
	p = 0
	q = 380
	r = f
	s = n
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	aN = d5
	U = ar
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == U {
		h = B
		i = d
		c = f
		goto g
	}
	goto v
	goto v
}
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, cN, b, cO, aq, ar, aQ, as, cP, cQ, r, T, cR, cS, cT, U int32
	var aR, l, at, V, au, A, cU, av, s, cV, aS, aw, W, cW, cX, cY int32
	var aT, aU, aV, ax, aW, cZ, X, c, d, Y, aX, c0, c1, c2, aY, c3 int32
	var g, c4, aZ, c5, a0, c6, c7, t, c8, c9, B, F, a1, a2, ay, az int32
	var a3, a4, n, u, Z, aa, a5, C, a6, a7, a8, a9, aA, ba, bb, bc int32
	var bd, be, bf, G, bg, ab, bh, bi, bj, bk, bl, bm, v, ac, bn, bo int32
	var bp, bq, br, H, ad, bs, bt, bu, bv, da, ae, w, o, db, bw, dc int32
	var dd, de, df, dg, aB, bx, by, aC, dh, bz, aD, bA, di, dj, aE, bB int32
	var af, bC, dk, dl, dm, bD, dn, e, bE, do, aF, dp, I, bF, bG, dq int32
	var dr, ds, bH, h, dt, bI, du, bJ, dv, dw, D, J, dx, dy, K, L int32
	var bK, bL, aG, aH, bM, bN, p, x, ag, ah, bO, N, bP, bQ, bR, bS int32
	var bT, bU, bV, dz, dA, O, P, bW, bX, aI, aJ, bY, bZ, q, y, ai int32
	var aj, b0, E, b1, b2, b3, b4, b5, b6, aK, b7, b8, b9, ca, aL, Q int32
	var aM, cb, cc, aN, cd, ce, aO, cf, cg, ch, ak, ci, cj, ck, cl, cm int32
	var cn, co, R, cp, i, j, k, z, cq, al, cr, cs, ct, cu, cv, cw int32
	var am, cx, cy, cz, cA, an, cB, cC, ao, cD, cE, cF, cG, cH, cI, cJ int32
	var f, ap, cK, cL, cM, S int32
	var dB int64
	_, _, _, _ = cT, cY, c2, dm
	aP = 0
	cN = m.G0
	b = cN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	cO = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dB
	if l3 == aP {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 104795
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, W+104387, b+32)
	a = m.M
b:
	cM = m.G1
	Fn3304(m, cM+58117, 515, cM+2006)
	a = m.M
	S = 0
d:
	m.G0 = b + 112
	return S
H:
	Y = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if Y != 0 {
		goto Z
	}
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX + 32797
	c0 = m.G14
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, aX+50000, b+16)
	a = m.M
	v = 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if v == bp {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == H {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(A)+88))
	da = m.G51
	ae = 517
	if bv == bu {
		R = ae
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	o = *(*int32)(unsafe.Add(a, uint32(da)))
	if w == o {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if bw&67108864 == 0 {
		goto aa
	}
	dc = Fn3471(m, w, o)
	a = m.M
	aE = dc
I:
	if aE == 0 {
		R = ae
		goto f
	}
k:
	bB = m.G1
	Fn3304(m, bB+58117, 517, bB+2006)
	a = m.M
	Fn3436(m, A, b+108, b+104, b+100)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if af != 0 {
		goto ab
	}
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC + 32797
	dk = m.G14
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bC+50000, b)
	a = m.M
	R = 523
f:
	cp = 0
	i = cp
	j = cp
	k = H
	z = R
c:
	cq = *(*int32)(unsafe.Add(a, uint32(A)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = X
	if al == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cJ = m.G1
	Fn3304(m, cJ+58117, z, cJ+2006)
	a = m.M
	f = 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		S = f
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cK {
		S = f
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL
	if cL != 0 {
		S = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = f
	goto d
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
ae:
	cZ = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	X = s
	c = ax
	d = cZ
	goto H
af:
	if r == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
u:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	au = b + 92
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(A)+92))
	av = cU
ag:
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	if s == 0 {
		goto ah
	}
	cV = m.G5
	if s != cV {
		goto ac
	}
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aS != 0 {
		av = aS
		goto ag
	}
	aw = 0
	X = aw
	c = aw
	d = aw
	goto H
F:
	if l2 != 1 {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	l = U
	goto u
G:
	as = 0
	cP = m.G1
	cQ = Fn3405(m, l3, l1+l2<<2, b+88, as, b+84, l2, aq, cP+58171, as)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cQ < as {
		goto af
	}
	if l2 != 0 {
		l = r
		goto u
	}
	if r != 0 {
		l = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T + 104795
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, T+104387, b+64)
	a = m.M
	goto b
X:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	goto G
J:
	i = e
	j = 0
	k = H
	z = 523
	goto c
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = co
	goto a
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aY {
		g = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	g = c3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[81])))
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a0 == 0 {
		goto al
	}
	c6 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l, aZ)
	a = m.M
	t = c6
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if t == 0 {
		v = g
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = m.G22
	if c8 == c9 {
		goto an
	}
	n = 0
	u = g
	Z = au
	aa = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	a5 = 0
	C = Fn3295(m, u, Z, aa, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if n == a5 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	if C == bc {
		v = aA
		goto h
	}
	bd = m.Env.PyObject_Hash(m, C)
	a = m.M
	if bd == -1 {
		v = aA
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto N
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	G = m.Env.PyLong_FromSsize_t(m, bd)
	a = m.M
	if G != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto e
al:
	c7 = m.Env.PyObject_GetAttr(m, l, aZ)
	a = m.M
	t = c7
	goto am
an:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	ay = 2
	az = b + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		n = F
		u = B
		Z = az
		aa = ay
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		n = F
		u = B
		Z = az
		aa = ay
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = F
	u = B
	Z = az
	aa = ay
	goto v
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	if ab == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if d == 0 {
		f = G
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		f = G
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		co = G
		goto K
	}
	f = G
	goto a
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto g
	}
	if -1 < bw {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if df&1073741824 == 0 {
		goto g
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dg&64 == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aB == 0 {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bx < 1 {
		R = ae
		goto f
	}
	by = bx
	aC = aB + 16
as:
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dh == o {
		goto k
	}
	bz = by + -1
	if bz == 0 {
		R = ae
		goto f
	}
	by = bz
	aC = aC + 4
	goto as
g:
	dj = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	aE = dj
	goto I
ar:
	aD = w
at:
	if aD == 0 {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bA != o {
		aD = bA
		goto at
	}
	goto k
au:
	di = m.G19
	aE = base.B2i32(o == di)
	goto I
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		e = af
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
	dn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e = dn
av:
	bE = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[83])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[89])))
	dp = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, do, aF, dp)
	a = m.M
	if I == 0 {
		goto aw
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		h = I
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	h = I
O:
	dt = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[81])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bJ == 0 {
		goto ax
	}
	dv = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	D = dv
ay:
	J = 523
	if D == 0 {
		i = e
		j = h
		k = H
		z = J
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dy = m.G22
	if dx == dy {
		goto az
	}
	p = 0
	x = h
	ag = -2147483647
	ah = au
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	bO = 0
	N = Fn3295(m, x, ah, ag, bO)
	a = m.M
	if p == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if N != 0 {
		goto aA
	}
	bV = 0
	i = e
	j = bV
	k = bV
	z = J
	goto c
aw:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aB
	}
	dq = m.G17
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bG, dr)
	a = m.M
	if ds == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bH = Fn3307(m, aF)
	a = m.M
	if bH == 0 {
		goto J
	}
	h = bH
	goto O
ax:
	dw = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	D = dw
	goto ay
az:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bK + 1
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
aD:
	aG = 2
	aH = b + 88
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		p = L
		x = K
		ag = aG
		ah = aH
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		p = L
		x = K
		ag = aG
		ah = aH
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = L
	x = K
	ag = aG
	ah = aH
	goto z
aA:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G22
	if dz == dA {
		goto aE
	}
	q = 0
	y = e
	ai = -2147483647
	aj = au
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	b0 = 0
	E = Fn3295(m, y, aj, ai, b0)
	a = m.M
	if q == b0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	aK = 0
	if E != 0 {
		goto aF
	}
	b7 = 0
	i = b7
	j = aK
	k = b7
	z = J
	goto c
aE:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bW + 1
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
aH:
	aI = 2
	aJ = b + 88
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		q = P
		y = O
		ai = aI
		aj = aJ
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		q = P
		y = O
		ai = aI
		aj = aJ
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = P
	y = O
	ai = aI
	aj = aJ
	goto B
aF:
	b8 = m.Env.PyObject_Hash(m, E)
	a = m.M
	if b8 == -1 {
		i = 0
		j = aK
		k = E
		z = J
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	aL = 0
	Q = m.Env.PyLong_FromSsize_t(m, b8)
	a = m.M
	if Q == aL {
		i = aL
		j = aK
		k = aL
		z = J
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	ch = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = X
	if ak == 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		f = Q
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		f = Q
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		f = Q
		goto a
	}
	co = Q
	goto K
}
func Fn4646(m *base.Module) int32 {
	a := m.M
	var aH, b, S, c, w, aI, aJ, aK, aL, aM, T, x, aN, aO, aP, aQ int32
	var aR, U, y, aS, aT, aU, aV, aW, V, z, aX, aY, aZ, a0, a1, W int32
	var A, a2, a3, a4, a5, a6, X, B, a7, a8, a9, ba, bb, Y, C, bc int32
	var bd, be, bf, bg, Z, D, bh, bi, bj, bk, bl, aa, g, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, ab, s, bv, bw, bx, by, bz, bA, ac, t int32
	var bB, bC, bD, bE, bF, bG, ad, k, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var ae, E, bP, bQ, bR, bS, bT, af, l, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, ag, n, b2, b3, ah, b4, N, b5, b6, b7, ai, F, b8, b9, ca int32
	var cb, cc, aj, f, cd, ce, cf, cg, ch, ak, ci, cj, ck, cl, al, h int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, am, i, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, an, G, cE, cF, cG, cH, cI, ao, p, cJ, cK, cL int32
	var cM, cN, cO, cP, ap, q, cQ, cR, cS, cT, cU, cV, cW, aq, H, cX int32
	var cY, cZ, c0, c1, ar, I, c2, c3, c4, c5, c6, as, u, c7, c8, c9 int32
	var da, db, dc, at, J, dd, de, df, dg, dh, au, j, di, dj, dk, dl int32
	var O, dm, dn, do, dp, av, e, dq, dr, ds, dt, du, dv, dw, P, dx int32
	var dy, dz, dA, aw, o, dB, dC, dD, dE, dF, dG, dH, dI, ax, r, dJ int32
	var dK, dL, dM, dN, dO, dP, ay, v, dQ, dR, dS, dT, dU, dV, az, d int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aA, K, d9 int32
	var ea, eb, ec, ed, aB, aC, aD, Q, aE, R, aF, aG, L int32
	var ee, ef int64
	aH = m.G0
	b = aH - 192
	m.G0 = b
	S = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		L = S
		goto b
	}
	w = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	T = Fn4676(m, b+140, b+144, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95]))) = T
	if T == 0 {
		goto a
	}
	x = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	U = Fn4676(m, b+136, b+144, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99]))) = U
	if U == 0 {
		goto a
	}
	y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	V = Fn4676(m, b+132, b+144, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102]))) = V
	if V == 0 {
		goto a
	}
	z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	W = Fn4676(m, b+128, b+144, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105]))) = W
	if W == 0 {
		goto a
	}
	A = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	X = Fn4676(m, b+124, b+144, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108]))) = X
	if X == 0 {
		goto a
	}
	B = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[107])))
	Y = Fn4676(m, b+120, b+144, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[110]))) = Y
	if Y == 0 {
		goto a
	}
	C = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
	Z = Fn4676(m, b+116, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113]))) = Z
	if Z == 0 {
		goto a
	}
	D = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	bk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	aa = Fn4676(m, b+112, b+144, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	ab = Fn4676(m, b+108, b+144, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128])))
	ac = Fn4676(m, b+104, b+144, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132])))
	ad = Fn4676(m, b+100, b+144, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	ae = Fn4676(m, b+96, b+144, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141]))) = ae
	if ae == 0 {
		goto a
	}
	E = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	af = Fn4676(m, b+92, b+144, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145]))) = af
	if af == 0 {
		goto a
	}
	l = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	ag = Fn4676(m, b+88, b+144, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152]))) = ag
	if ag == 0 {
		goto a
	}
	n = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	ai = Fn4676(m, b+84, b+144, b6, ah, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	aj = Fn4676(m, b+80, b+144, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[161]))) = aj
	if aj == 0 {
		goto a
	}
	f = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	al = Fn4676(m, b+76, b+144, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = al
	if al == 0 {
		goto a
	}
	h = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	am = Fn4676(m, b+72, b+144, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173]))) = am
	if am == 0 {
		goto a
	}
	i = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	an = Fn4676(m, b+68, b+144, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178]))) = an
	if an == 0 {
		goto a
	}
	G = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[180])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	ao = Fn4676(m, b+64, b+144, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[182]))) = ao
	if ao == 0 {
		goto a
	}
	p = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	ap = Fn4676(m, b+60, b+144, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187]))) = ap
	if ap == 0 {
		goto a
	}
	q = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	aq = Fn4676(m, b+56, b+144, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[196])))
	ar = Fn4676(m, b+52, b+144, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197]))) = ar
	if ar == 0 {
		goto a
	}
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
	as = Fn4676(m, b+48, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	at = Fn4676(m, b+44, b+144, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206]))) = at
	if at == 0 {
		goto a
	}
	J = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[208])))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	au = Fn4676(m, b+40, b+144, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dl
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	av = Fn4676(m, b+36, b+144, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	aw = Fn4676(m, b+32, b+144, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219]))) = aw
	if aw == 0 {
		goto a
	}
	o = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	ax = Fn4676(m, b+28, b+144, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[227])))
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
	ay = Fn4676(m, b+24, b+144, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[229]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	az = Fn4676(m, b+20, b+144, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233]))) = az
	if az == 0 {
		goto a
	}
	d = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	aA = Fn4676(m, b+16, b+144, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242]))) = aA
	if aA == 0 {
		goto a
	}
	K = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[244])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[245])))
	aB = Fn4676(m, b+12, b+144, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[246]))) = aB
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		L = 0
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	Q = 0
	if aD == Q {
		aG = Q
		goto c
	}
	L = Q
b:
	m.G0 = b + 192
	return L
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = aG
	goto b
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		L = S
		goto b
	}
	R = -1
	aF = aE + R
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		L = R
		goto b
	}
	aG = R
	goto c
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, V, cy, W, X, ay, Y, az, Z, aA, aa, aB, cz, cA, aC int32
	var cB, aD, cC, aE, u, cD, ab, cE, ac, cF, J, aF, ad, ae, aG, af int32
	var aH, ag, aI, cG, aJ, cH, aK, v, cI, aL, aM, cJ, cK, cL, o, aN int32
	var cM, cN, cO, cP, ah, cQ, w, aO, aP, cR, cS, cT, aQ, g, aR, cU int32
	var ai, cV, x, aS, aT, cW, cX, cY, aU, i, cZ, c0, aj, ak, aV, aW int32
	var aX, aY, y, aZ, p, a0, c, a1, a2, a3, a4, K, a5, c1, al, c2 int32
	var z, a6, a7, c3, c4, c5, a8, j, c6, c7, am, an, a9, ba, bb, bc int32
	var q, bd, A, be, h, bf, bg, bh, bi, ao, bj, c8, ap, c9, B, bk int32
	var bl, da, db, dc, bm, k, dd, de, aq, ar, bn, bo, bp, bq, br, C int32
	var bs, r, n, bt, bu, bv, bw, bx, df, as, dg, D, by, bz, dh, di int32
	var dj, bA, l, dk, dl, at, au, bB, bC, bD, bE, E, bF, bG, s, F int32
	var bH, bI, bJ, bK, dm, dn, av, aw, bL, bM, bN, bO, G, bP, bQ, t int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, d int32
	var e, f, b6, b7, b8, b9, ca, cb, cc, cd, ce, H, L, cf, cg, N int32
	var ch, ci, O, cj, ck, P, cl, cm, ax, Q, do, dp, dq, R, cn, co int32
	var S, cp, cq, T, cr, cs, U, ct, cu, cv, I int32
	var cw, dr, ds int64
	_, _, _ = cI, cL, dq
	cx = m.G0
	b = cx - 112
	m.G0 = b
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	V = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	dr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	if l3 == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto f
	}
	if W == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 71184
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	cI = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto Z
	}
	aL = v + 4536
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 3 {
		goto ab
	}
	aM = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	cJ = m.G13
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, v+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	cv = m.G1
	Fn4675(m, cv+71138, 340, cv+1805)
	a = m.M
	I = 0
e:
	m.G0 = b + 112
	return I
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 71184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, Q+104387, b+32)
	a = m.M
	goto f
b:
	aN = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[250])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[251])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ah, cQ)
	a = m.M
	if w == 0 {
		goto ad
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		g = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	g = w
z:
	aR = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[250])))
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[227])))
	cV = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ai, cV)
	a = m.M
	if x == 0 {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = m.G22
	if cZ == c0 {
		goto af
	}
	y = i
	aZ = b + 84
	p = 0
	a0 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	c = Fn4668(m, y, aZ, a0)
	a = m.M
	if p == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	K = 0
	if c == K {
		b4 = K
		goto C
	}
	a5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[250])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[227])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if z == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		j = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
	j = z
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = m.G22
	if c6 == c7 {
		goto ai
	}
	q = 0
	bd = b + 84
	A = j
	be = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	h = Fn4668(m, A, bd, be)
	a = m.M
	if q == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ao = 0
	if h != 0 {
		goto ak
	}
	d = ao
	e = c
	f = 0
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if e == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	ce = m.G1
	Fn4675(m, ce+71138, 352, ce+1805)
	a = m.M
	H = 0
al:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		I = H
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cl {
		I = H
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cm
	if cm != 0 {
		I = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = H
	goto e
u:
	switch l2 + -3 {
	case 0:
		ad = 0
		goto G
	case 1:
		goto am
	default:
		goto Y
	}
v:
	cz = m.G1
	cA = Fn4803(m, l3, l1+l2<<2, b+80, b+64, l2, W, cz+71184)
	a = m.M
	if cA < 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		u = aC
		goto an
	}
	cB = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aD {
		goto ao
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	u = aE
an:
	if 2 < uint32(l2) {
		o = u
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cD != 0 {
		goto ap
	}
	ax = l2
	goto j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto w
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto x
X:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto y
ap:
	ab = l2 + 1
	if ab == 3 {
		o = u
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+64+ab<<2)))
	if cE == 0 {
		ax = ab
		goto j
	}
	ac = l2 + 2
	if ac == 3 {
		o = u
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+64+ac<<2)))
	if cF == 0 {
		ax = ac
		goto j
	}
	o = u
	goto b
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	if ad != 0 {
		o = ad
		goto b
	}
	cG = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aJ {
		goto ax
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aJ + 1
ax:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	o = aK
	goto b
am:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	ad = J
	goto G
Z:
	aL = v + 5039
	goto aa
ab:
	aM = 3
	goto ac
ad:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto az
	}
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aP, cS)
	a = m.M
	if cT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aQ = Fn4680(m, ah)
	a = m.M
	if aQ == 0 {
		goto c
	}
	g = aQ
	goto z
C:
	b5 = 0
	d = b4
	e = b5
	f = b5
	goto a
H:
	b4 = 0
	goto C
ae:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aA
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, aT, cX)
	a = m.M
	if cY == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aU = Fn4680(m, ai)
	a = m.M
	if aU == 0 {
		goto H
	}
	i = aU
	goto A
af:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = aj
	aZ = b + 80
	p = ak
	a0 = 2
	goto ag
ah:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto J
	}
	c3 = m.G17
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a7, c4)
	a = m.M
	if c5 != 0 {
		goto aD
	}
	d = K
	e = c
	f = 0
	goto a
J:
	a8 = Fn4680(m, al)
	a = m.M
	if a8 != 0 {
		j = a8
		goto D
	}
	d = K
	e = c
	f = 0
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ai:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	q = an
	bd = b + 80
	A = am
	be = 2
	goto aj
ak:
	bj = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[250])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[227])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ap, c9)
	a = m.M
	if B == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		k = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bk + 1
	k = B
L:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = m.G22
	if dd == de {
		goto aH
	}
	br = b + 84
	C = k
	bs = -2147483647
	r = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	n = Fn4668(m, C, br, bs)
	a = m.M
	if r == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if n != 0 {
		goto aJ
	}
	d = 0
	e = c
	f = h
	goto a
aG:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aK
	}
	da = m.G17
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bl, db)
	a = m.M
	if dc == 0 {
		d = ao
		e = c
		f = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bm = Fn4680(m, ap)
	a = m.M
	if bm == 0 {
		d = ao
		e = c
		f = h
		goto a
	}
	k = bm
	goto L
aH:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo + 1
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	br = b + 80
	C = aq
	bs = 2
	r = ar
	goto aI
aJ:
	bx = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[250])))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[231])))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, df, as, dg)
	a = m.M
	if D == 0 {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		l = D
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	l = D
O:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = m.G22
	if dk == dl {
		goto aO
	}
	E = l
	bF = -2147483647
	bG = b + 84
	s = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	F = Fn4668(m, E, bG, bF)
	a = m.M
	if s == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if F == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G22
	if dm == dn {
		goto aQ
	}
	G = g
	bP = b + 80 | 4
	bQ = -2147483644
	t = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bR = Fn4668(m, G, bP, bQ)
	a = m.M
	if t == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if bR != 0 {
		H = bR
		goto al
	}
	goto c
aN:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aS
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bz, di)
	a = m.M
	if dj == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bA = Fn4680(m, as)
	a = m.M
	if bA == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	l = bA
	goto O
aO:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bC + 1
aU:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto V
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	E = at
	bF = 2
	bG = b + 80
	s = au
	goto aP
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bL {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto W
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	G = av
	bP = b + 80
	bQ = 5
	t = aw
	goto aR
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cK, b, h, aJ, am, an, aK, aL, cL, D, ao, aM, ap, aN, E int32
	var cM, aO, aP, cN, cO, cP, aQ, aR, aq, aS, ar, ae, O, x, aT, af int32
	var aU, cQ, aV, aW, P, cR, as, cS, aX, aY, aZ, a0, a1, c, cT, cU int32
	var y, cV, cW, ag, cX, cY, Q, a2, a3, a4, at, cZ, c0, c1, a5, c2 int32
	var c3, d, R, au, a6, a7, a8, a9, c4, av, c5, S, ba, bb, c6, c7 int32
	var c8, bc, s, c9, bd, da, be, db, dc, j, bf, bg, bh, dd, aw, de int32
	var T, bi, bj, df, dg, dh, bk, n, di, dj, ax, ay, bl, bm, bn, bo int32
	var t, o, bp, bq, az, dk, dl, z, br, ah, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, dm, aA, dn, U, bD, bE, do, dp, dq, bF, i int32
	var bG, dr, aB, ds, V, bH, bI, dt, du, dv, bJ, F, dw, dx, aC, aD int32
	var bK, bL, bM, bN, W, bO, G, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, H, A, b0, b1, b2, aE, b3, b4, p, dy, b5, b6, dz, aF int32
	var dA, X, b7, b8, dB, dC, dD, b9, q, ca, dE, aG, dF, Y, cb, cc int32
	var dG, dH, dI, cd, I, dJ, dK, aH, aI, ce, cf, cg, ch, Z, ci, J int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, K, L, N, cs, ct, u, v int32
	var k, ai, aj, l, cu, dL, dM, dN, cv, dO, dP, dQ, aa, dR, dS, dT int32
	var dU, r, ab, ac, cw, cx, e, f, g, cy, w, B, C, cz, cA, cB int32
	var cC, ak, cD, cE, cF, cG, cH, cI, cJ, ad int32
	_, _ = cP, cR
	al = 0
	cK = m.G0
	b = cK - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == al {
		ad = al
		goto d
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	if l3 == aJ {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am <= -1 {
		goto c
	}
	if am == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 44545
	cM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	if -1 < l2 {
		goto ac
	}
	aO = E + 5039
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto ae
	}
	aP = E + 21106
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, E+104387, b)
	a = m.M
c:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	cJ = m.G1
	Fn4889(m, cJ+44529, 1231, cJ+2245)
	a = m.M
	ad = 0
d:
	m.G0 = b + 48
	return ad
x:
	aT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[252])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[253])))
	if aU < 1 {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if cQ != 12 {
		goto y
	}
	aV = m.G1
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[253]))) = aW
	P = *(*int32)(unsafe.Add(a, uint32(aV+832628+aW<<2)+908))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	cR = m.Env.PyObject_Init(m, P, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	c = P
ag:
	cT = m.G5
	if x == cT {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cU == 0 {
		goto z
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	ag = 1266
	cX = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	Q = Fn4887(m, cY, b+36, -2147483647, y)
	a = m.M
	if Q == y {
		e = y
		f = c
		g = ag
		goto a
	}
	Fn4949(m, Q)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		e = y
		f = c
		g = ag
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3
	if a3 != 0 {
		e = y
		f = c
		g = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = y
	f = c
	g = ag
a:
	cy = m.G1
	Fn4889(m, cy+44529, g, cy+2245)
	a = m.M
	w = e
	B = f
	C = 0
e:
	if w == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		ad = C
		goto d
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		ad = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ad = C
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	x = O
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ar + 1
	O = ae
	goto f
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741824 <= aS {
		O = aq
		goto f
	}
	ar = aS
	ae = aq
	goto k
ai:
	if D == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
u:
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ah
	default:
		goto ab
	}
v:
	aL = 0
	cL = Fn4940(m, l3, l1+l2<<2, b+32, h, b+28, aL, am, 1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cL < aL {
		goto ai
	}
	if D != 0 {
		x = D
		goto x
	}
	ao = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aM < 1073741824 {
		ar = aM
		ae = ao
		goto k
	}
	O = ao
	goto f
aa:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	goto v
aj:
	ap = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aN < 1073741824 {
		ar = aN
		ae = ap
		goto k
	}
	O = ap
	goto f
ac:
	aO = E + 4536
	goto ad
ae:
	aP = E + 104795
	goto af
y:
	as = 0
	cS = *(*int32)(unsafe.Add(a, uint32(af)+152))
	aX = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, af, as)
	a = m.M
	if aX != 0 {
		c = aX
		goto ag
	}
	aY = 1231
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		e = as
		f = aZ
		g = aY
		goto a
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	e = as
	f = a1
	g = aY
	goto a
z:
	a4 = 1268
	at = 0
	cZ = m.Env.PyDict_Size(m, h)
	a = m.M
	switch cZ + 1 {
	case 0:
		e = at
		f = c
		g = a4
		goto a
	default:
		p = at
	case 2:
		goto al
	}
l:
	dy = m.G5
	if x == dy {
		goto am
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		k = p
		ai = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b5 + 1
	k = p
	ai = x
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = 1278
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		e = k
		f = c
		g = aj
		goto a
	}
	cu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[258])))
	dM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[259])))
	dN = m.Env.PyDict_SetItem(m, l, dL, dM)
	a = m.M
	if dN < 0 {
		goto n
	}
	cv = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[260])))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[259])))
	dQ = m.Env.PyDict_SetItem(m, l, dO, dP)
	a = m.M
	if dQ < 0 {
		goto n
	}
	aa = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[261])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[262])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[254])))
	dU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[263])))
	r = Fn4888(m, aa+712248, dR, c, dS, dT, dU)
	a = m.M
	if r == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	if ab == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= ac {
		w = k
		B = c
		C = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	if ac == 1073741823 {
		w = k
		B = c
		C = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		w = k
		B = c
		C = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = k
	B = c
	C = r
	goto e
b:
	e = u
	f = c
	g = v
	goto a
g:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		u = L
		v = N
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		u = L
		v = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = L
	v = N
	goto b
al:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[264])))
	a5 = m.Env.PyDict_GetItemWithError(m, h, c1)
	a = m.M
	if a5 != 0 {
		d = a5
		goto an
	}
	c2 = m.G5
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		e = at
		f = c
		g = a4
		goto a
	}
	d = c2
an:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto ao
	}
	au = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if R != 1073741823 {
		goto ap
	}
ao:
	a6 = m.G5
	if d == a6 {
		p = a6
		goto l
	}
B:
	a9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[254])))
	av = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[265])))
	c5 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, c4, av, c5)
	a = m.M
	if S == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		s = S
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	s = S
C:
	c9 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[266])))
	da = *(*int32)(unsafe.Add(a, uint32(s)+4))
	be = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if be == 0 {
		goto ar
	}
	db = m.T0[be].(func(*base.Module, int32, int32) int32)(m, s, bd)
	a = m.M
	j = db
as:
	if j != 0 {
		goto at
	}
	H = 0
	A = s
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	b2 = 1269
	if H == 0 {
		u = d
		v = b2
		goto b
	}
	K = H
	L = d
	N = b2
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 2
	if 1073741821 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a7 = m.G5
	if d != a7 {
		goto B
	}
	p = a7
	goto l
E:
	a8 = m.G5
	if d == a8 {
		p = a8
		goto l
	}
	goto B
p:
	u = d
	v = 1269
	goto b
aq:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto au
	}
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bc = Fn4891(m, av)
	a = m.M
	if bc == 0 {
		goto p
	}
	s = bc
	goto C
ar:
	dc = m.Env.PyObject_GetAttr(m, s, bd)
	a = m.M
	j = dc
	goto as
q:
	u = d
	v = 1274
	goto b
F:
	aE = 1274
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		u = d
		v = aE
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		u = d
		v = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = d
	v = aE
	goto b
at:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	bh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[254])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[267])))
	de = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aw, de)
	a = m.M
	if T == 0 {
		goto av
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		n = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
	n = T
H:
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dj = m.G22
	if di == dj {
		goto aw
	}
	t = j
	o = 0
	bp = b + 32 | 4
	bq = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	az = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[270])))
	if z == 0 {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
az:
	ah = m.Env.PyObject_Vectorcall(m, t, bp, bq, z)
	a = m.M
	if o == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if ah == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	bC = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[254])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[255])))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aA, dn)
	a = m.M
	if U == 0 {
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		i = U
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bD + 1
	i = U
M:
	bG = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[254])))
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[256])))
	ds = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aB, ds)
	a = m.M
	if V == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		F = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bH + 1
	F = V
N:
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dx = m.G22
	if dw == dx {
		goto aC
	}
	W = i
	bO = b + 36
	G = 0
	bP = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	bQ = 0
	bR = Fn4887(m, W, bO, bP, bQ)
	a = m.M
	if G == bQ {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	if bR == 0 {
		goto q
	}
	k = d
	ai = bR
	goto m
av:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto Q
	}
	df = m.G17
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bj, dg)
	a = m.M
	if dh != 0 {
		goto aE
	}
	K = j
	L = d
	N = 1271
	goto g
Q:
	bk = Fn4891(m, aw)
	a = m.M
	if bk != 0 {
		n = bk
		goto H
	}
	K = j
	L = d
	N = 1271
	goto g
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl + 1
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = ax
	o = ay
	bp = b + 32
	bq = 2
	goto ax
ay:
	if o == 0 {
		H = t
		A = n
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		H = t
		A = n
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		H = t
		A = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = t
	A = n
	goto h
aA:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aH
	}
	do = m.G17
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bE, dp)
	a = m.M
	if dq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bF = Fn4891(m, aA)
	a = m.M
	if bF == 0 {
		goto q
	}
	i = bF
	goto M
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aI
	}
	dt = m.G17
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bI, du)
	a = m.M
	if dv == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bJ = Fn4891(m, aB)
	a = m.M
	if bJ == 0 {
		goto F
	}
	F = bJ
	goto N
aC:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bK + 1
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL + 1
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	W = aC
	bO = b + 32
	G = aD
	bP = 3
	goto aD
am:
	b6 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[254])))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[255])))
	dA = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aF, dA)
	a = m.M
	if X == 0 {
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		q = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b7 + 1
	q = X
T:
	ca = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[254])))
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[256])))
	dF = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aG, dF)
	a = m.M
	if Y == 0 {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		I = Y
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
	I = Y
U:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dK = m.G22
	if dJ == dK {
		goto aN
	}
	Z = q
	ci = b + 36
	J = 0
	cj = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	ck = 0
	cl = Fn4887(m, Z, ci, cj, ck)
	a = m.M
	if J == ck {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if cl != 0 {
		k = p
		ai = cl
		goto m
	}
	e = p
	f = c
	g = 1276
	goto a
aL:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto X
	}
	dB = m.G17
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, b8, dC)
	a = m.M
	if dD != 0 {
		goto aP
	}
	e = p
	f = c
	g = 1276
	goto a
X:
	b9 = Fn4891(m, aF)
	a = m.M
	if b9 != 0 {
		q = b9
		goto T
	}
	e = p
	f = c
	g = 1276
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Y:
	K = q
	L = p
	N = 1276
	goto g
aM:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aQ
	}
	dG = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, cc, dH)
	a = m.M
	if dI == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cd = Fn4891(m, aG)
	a = m.M
	if cd == 0 {
		goto Y
	}
	I = cd
	goto U
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ce {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ce + 1
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	Z = aH
	ci = b + 32
	J = aI
	cj = 3
	goto aO
n:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		e = k
		f = c
		g = aj
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		e = k
		f = c
		g = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = k
	f = c
	g = aj
	goto a
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c8, b, c9, aC, aD, a3, da, db, y, aj, dc, dd, de, ak, a4 int32
	var d, a5, z, aE, al, df, dg, dh, a6, a7, a8, di, a9, dj, ba, dk int32
	var dl, c, R, dm, bb, dn, do, dp, dq, bc, dr, ds, bd, dt, be, bf int32
	var bg, bh, A, bi, bj, du, dv, aF, aG, bk, bl, dw, am, an, S, aH int32
	var aI, bm, bn, bo, bp, aJ, t, bq, br, bs, bt, u, h, e, i, aK int32
	var dx, v, bu, bv, bw, dy, dz, bx, by, bz, aL, dA, bA, aM, ao, f int32
	var s, B, w, dB, dC, bB, dD, aN, bC, aO, bD, bE, aP, aQ, bF, bG int32
	var dE, dF, dG, bH, bI, T, bJ, bK, bL, bM, dH, aR, dI, U, bN, bO int32
	var dJ, dK, dL, bP, j, dM, bQ, dN, bR, dO, dP, k, ap, bS, dQ, C int32
	var bT, dR, dS, V, bU, bV, bW, bX, bY, bZ, dT, dU, aS, aT, b0, b1 int32
	var b2, b3, J, W, b4, b5, aq, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, dV, cg, ch, dW, dX, x, dY, ci, dZ, cj, d0, d1, q, ck, cl int32
	var d2, cm, d3, cn, d4, d5, D, d6, co, d7, cp, d8, d9, K, ea, eb int32
	var L, X, cq, cr, aU, aV, cs, ct, E, ar, as, at, cu, ec, cv, cw int32
	var cx, cy, cz, cA, cB, Y, Z, aa, ab, ac, ad, cC, cD, cE, N, O int32
	var P, Q, aW, aX, aY, aZ, a0, au, av, aw, ax, ay, az, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, l, r, n, o, p, g, aA, cO, cP, cQ int32
	var cR, cS, a1, cT, cU, cV, F, G, H, I, cW, ae, af, ag, ah, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, aB, c5, c6, c7, ai int32
	var ed int64
	_, _, _ = de, dh, dp
	a2 = 0
	c8 = m.G0
	b = c8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	c9 = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == a2 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto c
	}
	if aC == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 43679
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 104795
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+104387, b+16)
	a = m.M
c:
	c7 = m.G1
	Fn5516(m, c7+43639, 2695, c7+2659)
	a = m.M
	ai = 0
e:
	m.G0 = b + 112
	return ai
x:
	if z == 0 {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cX {
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	if cY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if af == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	if ae == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	if ah == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		ai = ag
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c5 {
		ai = ag
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c6
	if c6 != 0 {
		ai = ag
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ai = ag
	goto e
a:
	cW = m.G1
	Fn5516(m, cW+43639, H, cW+2659)
	a = m.M
	ae = F
	af = G
	ag = a5
	ah = I
	goto x
Y:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	di = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[272])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if ba == a8 {
		goto Z
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	c = dk
aa:
	if c != 0 {
		goto ab
	}
	R = 0
	l = R
	r = R
	n = R
	o = 2697
	p = R
	g = R
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto m
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if g == 0 {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	a1 = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		cU = a1
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	cU = cT
ac:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = l
	G = n
	H = o
	I = p
	goto a
ad:
	if y == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto Y
	}
	aE = 0
	F = aE
	G = aE
	H = 2696
	I = aE
	goto a
v:
	if l2 != 1 {
		goto X
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	d = ak
	goto n
w:
	da = m.G1
	db = Fn5653(m, l3, l1+l2<<2, b+80, b+76, l2, aC, da+43679)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if db < 0 {
		goto ad
	}
	if l2 != 0 {
		d = y
		goto n
	}
	if y != 0 {
		d = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 43679
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 104795
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, aj+104387, b+48)
	a = m.M
	goto c
W:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto w
Z:
	dl = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	c = dl
	goto aa
ab:
	dm = m.G5
	if c != dm {
		goto ag
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 17717
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bb+104551, b)
	a = m.M
	dq = m.G5
	bn = 0
	bo = 2697
	bp = dq
ah:
	aJ = 0
	Y = aJ
	Z = bn
	aa = aJ
	ab = bo
	ac = aJ
	ad = bp
y:
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cC <= 1073741823 {
		goto ai
	}
	l = Y
	r = Z
	n = aa
	o = ab
	p = ac
	g = 0
	goto b
z:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	l = cH
	r = cI
	n = cJ
	o = cK
	p = cL
	g = cM
	goto b
A:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		l = au
		r = av
		n = aw
		o = ax
		p = ay
		g = az
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		l = au
		r = av
		n = aw
		o = ax
		p = ay
		g = az
		goto b
	}
	cH = au
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = t
	goto z
o:
	au = aW
	av = aX
	aw = v
	ax = aY
	ay = aZ
	az = a0
	goto A
B:
	aW = h
	aX = 0
	aY = 2698
	aZ = i
	a0 = u
	goto o
d:
	aW = T
	aX = N
	aY = O
	aZ = P
	a0 = Q
	goto o
C:
	N = 0
	O = 2699
	P = f
	Q = u
	goto d
D:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	u = 0
	h = u
	e = u
	i = u
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	dx = Fn5673(m, t, bq, b+108, aK, b+104, br)
	a = m.M
	switch dx + 1 {
	case 0:
		au = h
		av = aK
		aw = e
		ax = 2697
		ay = i
		az = u
		goto A
	case 1:
		goto aj
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = m.G37
	if bw == dy {
		goto ak
	}
	dz = m.G32
	if bw != dz {
		goto al
	}
ak:
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		aM = bx
		ao = bx
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	bz = 0
	aM = bz
	ao = bz
F:
	f = i
	s = h
	B = aM
am:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != 0 {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dC = m.G37
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dB != dC {
		goto ao
	}
	if bB <= B {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dD+B<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bC < 1073741824 {
		bE = bC
		aP = aN
		goto G
	}
	aQ = aN
H:
	T = aQ
	bJ = B + 1
ap:
	if s == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bM = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[273])))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[274])))
	dI = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aR, dI)
	a = m.M
	if U == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		j = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	j = U
I:
	dM = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[275])))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bR == 0 {
		goto ar
	}
	dO = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	k = dO
as:
	ap = 2699
	if k == 0 {
		N = j
		O = ap
		P = f
		Q = u
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	dQ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[276])))
	if C != 0 {
		goto au
	}
	N = j
	O = ap
	P = f
	Q = k
	goto d
J:
	t = A
	bq = 0
	br = bh
	goto D
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = m.G10
	ds = m.G1
	if bc == dr {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[277])))
	dt = m.G38
	if bc != dt {
		goto aw
	}
av:
	be = m.Env.PyDict_Size(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf <= 1073741823 {
		goto ax
	}
	S = c
	aH = be
	aI = 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if S != 0 {
		t = S
		bq = aH
		br = aI
		goto D
	}
	bm = 0
ay:
	bn = bm
	bo = 2697
	bp = c
	goto ah
aw:
	if bd == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bh = 0
	A = m.Env.PyObject_VectorcallMethod(m, bd, b+80, int32(-2147483647), bh)
	a = m.M
	if A != 0 {
		goto aA
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bm = bi
	goto ay
ax:
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + bg
	S = c
	aH = be
	aI = bg
	goto K
g:
	S = am
	aH = an
	aI = 0
	goto K
az:
	dw = m.Env.PyObject_GetIter(m, c)
	a = m.M
	am = dw
	an = 0
	goto g
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	du = m.G32
	if bj == du {
		goto J
	}
	dv = m.G37
	if bj == dv {
		goto J
	}
	aF = m.Env.PyObject_GetIter(m, A)
	a = m.M
	aG = 0
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		am = aF
		an = aG
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		am = aF
		an = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	am = aF
	an = aG
	goto g
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[278])))
	x = Fn5503(m, dX)
	a = m.M
	if x != 0 {
		goto aB
	}
	F = h
	G = e
	H = 2702
	I = i
	goto a
aC:
	N = cf
	O = 2700
	P = aq
	Q = 0
	goto d
al:
	aL = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	if aL == 0 {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if bA == 0 {
		goto B
	}
	aM = -1
	ao = bA
	goto F
f:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		h = s
		e = v
		i = f
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		h = s
		e = v
		i = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = s
	e = v
	i = f
	goto p
an:
	bF = m.T0[ao].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bF != 0 {
		T = bF
		bJ = B
		goto ap
	}
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto f
	}
	dE = m.G27
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = Fn5540(m, bG, dF)
	a = m.M
	if dG != 0 {
		goto aD
	}
	aW = s
	aX = 0
	aY = 2698
	aZ = f
	a0 = u
	goto o
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bE + 1
	aQ = aP
	goto H
ao:
	if bB <= B {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w+B<<2+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		aQ = aO
		goto H
	}
	bE = bD
	aP = aO
	goto G
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aq:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aE
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bO, dK)
	a = m.M
	if dL == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bP = Fn5519(m, aR)
	a = m.M
	if bP == 0 {
		goto C
	}
	j = bP
	goto I
ar:
	dP = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	k = dP
	goto as
au:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bT + 1
aF:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[279])))
	V = m.Env.PyObject_VectorcallMethod(m, dS, b+80, int32(-2147483647), C)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	if V == 0 {
		N = j
		O = ap
		P = f
		Q = 0
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = m.G22
	if dT == dU {
		goto aG
	}
	J = 0
	W = j
	b4 = -2147483647
	b5 = b + 84
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	aq = Fn5509(m, W, b5, b4)
	a = m.M
	if J == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	if aq != 0 {
		goto aI
	}
	cc = 0
	N = cc
	O = ap
	P = f
	Q = cc
	goto d
aG:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b0 + 1
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b1 + 1
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	J = aT
	W = aS
	b4 = 2
	b5 = b + 80
	goto aH
aI:
	if f == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cf = 0
	dV = m.Env.PyDict_SetItem(m, z, T, aq)
	a = m.M
	if cf <= dV {
		f = aq
		s = T
		B = bJ
		goto am
	}
	goto aC
aB:
	dY = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[280])))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if cj == 0 {
		goto aL
	}
	d0 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, x, ci)
	a = m.M
	q = d0
aM:
	if q != 0 {
		goto aN
	}
	Y = h
	Z = 0
	aa = e
	ab = 2702
	ac = i
	ad = x
	goto y
aL:
	d1 = m.Env.PyObject_GetAttr(m, x, ci)
	a = m.M
	q = d1
	goto aM
aN:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	d2 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[272])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cn == 0 {
		goto aO
	}
	d4 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	D = d4
aP:
	if D != 0 {
		goto aQ
	}
	l = h
	r = q
	n = e
	o = 2703
	p = i
	g = 0
	goto b
aO:
	d5 = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	D = d5
	goto aP
aQ:
	d6 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[281])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cp == 0 {
		goto aR
	}
	d8 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, d, co)
	a = m.M
	K = d8
aS:
	if K != 0 {
		goto aT
	}
	Y = h
	Z = q
	aa = e
	ab = 2703
	ac = i
	ad = D
	goto y
aR:
	d9 = m.Env.PyObject_GetAttr(m, d, co)
	a = m.M
	K = d9
	goto aS
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eb = m.G22
	if ea == eb {
		goto aU
	}
	E = q
	ar = 0
	as = -2147483645
	at = b + 80 | 4
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	cu = Fn5509(m, E, at, as)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5484(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto T
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto U
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if cu == 0 {
		goto aV
	}
	ae = h
	af = e
	ag = cu
	ah = i
	goto x
aU:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cq + 1
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
aX:
	aU = 4
	aV = b + 80
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		E = X
		ar = L
		as = aU
		at = aV
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		E = X
		ar = L
		as = aU
		at = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = X
	ar = L
	as = aU
	at = aV
	goto u
aV:
	cB = 0
	l = h
	r = cB
	n = e
	o = 2702
	p = i
	g = cB
	goto b
ai:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	cE = 0
	if cD != 0 {
		l = Y
		r = Z
		n = aa
		o = ab
		p = ac
		g = cE
		goto b
	}
	cH = Y
	cI = Z
	cJ = aa
	cK = ab
	cL = ac
	cM = cE
	cN = ad
	goto z
}
func Fn6619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cb, b, aD, H, aE, Y, aF, Z, aG, aa, aH, cc, cd, ab, aI int32
	var ac, aJ, ad, aK, I, ce, cf, cg, ch, ci, aL, aM, ae, af, cj, ag int32
	var ah, r, s, ck, cl, cm, cn, aN, n, d, c, y, co, aO, cp, cq int32
	var ai, cr, aP, i, cs, ct, cu, cv, cw, J, aQ, aR, cx, aS, cy, K int32
	var aj, aT, aU, aV, aW, z, aX, ak, al, am, cz, cA, an, aY, cB, ao int32
	var cC, aZ, j, cD, cE, cF, cG, cH, L, a0, a1, cI, cJ, cK, cL, cM int32
	var a2, cN, ap, cO, cP, cQ, a3, cR, cS, cT, cU, a4, cV, cW, cX, cY int32
	var k, cZ, c0, c1, c2, c3, N, a5, a6, aq, ar, o, c4, c5, a7, as int32
	var a8, c6, at, c7, A, a9, c8, ba, c9, da, bb, db, dc, dd, bc, e int32
	var au, de, bd, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, O, g int32
	var av, dq, be, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, P, bf int32
	var bg, l, aw, dC, dD, dE, bh, dF, dG, bi, bj, bk, bl, bm, t, bn int32
	var bo, bp, bq, dH, dI, ax, ay, br, bs, bt, bu, bv, u, bw, h, bx int32
	var dJ, p, by, B, bz, bA, bB, bC, bD, bE, bF, bG, az, bH, bI, bJ int32
	var bK, bL, bM, v, w, C, x, bN, bO, bP, bQ, bR, bS, aA, bT, bU int32
	var bV, f, bW, aB, bX, Q, R, bY, bZ, q, S, b0, b1, T, b2, b3 int32
	var D, U, dK, dL, dM, V, b4, b5, W, b6, b7, X, b8, b9, ca, E int32
	var dN, dO int64
	var dP, dQ, F, G float64
	_, _ = cg, dM
	aC = 0
	cb = m.G0
	b = cb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	if l3 == aC {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto w
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 49408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21106
	ce = m.G13
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, I+104387, b)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	ca = m.G1
	Fn6406(m, ca+49393, 2236, ca+1553)
	a = m.M
	E = 0
i:
	m.G0 = b + 112
	return E
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto h
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 49408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 21106
	dK = m.G13
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, U+104387, b+32)
	a = m.M
	goto g
U:
	D = s + 2
	goto f
V:
	D = s + 3
	goto f
W:
	D = l2 + af
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G23
	if y != co {
		goto X
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G23
	if aO != cp {
		goto Y
	}
	dP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(dP, dQ) != 0 {
		goto a
	}
b:
	c8 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ba {
		goto Z
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba + 1
Z:
	da = m.G5
	Q = c
	R = da
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		q = R
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		q = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		E = q
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		E = q
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		E = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = q
	goto i
z:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		ah = l2
		goto ab
	}
	ae = b + 56 + l2<<2
	af = 0
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cj == 0 {
		goto W
	}
	ag = af + 1
	if aM^ag != 3 {
		ae = ae + 4
		af = ag
		goto ac
	}
	ah = l2 + ag
ab:
	if uint32(l2) < 3 {
		goto j
	}
	r = b + 56 + ah<<2
	s = ah
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if ck == 0 {
		D = s
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cl != 0 {
		goto ae
	}
	D = s + 1
	goto f
R:
	ch = m.G1
	ci = Fn6510(m, l3, aE, b+80, b+56, l2, H, ch+49408)
	a = m.M
	if ci < 0 {
		goto g
	}
	goto z
w:
	if l2 != 3 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto j
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cc = m.G1
	cd = Fn6510(m, l3, aE, b+80, b+56, l2, H, cc+49408)
	a = m.M
	if cd < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto z
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto x
S:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto y
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cm == 0 {
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cn == 0 {
		goto V
	}
	aN = s + 4
	if aN != 3 {
		r = r + 16
		s = aN
		goto ad
	}
	goto j
c:
	bW = m.G1
	Fn6406(m, bW+49393, f, bW+1553)
	a = m.M
	aB = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == aB {
		q = aB
		goto m
	}
	Q = bX
	R = aB
	goto aa
o:
	f = 2238
	goto c
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = m.G25
	if au != de {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		g = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bd + 1
	g = n
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = m.G25
	if av != dq {
		goto am
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		l = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	l = c
B:
	aw = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	dF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bj = 25
	bk = 31
	bl = 2
	bm = 7
	t = Fn6531(m, b+80, 5, dF+dG+22, bi<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bi)>>(uint(bl)%32))&bm|(bh<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bh)>>(uint(bl)%32))&bm))
	a = m.M
	if t != 0 {
		goto an
	}
	v = l
	w = g
	C = e
	x = 0
C:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if w == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	aA = 2238
	if x == 0 {
		f = aA
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		f = aA
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		f = aA
		goto c
	}
	bV = x
ao:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto o
ap:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aq
	}
	db = m.G17
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bb, dc)
	a = m.M
	if dd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bc = Fn6409(m, at)
	a = m.M
	if bc == 0 {
		goto o
	}
	e = bc
	goto p
a:
	a8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[287])))
	at = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[288])))
	c7 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c6, at, c7)
	a = m.M
	if A == 0 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		e = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	e = A
	goto p
s:
	if as == 0 {
		goto b
	}
	goto a
E:
	if a7 != 0 {
		goto a
	}
	goto b
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = c4 - c5
	goto s
d:
	if 0 <= o {
		a7 = o
		goto E
	}
	f = 2237
	goto c
t:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	o = ar
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if k != 0 {
		goto as
	}
	f = 2237
	goto c
X:
	cx = m.G24
	if y != cx {
		goto at
	}
	if c == d {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G24
	if aS != cy {
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aj {
		goto av
	}
	z = int32(uint32(K) >> 3)
aw:
	if z == 0 {
		goto b
	}
	if z == 1 {
		goto ar
	}
	aX = z<<2 + 8
	ak = d + aX
	al = z
	am = c + aX
ax:
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = cz - cA
	if uint32(al) < 2 {
		as = an
		goto s
	}
	aY = -4
	if an == 0 {
		ak = ak + aY
		al = al + -1
		am = am + aY
		goto ax
	}
	as = an
	goto s
Y:
	cq = m.G24
	if aO != cq {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ai) {
		goto ay
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(F, base.F64_convert_i32_s(cr*(1-ai&3))) != 0 {
		goto a
	}
	goto b
ay:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto a
	}
	aP = ai & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto az
	}
	if 1 < uint32(aP) {
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aA:
	i = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if i != 0 {
		goto aB
	}
	f = 2237
	goto c
az:
	if aP == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aA
aB:
	cs = m.G12
	if i == cs {
		goto F
	}
	ct = m.G11
	if i == ct {
		goto F
	}
	cu = m.G5
	if i != cu {
		goto aC
	}
F:
	cv = m.G12
	J = base.B2i32(i == cv)
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		o = J
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR == 0 {
		aq = i
		ar = J
		goto t
	}
	o = J
	goto d
aC:
	cw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = cw
	goto aD
at:
	cI = m.G25
	if y != cI {
		goto aE
	}
	if c == d {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G25
	if cJ != cK {
		goto e
	}
	cL = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if cL == 0 {
		goto a
	}
	goto b
au:
	cB = m.G23
	if aS != cB {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ao) {
		goto aF
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(G, base.F64_convert_i32_s(cC*(1-ao&3))) != 0 {
		goto b
	}
	goto a
av:
	aT = 3
	aU = K & aT
	if aU != aj&aT {
		goto a
	}
	aV = 3
	aW = int32(uint32(K) >> (uint(aV) % 32))
	if base.B2i32(aW-int32(uint32(aj)>>(uint(aV)%32)) != 0)&base.B2i32(aU != 1) != 0 {
		goto a
	}
	z = aW
	goto aw
aF:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		goto a
	}
	aZ = ao & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aG
	}
	if 1 < uint32(aZ) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto a
	}
aH:
	j = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if j != 0 {
		goto aI
	}
	f = 2237
	goto c
aG:
	if aZ == 0 {
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aH
aI:
	cD = m.G12
	if j == cD {
		goto G
	}
	cE = m.G11
	if j == cE {
		goto G
	}
	cF = m.G5
	if j != cF {
		goto aJ
	}
G:
	cG = m.G12
	L = base.B2i32(j == cG)
aK:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		o = L
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 == 0 {
		aq = j
		ar = L
		goto t
	}
	o = L
	goto d
aJ:
	cH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	L = cH
	goto aK
aE:
	cM = m.G39
	if y != cM {
		goto aL
	}
	if c == d {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G39
	if a2 != cN {
		goto aM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != cO {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cP != cQ {
		goto a
	}
	if ap == 1 {
		goto b
	}
	a3 = 16
	cR = m.Env.Memcmp(m, c+a3, d+a3, ap)
	a = m.M
	if cR != 0 {
		goto a
	}
	goto b
aL:
	cU = m.G40
	if y != cU {
		goto e
	}
	if c == d {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = m.G40
	if a4 != cV {
		goto aN
	}
	cW = Fn6621(m, c, d)
	a = m.M
	if cW != 0 {
		goto a
	}
	goto b
aM:
	cS = m.G40
	if a2 != cS {
		goto e
	}
	cT = Fn6620(m, c, d)
	a = m.M
	if cT != 0 {
		goto a
	}
	goto b
aN:
	cX = m.G39
	if a4 != cX {
		goto e
	}
	cY = Fn6622(m, c, d)
	a = m.M
	a7 = cY
	goto E
as:
	cZ = m.G12
	if k == cZ {
		goto H
	}
	c0 = m.G11
	if k == c0 {
		goto H
	}
	c1 = m.G5
	if k != c1 {
		goto aO
	}
H:
	c2 = m.G12
	N = base.B2i32(k == c2)
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		o = N
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		o = N
		goto d
	}
	aq = k
	ar = N
	goto t
aO:
	c3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	N = c3
	goto aP
I:
	bg = 0
	v = bg
	w = bf
	C = e
	x = bg
	goto C
al:
	df = m.G24
	if au != df {
		goto aQ
	}
	dg = m.G24
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	O = di
J:
	if O != 0 {
		g = O
		goto A
	}
	bf = 0
	goto I
aQ:
	dj = m.G23
	if au == dj {
		dk = m.G23
		dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
		dm = m.T0[dl].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		O = dm
		goto J
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[289])))
	dp = m.Env.PyObject_Format(m, n, do)
	a = m.M
	O = dp
	goto J
am:
	dr = m.G24
	if av != dr {
		goto aR
	}
	ds = m.G24
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = du
K:
	if P != 0 {
		l = P
		goto B
	}
	bf = g
	goto I
aR:
	dv = m.G23
	if av == dv {
		dw = m.G23
		dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
		dy = m.T0[dx].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = dy
		goto K
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[289])))
	dB = m.Env.PyObject_Format(m, c, dA)
	a = m.M
	P = dB
	goto K
an:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dI = m.G22
	if dH == dI {
		goto aS
	}
	bv = b + 72
	u = e
	bw = -2147483647
	h = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	p = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[291])))
	if p == 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = by + 1
aV:
	B = m.Env.PyObject_Vectorcall(m, u, bv, bw, p)
	a = m.M
	if h == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	az = 2238
	if B == 0 {
		f = az
		goto c
	}
	bH = 0
	Fn6447(m, B, bH, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		f = az
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ == 0 {
		bV = B
		goto ao
	}
	f = az
	goto c
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < br {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = br + 1
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bv = b + 68
	u = ax
	bw = 2
	h = ay
	goto aT
aU:
	bK = 0
	if h == bK {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	v = 0
	w = bK
	C = u
	x = t
	goto C
}
func Fn7208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, W, cz, J, ay, X, az, Y, aA, Z, aB, aa, aC, cA, cB int32
	var ab, aD, ac, aE, ad, aF, ae, aG, K, cC, cD, cE, cF, cG, aH, aI int32
	var af, aJ, ag, cH, aK, aL, ah, o, p, cI, cJ, cK, cL, aM, aN, aO int32
	var cM, cN, cO, cP, cQ, ai, cR, v, aP, aQ, cS, cT, cU, aR, g, aS int32
	var cV, aj, cW, w, aT, aU, cX, cY, cZ, aV, i, c0, c1, ak, al, aW int32
	var aX, aY, aZ, x, q, a0, a1, c, a2, a3, a4, a5, L, a6, c2, am int32
	var c3, y, a7, a8, c4, c5, c6, a9, j, c7, c8, an, ao, ba, bb, bc int32
	var bd, r, be, z, bf, h, bg, bh, bi, bj, ap, bk, c9, aq, da, A int32
	var bl, bm, db, dc, dd, bn, k, de, df, ar, as, bo, bp, bq, br, bs int32
	var B, s, bt, n, bu, bv, bw, bx, by, dg, at, dh, C, bz, bA, di int32
	var dj, dk, bB, l, dl, dm, au, av, bC, bD, bE, bF, D, t, bG, bH int32
	var E, bI, bJ, bK, bL, dn, do, aw, ax, bM, bN, bO, bP, F, bQ, u int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var d, e, f, b7, b8, b9, ca, cb, cc, cd, ce, cf, G, N, cg, ch int32
	var O, ci, cj, P, ck, cl, Q, cm, cn, H, R, dp, dq, dr, S, co int32
	var cp, T, cq, cr, U, cs, ct, V, cu, cv, cw, I int32
	var cx, ds, dt int64
	_, _ = cE, dr
	cy = m.G0
	b = cy - 112
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	ds = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto u
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 71184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21106
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, K+104387, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cw = m.G1
	Fn7028(m, cw+71166, 280, cw+1830)
	a = m.M
	I = 0
f:
	m.G0 = b + 112
	return I
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 71184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21106
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, R+104387, b+32)
	a = m.M
	goto d
Z:
	H = p + 2
	goto c
aa:
	H = p + 3
	goto c
g:
	aO = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[295])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[296])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if v == 0 {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	g = v
y:
	aS = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[295])))
	aj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[297])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cV, aj, cW)
	a = m.M
	if w == 0 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		i = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	i = w
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G22
	if c0 == c1 {
		goto ad
	}
	x = i
	q = 0
	a0 = b + 84
	a1 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	c = Fn7021(m, x, a0, a1)
	a = m.M
	if q == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	L = 0
	if c == L {
		b5 = L
		goto B
	}
	a6 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[295])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[297])))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c2, am, c3)
	a = m.M
	if y == 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		j = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
	j = y
C:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G22
	if c7 == c8 {
		goto ag
	}
	r = 0
	be = b + 84
	z = j
	bf = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = Fn7021(m, z, be, bf)
	a = m.M
	if r == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	ap = 0
	if h != 0 {
		goto ai
	}
	d = ap
	e = 0
	f = c
a:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if f == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	cf = m.G1
	Fn7028(m, cf+71166, 281, cf+1830)
	a = m.M
	G = 0
aj:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		I = G
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		I = G
		goto f
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cn
	if cn != 0 {
		I = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = G
	goto f
F:
	aH = 0
	aI = (aH - l2) & 3
	if aI == aH {
		ah = l2
		goto ak
	}
	af = b + 64 + l2<<2
	aJ = aI
	ag = l2
al:
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if cH == 0 {
		H = ag
		goto c
	}
	aK = ag + 1
	aL = aJ + -1
	if aL != 0 {
		af = af + 4
		aJ = aL
		ag = aK
		goto al
	}
	ah = aK
ak:
	if uint32(l2+-1) < 3 {
		goto g
	}
	o = b + 64 + ah<<2
	p = ah
am:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI == 0 {
		H = p
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cJ != 0 {
		goto an
	}
	H = p + 1
	goto c
W:
	cF = m.G1
	cG = Fn7161(m, l3, ay, b+80, b+64, l2, J, cF+71184)
	a = m.M
	if cG < 0 {
		goto d
	}
	goto F
u:
	if l2 != 4 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cA = m.G1
	cB = Fn7161(m, l3, ay, b+80, b+64, l2, J, cA+71184)
	a = m.M
	if cB < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto F
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto w
X:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto x
an:
	cK = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cK == 0 {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cL == 0 {
		goto aa
	}
	aM = 4
	aN = p + aM
	if aN != aM {
		o = o + 16
		p = aN
		goto am
	}
	goto g
ab:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aw
	}
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aQ, cT)
	a = m.M
	if cU == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aR = Fn7031(m, ai)
	a = m.M
	if aR == 0 {
		goto b
	}
	g = aR
	goto y
B:
	b6 = 0
	d = b5
	e = b6
	f = b6
	goto a
G:
	b5 = 0
	goto B
ac:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ax
	}
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aU, cY)
	a = m.M
	if cZ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aV = Fn7031(m, aj)
	a = m.M
	if aV == 0 {
		goto G
	}
	i = aV
	goto z
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
az:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	x = ak
	q = al
	a0 = b + 80
	a1 = 2
	goto ae
af:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto I
	}
	c4 = m.G17
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a8, c5)
	a = m.M
	if c6 != 0 {
		goto aA
	}
	d = L
	e = 0
	f = c
	goto a
I:
	a9 = Fn7031(m, am)
	a = m.M
	if a9 != 0 {
		j = a9
		goto C
	}
	d = L
	e = 0
	f = c
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ag:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba + 1
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	r = ao
	be = b + 80
	z = an
	bf = 2
	goto ah
ai:
	bk = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[295])))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[297])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aq, da)
	a = m.M
	if A == 0 {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		k = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	k = A
K:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G22
	if de == df {
		goto aE
	}
	bs = b + 84
	B = k
	s = 0
	bt = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	n = Fn7021(m, B, bs, bt)
	a = m.M
	if s == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if n != 0 {
		goto aG
	}
	d = 0
	e = h
	f = c
	goto a
aD:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	db = m.G17
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bm, dc)
	a = m.M
	if dd == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn7031(m, aq)
	a = m.M
	if bn == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	k = bn
	goto K
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bo + 1
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bs = b + 80
	B = ar
	s = as
	bt = 2
	goto aF
aG:
	by = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[295])))
	at = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[298])))
	dh = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dg, at, dh)
	a = m.M
	if C == 0 {
		goto aK
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		l = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	l = C
N:
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dm = m.G22
	if dl == dm {
		goto aL
	}
	D = l
	t = 0
	bG = b + 84
	bH = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	E = Fn7021(m, D, bG, bH)
	a = m.M
	if t == 0 {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto s
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if E == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	do = m.G22
	if dn == do {
		goto aN
	}
	F = g
	bQ = b + 80 | 4
	u = 0
	bR = -2147483644
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	bS = Fn7021(m, F, bQ, bR)
	a = m.M
	if u == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if bS != 0 {
		G = bS
		goto aj
	}
	goto b
aK:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aP
	}
	di = m.G17
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bA, dj)
	a = m.M
	if dk == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bB = Fn7031(m, at)
	a = m.M
	if bB == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	l = bB
	goto N
aL:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bC {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC + 1
aQ:
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bD + 1
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	D = au
	t = av
	bG = b + 80
	bH = 2
	goto aM
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	F = aw
	bQ = b + 80
	u = ax
	bR = 5
	goto aO
}
func Fn7501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cm, b, e, ao, ap, n, aq, ar, cn, ab, ac, as, at, au, co int32
	var cp, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE, S, aF, T, cq int32
	var cr, cs, c, F, U, aG, ct, cu, cv, cw, aH, cx, aI, cy, cz, f int32
	var cA, H, cB, cC, ad, cD, cE, cF, aJ, x, aK, cG, cH, cI, cJ, cK int32
	var ae, aL, aM, aN, cL, I, aO, aP, cM, aQ, cN, cO, cP, C, aR, t int32
	var aS, aT, aU, y, af, cQ, aV, cR, cS, aW, aX, aY, cT, aZ, V, a0 int32
	var a1, a2, a3, a4, a5, cU, a6, cV, a7, cW, cX, z, cY, a8, cZ, a9 int32
	var c0, c1, o, ba, bb, c2, c3, c4, c5, bc, bd, be, bf, bg, bh, bi int32
	var c6, c7, W, bj, bk, bl, bm, c8, c9, da, db, bn, dc, bo, dd, de int32
	var g, ag, ah, u, df, bp, dg, dh, bq, ai, br, di, bs, X, bt, bu int32
	var bv, bw, bx, by, Y, bz, dj, dk, dl, dm, bA, dn, bB, do, dp, h int32
	var dq, J, dr, ds, aj, dt, du, dv, bC, A, dw, dx, dy, dz, dA, ak int32
	var bD, bE, bF, dB, K, bG, bH, dC, bI, dD, dE, dF, D, bJ, p, bK int32
	var bL, v, al, dG, bM, am, dH, dI, bN, dJ, dK, dL, dM, bO, Z, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, dN, dO, dP, i int32
	var j, k, l, b2, b3, q, r, s, b4, b5, L, N, O, P, b6, b7 int32
	var d, b8, an, b9, Q, R, ca, cb, G, cc, cd, ce, cf, cg, aa, dQ int32
	var dR, dS, ch, ci, cj, ck, cl, E int32
	var dT int64
	_, _, _, _, _, _ = cs, cv, cP, dl, dF, dS
	B = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == B {
		E = B
		goto e
	}
	ao = 1
	if ao < l2 {
		goto W
	}
	ap = ao
X:
	n = m.Env.PyTuple_FromArray(m, l1+4, ap+-1)
	a = m.M
	if n != 0 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		E = B
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar == 0 {
		cg = B
		goto q
	}
	E = B
e:
	m.G0 = b + 128
	return E
d:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cl = m.G1
	Fn7346(m, cl+6834, 312, cl+1454)
	a = m.M
	E = B
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa + 6894
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 104795
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aa+104387, b+96)
	a = m.M
	goto d
q:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = cg
	goto e
Y:
	cn = m.G1
	dT = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dT
	if l3 == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	if l2 == 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
Z:
	at = 1
	if l2 < at {
		goto ab
	}
	au = at
ac:
	co = m.G1
	cp = Fn7464(m, l3, l1+l2<<2, b+120, e, b+116, au, ab, co+6894, 1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cp < 0 {
		goto ad
	}
	if 0 < l2 {
		c = w
		goto n
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto ae
	}
	aw = l2
	ax = av
af:
	if w == 0 {
		goto t
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto af
	}
	aA = ay
ae:
	if uint32(l2+6) < 7 {
		c = w
		goto n
	}
	aB = aA + -1
ag:
	if w == 0 {
		goto t
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto ag
	}
	c = w
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if U != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 44866
	ct = m.G14
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aG+50000, b+32)
	a = m.M
	d = 314
a:
	b8 = m.G1
	Fn7346(m, b8+6834, d, b8+1454)
	a = m.M
	an = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b9 == an {
		G = an
		goto o
	}
	Q = b9
	R = an
v:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		G = R
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		G = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = R
o:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		E = G
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		E = G
		goto e
	}
	cg = G
	goto q
W:
	ap = l2
	goto X
u:
	if l2 < 1 {
		goto ai
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	c = S
	goto n
ab:
	au = l2
	goto ac
ad:
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 6894
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 104795
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, T+104387, b)
	a = m.M
	goto d
ah:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[300])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto ak
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, U, aH)
	a = m.M
	f = cy
al:
	if f != 0 {
		goto am
	}
	d = 314
	goto a
ak:
	cz = m.Env.PyObject_GetAttr(m, U, aH)
	a = m.M
	f = cz
	goto al
am:
	cA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[301])))
	cB = m.G5
	if H != cB {
		goto an
	}
	cC = m.G5
	if f != cC {
		goto g
	}
	I = 1
h:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if I == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		goto ao
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ + 7068
	cN = m.G14
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aQ+50000, b+80)
	a = m.M
ap:
	d = 315
	goto a
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		d = P
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = P
	goto a
j:
	if L == 0 {
		d = N
		goto a
	}
	O = L
	P = N
	goto p
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		L = r
		N = s
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		L = r
		N = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = r
	N = s
	goto j
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if j == 0 {
		L = k
		N = l
		goto j
	}
	q = j
	r = k
	s = l
	goto c
aq:
	cL = m.Env.PyUnicode_Equal(m, f, H)
	a = m.M
	I = base.B2i32(cL != 0)
	goto h
g:
	aJ = 314
	x = m.Env.PyObject_RichCompare(m, f, H, int32(2))
	a = m.M
	if x != 0 {
		goto ar
	}
	aK = 0
	i = f
	j = aK
	k = aK
	l = aJ
	goto b
an:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = m.G23
	if ad == cD {
		goto g
	}
	cE = m.G24
	if ad != cE {
		goto as
	}
	if f != H {
		goto g
	}
	I = 1
	goto h
as:
	cF = m.G25
	if ad != cF {
		goto g
	}
	if f != H {
		goto aq
	}
	I = 1
	goto h
ar:
	cG = m.G12
	if x == cG {
		goto z
	}
	cH = m.G11
	if x == cH {
		goto z
	}
	cI = m.G5
	if x != cI {
		goto at
	}
z:
	cJ = m.G12
	ae = base.B2i32(x == cJ)
au:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aN = 0
	if aN <= ae {
		I = ae
		goto h
	}
	i = f
	j = 0
	k = aN
	l = aJ
	goto b
at:
	cK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ae = cK
	goto au
B:
	i = y
	j = t
	k = 0
	l = 315
	goto b
C:
	dN = m.G1
	dO = m.G18
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetString(m, dP, dN+40250)
	a = m.M
	i = bY
	j = bZ
	k = b0
	l = b1
	goto b
i:
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[302])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a7 == 0 {
		goto av
	}
	cW = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	z = cW
aw:
	if z != 0 {
		goto ax
	}
	d = 317
	goto a
ao:
	C = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if C == 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	t = m.Env.PyNumber_Add(m, C, n)
	a = m.M
	if t == 0 {
		aS = 0
		i = C
		j = aS
		k = aS
		l = 315
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	y = m.Env.PyDict_Copy(m, e)
	a = m.M
	if y == 0 {
		q = t
		r = 0
		s = 315
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if aV == 0 {
		goto az
	}
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+8445)
	a = m.M
	if cS != 0 {
		goto B
	}
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, af, t, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aW != 0 {
		V = aW
		goto E
	}
	aX = 0
	aY = 315
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		i = y
		j = t
		k = aX
		l = aY
		goto b
	}
	bY = y
	bZ = t
	b0 = aX
	b1 = aY
	goto C
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
az:
	aZ = m.Env.PyObject_Call(m, af, t, y)
	a = m.M
	if aZ == 0 {
		goto B
	}
	V = aZ
	goto E
av:
	cX = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	z = cX
	goto aw
ax:
	cY = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[303])))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a9 == 0 {
		goto aA
	}
	c0 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, z, a8)
	a = m.M
	o = c0
aB:
	if o != 0 {
		goto aC
	}
	O = z
	P = 317
	goto p
aA:
	c1 = m.Env.PyObject_GetAttr(m, z, a8)
	a = m.M
	o = c1
	goto aB
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	c2 = m.G12
	if o == c2 {
		goto I
	}
	c3 = m.G11
	if o == c3 {
		goto I
	}
	c4 = m.G5
	if o != c4 {
		goto aD
	}
I:
	c5 = m.G12
	be = base.B2i32(o == c5)
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if be == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aF:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	W = m.Env.PyObject_VectorcallMethod(m, c7, b+120, int32(-2147483647), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if W != 0 {
		goto aG
	}
	d = 318
	goto a
aD:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bc <= bd {
		be = bd
		goto aE
	}
	i = o
	j = 0
	k = bc
	l = 317
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if Y != 0 {
		goto aH
	}
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 44866
	dj = m.G14
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bz+50000, b+48)
	a = m.M
	d = 322
	goto a
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[305])))
	da = m.Env.PyObject_HasAttrWithError(m, c, c9)
	a = m.M
	switch da + 1 {
	case 0:
		d = 319
		goto a
	case 1:
		goto f
	default:
	}
	db = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[305])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bo == 0 {
		goto aI
	}
	dd = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	g = dd
aJ:
	if g != 0 {
		goto aK
	}
	d = 320
	goto a
aI:
	de = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	g = de
	goto aJ
aK:
	ag = 0
	ah = 320
	u = m.Env.PyDict_Copy(m, e)
	a = m.M
	if u == 0 {
		i = g
		j = ag
		k = 0
		l = ah
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(df)+64))
	if bp == 0 {
		goto aL
	}
	dg = m.G1
	dh = m.Env.Py_EnterRecursiveCall(m, dg+8445)
	a = m.M
	if dh != 0 {
		i = g
		j = ag
		k = u
		l = ah
		goto b
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, g, n, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		X = bq
		goto M
	}
	ai = 0
	br = 320
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == ai {
		bY = g
		bZ = ai
		b0 = u
		b1 = br
		goto C
	}
	i = g
	j = ai
	k = u
	l = br
	goto b
M:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
aL:
	bs = m.Env.PyObject_Call(m, g, n, u)
	a = m.M
	if bs == 0 {
		i = g
		j = ag
		k = u
		l = ah
		goto b
	}
	X = bs
	goto M
aH:
	dm = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[300])))
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bB == 0 {
		goto aM
	}
	do = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, Y, bA)
	a = m.M
	h = do
aN:
	if h != 0 {
		goto aO
	}
	d = 322
	goto a
aM:
	dp = m.Env.PyObject_GetAttr(m, Y, bA)
	a = m.M
	h = dp
	goto aN
aO:
	dq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[306])))
	dr = m.G5
	if J != dr {
		goto aP
	}
	ds = m.G5
	if h != ds {
		goto k
	}
	K = 1
l:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if K == 0 {
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if dC != 0 {
		goto aQ
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI + 7068
	dD = m.G14
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, bI+50000, b+64)
	a = m.M
	d = 323
	goto a
aR:
	dB = m.Env.PyUnicode_Equal(m, h, J)
	a = m.M
	K = base.B2i32(dB != 0)
	goto l
k:
	bC = 322
	A = m.Env.PyObject_RichCompare(m, h, J, int32(2))
	a = m.M
	if A != 0 {
		goto aS
	}
	q = h
	r = 0
	s = bC
	goto c
aP:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = m.G23
	if aj == dt {
		goto k
	}
	du = m.G24
	if aj != du {
		goto aT
	}
	if h != J {
		goto k
	}
	K = 1
	goto l
aT:
	dv = m.G25
	if aj != dv {
		goto k
	}
	if h != J {
		goto aR
	}
	K = 1
	goto l
aS:
	dw = m.G12
	if A == dw {
		goto Q
	}
	dx = m.G11
	if A == dx {
		goto Q
	}
	dy = m.G5
	if A != dy {
		goto aU
	}
Q:
	dz = m.G12
	ak = base.B2i32(A == dz)
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	bF = 0
	if ak < bF {
		q = h
		r = bF
		s = bC
		goto c
	}
	K = ak
	goto l
aU:
	dA = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	ak = dA
	goto aV
m:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		Q = c
		R = bV
		goto v
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	Q = c
	R = bX
	goto v
aQ:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		d = 323
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	p = m.Env.PyNumber_Add(m, D, n)
	a = m.M
	if p == 0 {
		q = D
		r = 0
		s = 323
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	v = m.Env.PyDict_Copy(m, e)
	a = m.M
	if v == 0 {
		O = p
		P = 323
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	if bM == 0 {
		goto aX
	}
	am = 323
	dH = m.G1
	dI = m.Env.Py_EnterRecursiveCall(m, dH+8445)
	a = m.M
	if dI != 0 {
		q = v
		r = p
		s = am
		goto c
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, al, p, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		Z = bN
		goto T
	}
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		q = v
		r = p
		s = am
		goto c
	}
	dK = m.G1
	dL = m.G18
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetString(m, dM, dK+40250)
	a = m.M
	q = v
	r = p
	s = am
	goto c
T:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto m
aX:
	bO = m.Env.PyObject_Call(m, al, p, v)
	a = m.M
	if bO != 0 {
		Z = bO
		goto T
	}
	q = v
	r = p
	s = 323
	goto c
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, aB, cu, aa, aC, ah, aD, ai, aE, aj, cv, cw, ak, aF, al int32
	var aG, ab, cx, cy, cz, am, cA, cB, aH, an, ao, aI, cC, aJ, aK, ap int32
	var K, L, cD, cE, cF, cG, aL, cH, aM, c, i, cI, aN, cJ, cK, e int32
	var cL, cM, cN, cO, aO, aP, aQ, aR, aS, cP, cQ, aT, aU, cR, cS, j int32
	var aV, aW, aX, cT, aq, cU, N, aY, aZ, cV, cW, cX, a0, t, ac, l int32
	var cY, a1, a2, n, cZ, c0, c1, c2, c3, ar, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, c4, as, c5, O, bb, bc, c6, c7, c8, bd, D, be, bf, bg int32
	var c9, bh, da, bi, db, dc, f, bj, bk, bl, dd, de, g, bm, at, bn int32
	var bo, bp, bq, df, au, dg, P, br, bs, dh, di, dj, bt, u, o, av int32
	var dk, bu, bv, p, dl, dm, dn, do, dp, aw, bw, bx, by, bz, bA, bB int32
	var bC, dq, bD, dr, bE, ds, dt, h, bF, du, ax, dv, Q, bG, bH, dw int32
	var dx, dy, bI, q, bJ, bK, bL, bM, dz, dA, dB, dC, k, bN, bO, bP int32
	var bQ, dD, bR, dE, bS, dF, dG, r, bT, bU, bV, bW, dH, ay, dI, R int32
	var bX, bY, dJ, dK, dL, bZ, E, b0, b1, b2, b3, b4, F, b5, dM, az int32
	var dN, S, b6, b7, dO, dP, dQ, b8, G, dR, b9, ca, cb, T, U, V int32
	var v, s, w, x, cc, cd, y, z, A, ce, cf, W, X, B, C, cg int32
	var ch, d, ci, aA, cj, H, I, ck, cl, J, ad, cm, cn, Y, ae, dS int32
	var dT, dU, af, co, cp, ag, cq, cr, cs, Z int32
	var dV int64
	_, _ = cz, dU
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	dV = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dV
	if l3 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto r
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 5340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 21106
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, ab+104387, b)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	cs = m.G1
	Fn8637(m, cs+5313, 529, cs+2181)
	a = m.M
	Z = 0
i:
	m.G0 = b + 80
	return Z
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 5340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21106
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+104387, b+32)
	a = m.M
	goto g
ah:
	Y = K + 2
	goto e
ai:
	Y = K + 3
	goto e
j:
	cH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[309])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aN == 0 {
		goto aj
	}
	cJ = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i, aM)
	a = m.M
	e = cJ
ak:
	if e != 0 {
		goto al
	}
	d = 531
a:
	ci = m.G1
	Fn8637(m, ci+5313, d, ci+2181)
	a = m.M
	aA = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cj == aA {
		J = aA
		goto n
	}
	H = aA
	I = cj
k:
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		J = H
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	if cl != 0 {
		J = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = H
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		Z = J
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		Z = J
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cn
	if cn != 0 {
		Z = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	Z = J
	goto i
s:
	aH = (2 - l2) & 3
	if aH == 0 {
		ap = l2
		goto am
	}
	an = l2
	ao = b + 72 + l2<<2
	aI = aH
an:
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cC == 0 {
		Y = an
		goto e
	}
	aJ = an + 1
	aK = aI + -1
	if aK != 0 {
		an = aJ
		ao = ao + 4
		aI = aK
		goto an
	}
	ap = aJ
am:
	if uint32(l2+1) < 3 {
		goto j
	}
	K = ap
	L = b + 72 + ap<<2
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if cD == 0 {
		Y = K
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cE != 0 {
		goto ap
	}
	Y = K + 1
	goto e
ae:
	am = 0
	cA = m.G1
	cB = Fn8768(m, l3, aC, b+56, am, b+72, l2, aa, cA+5340, am)
	a = m.M
	if cB < am {
		goto g
	}
	goto s
q:
	if l2 != 2 {
		goto ag
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	goto j
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = 0
	cv = m.G1
	cw = Fn8768(m, l3, aC, b+56, aj, b+72, l2, aa, cv+5340, aj)
	a = m.M
	if cw < aj {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto s
af:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto r
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if cF == 0 {
		goto ah
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if cG == 0 {
		goto ai
	}
	aL = K + 4
	if aL != 2 {
		K = aL
		L = L + 16
		goto ao
	}
	goto j
aj:
	cK = m.Env.PyObject_GetAttr(m, i, aM)
	a = m.M
	e = cK
	goto ak
al:
	cL = m.G12
	if e == cL {
		goto t
	}
	cM = m.G11
	if e == cM {
		goto t
	}
	cN = m.G5
	if e != cN {
		goto au
	}
t:
	cO = m.G12
	aQ = base.B2i32(e == cO)
av:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+87)))
	if cQ&32 == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
aw:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cS, b+56, int32(-2147483647), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j != 0 {
		goto ax
	}
	d = 532
	goto a
c:
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		d = C
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	goto a
l:
	if W == 0 {
		d = X
		goto a
	}
	B = W
	C = X
	goto c
d:
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		W = y
		X = A
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		W = y
		X = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	W = y
	X = A
	goto l
b:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if w == 0 {
		W = v
		X = x
		goto l
	}
	y = v
	z = w
	A = x
	goto d
f:
	v = T
	s = U
	w = 0
	x = V
	goto b
au:
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aO <= aP {
		aQ = aP
		goto av
	}
	T = aO
	U = e
	V = 531
	goto f
z:
	T = 0
	U = j
	V = 532
	goto f
A:
	T = 0
	U = h
	V = 534
	goto f
B:
	y = 0
	z = F
	A = 536
	goto d
v:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
ay:
	H = c
	I = i
	goto k
o:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto az
	}
	d = 536
	goto a
C:
	dq = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[311])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bE == 0 {
		goto aA
	}
	ds = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, i, bD)
	a = m.M
	h = ds
aB:
	if h != 0 {
		goto aC
	}
	d = 534
	goto a
w:
	ba = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[312])))
	as = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[313])))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c4, as, c5)
	a = m.M
	if O == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		D = O
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bb + 1
	D = O
D:
	be = m.Env.PyObject_IsInstance(m, c, D)
	a = m.M
	if be != -1 {
		goto aE
	}
	B = D
	C = 533
	goto c
ax:
	aX = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[312])))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cT, aq, cU)
	a = m.M
	if N == 0 {
		goto aF
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		t = N
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
	t = N
E:
	ac = 532
	l = m.Env.PySet_New(m, int32(0))
	a = m.M
	if l != 0 {
		goto aG
	}
	v = 0
	s = j
	w = t
	x = ac
	goto b
aF:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aH
	}
	cV = m.G17
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aZ, cW)
	a = m.M
	if cX == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	a0 = Fn8640(m, aq)
	a = m.M
	if a0 == 0 {
		goto z
	}
	t = a0
	goto E
aG:
	cY = m.Env.PySet_Add(m, l, t)
	a = m.M
	if cY < 0 {
		v = l
		s = j
		w = t
		x = ac
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	n = m.Env.PyObject_RichCompare(m, j, l, int32(2))
	a = m.M
	if n == 0 {
		T = l
		U = j
		V = ac
		goto f
	}
	cZ = m.G12
	if n == cZ {
		goto G
	}
	c0 = m.G11
	if n == c0 {
		goto G
	}
	c1 = m.G5
	if n != c1 {
		goto aI
	}
G:
	c2 = m.G12
	ar = base.B2i32(n == c2)
aJ:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a5 = 0
	if ar < a5 {
		v = l
		s = j
		w = a5
		x = ac
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if ar != 0 {
		goto C
	}
	goto w
aI:
	c3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ar = c3
	goto aJ
aD:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto K
	}
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bc, c7)
	a = m.M
	if c8 != 0 {
		goto aK
	}
	d = 533
	goto a
K:
	bd = Fn8640(m, as)
	a = m.M
	if bd != 0 {
		D = bd
		goto D
	}
	d = 533
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if be == 0 {
		goto o
	}
	c9 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[311])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bi == 0 {
		goto aL
	}
	db = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	f = db
aM:
	bj = 533
	if f == 0 {
		d = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
aN:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto p
	}
	at = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bo = at
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn
aO:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		d = bj
		goto a
	}
	bq = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[312])))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[314])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if P == 0 {
		goto aP
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		u = P
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
	u = P
M:
	o = m.Env.PySet_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto aQ
	}
	y = g
	z = u
	A = 533
	goto d
aL:
	dc = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	f = dc
	goto aM
aP:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto N
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bs, di)
	a = m.M
	if dj != 0 {
		goto aR
	}
	B = g
	C = 533
	goto c
N:
	bt = Fn8640(m, au)
	a = m.M
	if bt != 0 {
		u = bt
		goto M
	}
	B = g
	C = 533
	goto c
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	av = 533
	dk = m.Env.PySet_Add(m, o, u)
	a = m.M
	if dk < 0 {
		v = g
		s = o
		w = u
		x = av
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	p = m.Env.PyObject_RichCompare(m, g, o, int32(2))
	a = m.M
	if p == 0 {
		T = g
		U = o
		V = av
		goto f
	}
	dl = m.G12
	if p == dl {
		goto P
	}
	dm = m.G11
	if p == dm {
		goto P
	}
	dn = m.G5
	if p != dn {
		goto aS
	}
P:
	do = m.G12
	aw = base.B2i32(p == do)
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	by = 0
	if aw < by {
		v = g
		s = o
		w = by
		x = av
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if aw == 0 {
		goto o
	}
	goto C
aS:
	dp = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aw = dp
	goto aT
aA:
	dt = m.Env.PyObject_GetAttr(m, i, bD)
	a = m.M
	h = dt
	goto aB
aC:
	bF = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[312])))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[314])))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, du, ax, dv)
	a = m.M
	if Q == 0 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		q = Q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG + 1
	q = Q
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	if bL == 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto U
	}
	dz = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, h, q)
	a = m.M
	k = dz
V:
	if k != 0 {
		goto aV
	}
	v = q
	s = h
	w = 0
	x = 534
	goto b
aU:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aW
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bH, dx)
	a = m.M
	if dy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bI = Fn8640(m, ax)
	a = m.M
	if bI == 0 {
		goto A
	}
	q = bI
	goto T
U:
	if bK == 0 {
		goto aX
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if dA != 0 {
		dB = Fn8826(m, h, q)
		a = m.M
		k = dB
		goto V
	}
aX:
	dC = Fn8827(m, h, q)
	a = m.M
	k = dC
	goto V
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto W
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	dD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[315])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bS == 0 {
		goto aY
	}
	dF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, k, bR)
	a = m.M
	r = dF
aZ:
	bT = 534
	if r != 0 {
		goto a0
	}
	y = 0
	z = k
	A = bT
	goto d
aY:
	dG = m.Env.PyObject_GetAttr(m, k, bR)
	a = m.M
	r = dG
	goto aZ
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	bW = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[312])))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[316])))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dH, ay, dI)
	a = m.M
	if R == 0 {
		goto a1
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		E = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
	E = R
Z:
	b0 = m.Env.PySequence_Contains(m, E, r)
	a = m.M
	if b0 < 0 {
		y = r
		z = E
		A = bT
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	if b0 != 1 {
		goto v
	}
	goto o
a1:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto ac
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bY, dK)
	a = m.M
	if dL != 0 {
		goto a2
	}
	B = r
	C = 534
	goto c
ac:
	bZ = Fn8640(m, ay)
	a = m.M
	if bZ != 0 {
		E = bZ
		goto Z
	}
	B = r
	C = 534
	goto c
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
az:
	b5 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[312])))
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[314])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if S == 0 {
		goto a3
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		G = S
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b6 + 1
	G = S
ad:
	dR = m.Env.PyDict_SetItem(m, F, G, c)
	a = m.M
	if 0 <= dR {
		goto a4
	}
	y = G
	z = F
	A = 536
	goto d
a3:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a5
	}
	dO = m.G17
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b7, dP)
	a = m.M
	if dQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	b8 = Fn8640(m, az)
	a = m.M
	if b8 == 0 {
		goto B
	}
	G = b8
	goto ad
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		H = F
		I = i
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		H = F
		I = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = F
	I = i
	goto k
}
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aK, cT, an, ao, aL, ap, aM, cU, cV, aN, cW, aO, cX, aP int32
	var aq, cY, V, cZ, c0, c1, W, aQ, aR, X, aS, ar, as, aT, c2, aU int32
	var c3, aV, c, Y, aW, c4, c5, c6, c7, A, c8, aX, aY, aZ, c9, da int32
	var db, Z, a0, a1, a2, a3, a4, a5, a6, a7, B, I, dc, aa, at, a8 int32
	var n, e, a9, dd, de, J, ab, ba, bb, bc, bd, d, be, bf, bg, df int32
	var au, dg, K, bh, bi, dh, di, dj, bj, i, bk, dk, av, dl, L, bl int32
	var bm, dm, dn, do, bn, k, bo, dp, aw, dq, N, bp, bq, dr, ds, dt int32
	var br, p, bs, bt, bu, bv, du, dv, dw, dx, q, ax, bw, bx, by, bz int32
	var bA, dy, bB, dz, bC, dA, dB, l, bD, ay, dC, dD, O, bE, az, bF int32
	var bG, bH, bI, dE, dF, aA, aB, bJ, bK, bL, bM, C, bN, bO, P, j int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, dG, aC, dH, Q, bY, bZ, dI int32
	var dJ, dK, b0, o, dL, dM, ac, R, b1, b2, b3, b4, dN, b5, aD, dO int32
	var b6, t, S, T, b7, b8, b9, u, ca, cb, cc, cd, ce, cf, cg, D int32
	var ad, ch, ci, cj, ck, cl, cm, cn, co, aE, cp, cq, cr, cs, ct, E int32
	var r, F, v, G, H, cu, cv, cw, cx, ae, af, ag, ah, cy, cz, w int32
	var x, y, cA, cB, cC, cD, cE, f, g, h, cF, dP, aF, aG, aH, aI int32
	var aJ, cG, ai, aj, ak, cH, cI, cJ, cK, cL, s, z, cM, cN, al, cO int32
	var cP, am, cQ, cR, U int32
	var dQ int64
	_, _, _ = c1, c8, db
	cS = m.G0
	b = cS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aK = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	dQ = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 40506
	c8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	aX = A + 4536
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 1 {
		goto af
	}
	aY = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	if l2 < 1 {
		goto ah
	}
	aZ = A + 21106
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, A+104387, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	a2 = m.G1
	Fn9234(m, a2+40487, 349, a2+2736)
	a = m.M
	U = 0
d:
	m.G0 = b + 80
	return U
b:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		U = s
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		U = s
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		U = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	U = s
	goto d
u:
	cL = m.G1
	Fn9234(m, cL+40487, cJ, cL+2736)
	a = m.M
	s = 0
	z = cK
	goto b
v:
	cJ = 360
	cK = c
	goto u
w:
	if a4 == 0 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 1073741823 {
		goto ak
	}
	n = c
j:
	e = m.Env.PySet_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto al
	}
	cJ = 361
	cK = n
	goto u
am:
	a3 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a3 < 0 {
		goto v
	}
	a4 = a3
	goto w
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
an:
	c4 = m.G12
	if c == c4 {
		goto x
	}
	c5 = m.G11
	if c == c5 {
		goto x
	}
	c6 = m.G5
	if c != c6 {
		goto am
	}
x:
	c7 = m.G12
	a4 = base.B2i32(c == c7)
	goto w
q:
	switch l2 + -1 {
	case 0:
		ar = 0
		goto y
	case 1:
		goto ao
	default:
		goto ac
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
r:
	cU = m.G1
	cV = Fn9374(m, l3, l1+l2<<2, b+64, b+56, l2, an, cU+40506)
	a = m.M
	if cV < 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN != 0 {
		aq = aN
		goto ap
	}
	cW = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aO {
		goto aq
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aO + 1
aq:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aq = aP
ap:
	if l2 != 0 {
		c = aq
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cY != 0 {
		c = aq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 40506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 104795
	cZ = m.G13
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, V+104387, b+32)
	a = m.M
	goto g
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	goto r
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto s
y:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	if ar != 0 {
		c = ar
		goto e
	}
	c2 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aU {
		goto au
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aU + 1
au:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	c = aV
	goto e
ao:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	ar = X
	goto y
ad:
	aX = A + 5039
	goto ae
af:
	aY = 1
	goto ag
ah:
	aZ = A + 104795
	goto ai
z:
	if 1073741823 < at {
		n = aa
		goto j
	}
	a8 = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		n = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aa
	goto j
aj:
	a7 = 0
	B = m.Env.PySet_New(m, a7)
	a = m.M
	if B == a7 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
	if I == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = B
	at = dc
	goto z
ak:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	aa = c
	at = a6
	goto z
al:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	J = 0
	ab = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), J)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if ab != 0 {
		goto ax
	}
	f = n
	g = J
	h = 362
a:
	cF = m.G1
	Fn9234(m, cF+40487, h, cF+2736)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = 0
	aG = e
	aH = f
	aI = dP
	aJ = g
ay:
	if 1073741823 < aI {
		goto B
	}
	cG = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cG
	if cG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aJ == 0 {
		s = aF
		z = aH
		goto b
	}
	ai = aF
	aj = aH
	ak = aJ
az:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		s = ai
		z = aj
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		s = ai
		z = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	s = ai
	z = aj
	goto b
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	d = Fn9396(m, n, e)
	a = m.M
	if d == 0 {
		f = n
		g = J
		h = 363
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bg = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[320])))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[321])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if K == 0 {
		goto aA
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		i = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	i = K
E:
	bk = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[320])))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[322])))
	dl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dk, av, dl)
	a = m.M
	if L == 0 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		k = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	k = L
F:
	bo = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[320])))
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[323])))
	dq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aw, dq)
	a = m.M
	if N == 0 {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		p = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bp + 1
	p = N
G:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bu == 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto H
	}
	du = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, p)
	a = m.M
	q = du
I:
	ax = 364
	if q != 0 {
		goto aD
	}
	bw = 0
	E = p
	r = k
	F = bw
	v = i
	G = ax
	H = bw
f:
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if r == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if E == 0 {
		w = F
		x = G
		y = H
		goto m
	}
	ae = E
	af = F
	ag = G
	ah = H
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		w = af
		x = ag
		y = ah
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		w = af
		x = ag
		y = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	w = af
	x = ag
	y = ah
m:
	if y == 0 {
		f = d
		g = w
		h = x
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		f = d
		g = w
		h = x
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		f = d
		g = w
		h = x
		goto a
	}
	cC = w
	cD = x
	cE = y
aF:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	f = d
	g = cC
	h = cD
	goto a
aA:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto K
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bi, di)
	a = m.M
	if dj != 0 {
		goto aG
	}
	f = d
	g = J
	h = 364
	goto a
K:
	bj = Fn9237(m, au)
	a = m.M
	if bj != 0 {
		i = bj
		goto E
	}
	f = d
	g = J
	h = 364
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
L:
	ct = 0
	E = ct
	r = ct
	F = cq
	v = i
	G = cr
	H = cs
	goto f
M:
	cp = 0
	cq = cp
	cr = 364
	cs = cp
	goto L
aB:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bm, dn)
	a = m.M
	if do == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn9237(m, av)
	a = m.M
	if bn == 0 {
		goto M
	}
	k = bn
	goto F
N:
	aE = 0
	E = aE
	r = k
	F = aE
	v = i
	G = 364
	H = aE
	goto f
aC:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aI
	}
	dr = m.G17
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bq, ds)
	a = m.M
	if dt == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	br = Fn9237(m, aw)
	a = m.M
	if br == 0 {
		goto N
	}
	p = br
	goto G
H:
	if bt == 0 {
		goto aJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if dv != 0 {
		dw = Fn9238(m, k, p)
		a = m.M
		q = dw
		goto I
	}
aJ:
	dx = Fn9239(m, k, p)
	a = m.M
	q = dx
	goto I
aD:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	dy = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[324])))
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bC == 0 {
		goto aK
	}
	dA = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, Y, bB)
	a = m.M
	l = dA
aL:
	if l != 0 {
		goto aM
	}
	cq = 0
	cr = ax
	cs = q
	goto L
aK:
	dB = m.Env.PyObject_GetAttr(m, Y, bB)
	a = m.M
	l = dB
	goto aL
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
aN:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	O = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), ay)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto n
	}
	az = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		bG = az
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF
aO:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if O == 0 {
		bI = 0
		E = ay
		r = bI
		F = bI
		v = i
		G = ax
		H = q
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dF = m.G22
	if dE == dF {
		goto aP
	}
	C = 0
	bN = b + 68
	bO = -2147483646
	P = i
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	j = Fn9244(m, P, bN, bO)
	a = m.M
	if C == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if j != 0 {
		goto aR
	}
	f = d
	g = 0
	h = 364
	goto a
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
aS:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + 1
aT:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	C = aB
	bN = b + 64
	bO = 3
	P = aA
	goto aQ
aR:
	bX = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[320])))
	aC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[326])))
	dH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aC, dH)
	a = m.M
	if Q == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		o = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	o = Q
U:
	dL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dM = m.G22
	if dL != dM {
		goto aV
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	dN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[327])))
	if b5 == 0 {
		goto aY
	}
	t = b5
	S = R
	T = ac
	b7 = 2
	b8 = b + 64
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b9 + 1
a0:
	u = m.Env.PyObject_Vectorcall(m, T, b8, b7, t)
	a = m.M
	if S == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	cg = 365
	if u == 0 {
		f = d
		g = j
		h = cg
		goto a
	}
	D = m.Env.PyNumber_InPlaceOr(m, e, u)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if D == 0 {
		goto a1
	}
	if 1073741823 < ad {
		goto Y
	}
	ch = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		ai = D
		aj = d
		ak = j
		goto az
	}
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	aF = D
	aG = D
	aH = d
	aI = cl
	aJ = j
	goto ay
aU:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aa
	}
	dI = m.G17
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bZ, dJ)
	a = m.M
	if dK != 0 {
		goto a2
	}
	f = d
	g = j
	h = 365
	goto a
aa:
	b0 = Fn9237(m, aC)
	a = m.M
	if b0 != 0 {
		o = b0
		goto U
	}
	f = d
	g = j
	h = 365
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a3:
	ae = o
	af = j
	ag = 365
	ah = 0
	goto aE
aY:
	co = 0
	E = ac
	r = co
	F = j
	v = R
	G = 365
	H = co
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	dO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[327])))
	if b6 == aD {
		goto a3
	}
	t = b6
	S = aD
	T = o
	b7 = -2147483647
	b8 = b + 68
	goto aZ
a1:
	if 1073741823 < ad {
		f = d
		g = j
		h = cg
		goto a
	}
	cm = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	cn = 365
	if cm == 0 {
		cC = j
		cD = cn
		cE = u
		goto aF
	}
	f = d
	g = j
	h = cn
	goto a
}
func Fn9421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, a0, c7, W, a1, au, a2, av, a3, c8, c9, aw, a4, ax, a5 int32
	var X, da, db, dc, dd, de, a6, ay, az, a7, df, a8, a9, aA, x, y int32
	var dg, dh, di, dj, ba, bb, z, H, dk, aB, dl, I, bc, bd, dm, dn int32
	var do, be, i, bf, dp, dq, bg, bh, bi, bj, bk, Y, bl, dr, bm, ds int32
	var aC, Z, aa, ab, bn, ac, c, J, bo, f, k, g, dt, du, bp, dv int32
	var aD, bq, aE, br, aF, bs, aG, bt, bu, dw, dx, dy, aH, bv, bw, K int32
	var d, bx, dz, dA, by, bz, ad, bA, dB, bB, aI, bC, bD, L, dC, dD int32
	var dE, dF, bE, bF, bG, dG, dH, dI, ae, bH, aJ, bI, bJ, aK, bK, N int32
	var O, bL, bM, j, bN, bO, dJ, aL, p, P, dK, dL, bP, bQ, bR, bS int32
	var bT, e, h, bU, bV, bW, bX, bY, dM, aM, dN, Q, bZ, b0, dO, dP int32
	var dQ, b1, n, dR, dS, aN, aO, b2, b3, b4, b5, R, b6, A, b7, l int32
	var b8, b9, ca, cb, aP, af, dT, dU, dV, dW, cc, cd, ce, cf, cg, dX int32
	var aQ, dY, S, ch, ci, cj, dZ, d0, d1, aR, d2, aS, T, ck, cl, d3 int32
	var d4, ag, cm, cn, co, cp, cq, cr, cs, ct, B, C, cu, cv, cw, cx int32
	var cy, cz, d5, cA, cB, d6, d7, d8, q, o, r, s, t, cC, cD, aT int32
	var aU, aV, aW, cE, cF, cG, cH, ah, ai, aj, ak, al, cI, am, u, v int32
	var an, D, ao, w, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aX, aY, aZ int32
	var cS, E, F, G, cT, cU, cV, cW, ap, cX, cY, aq, cZ, c0, U, ar int32
	var d9, ea, eb, as, c1, c2, at, c3, c4, c5, V int32
	var ec int64
	_, _, _, _, _ = dc, dF, dI, d8, eb
	c6 = m.G0
	b = c6 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	ec = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	if l3 == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto y
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto z
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 64004
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 21106
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, X+104387, b+48)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	c5 = m.G1
	Fn9234(m, c5+63985, 804, c5+2736)
	a = m.M
	V = 0
f:
	m.G0 = b + 128
	return V
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 64004
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 21106
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ar+104387, b+80)
	a = m.M
	goto d
af:
	U = x + 2
	goto b
ag:
	U = x + 3
	goto b
g:
	bb = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dk = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[320])))
	aB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[330])))
	dl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aB, dl)
	a = m.M
	if I == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		i = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	i = I
A:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dp = m.G37
	if bf == dp {
		goto ai
	}
	dq = m.G32
	if bf != dq {
		goto aj
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg <= 1073741823 {
		goto ak
	}
	ac = 0
	c = i
	J = 0
l:
	bo = 0
	f = bo
	k = ac
	g = bo
h:
	if J != 0 {
		goto al
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G37
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt != du {
		goto am
	}
	if bp <= k {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dv+k<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bq < 1073741824 {
		aF = aD
		bs = bq
		goto B
	}
	aG = aD
C:
	K = k + 1
	d = aG
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = m.G32
	if bx == dz {
		goto ao
	}
	dA = m.G37
	if bx != dA {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 2 {
		L = by
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bA {
		bB = bz
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bA + 1
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = dB
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bC <= 1073741823 {
		bJ = ad
		aK = aI
		bK = bC
		goto E
	}
	N = ad
	O = aI
F:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		e = N
		h = O
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM == 0 {
		bR = d
		bS = N
		bT = O
		goto G
	}
	e = N
	h = O
j:
	if f == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bY = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[320])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[331])))
	dN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aM, dN)
	a = m.M
	if Q == 0 {
		goto ar
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		n = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ + 1
	n = Q
H:
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dS = m.G22
	if dR == dS {
		goto as
	}
	R = n
	b6 = -2147483646
	A = 0
	b7 = b + 116
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	l = Fn9244(m, R, b7, b6)
	a = m.M
	if A == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	aP = 813
	af = 0
	if l == af {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	dT = m.G12
	if l == dT {
		goto J
	}
	dU = m.G11
	if l == dU {
		goto J
	}
	dV = m.G5
	if l != dV {
		goto au
	}
J:
	dW = m.G12
	cd = base.B2i32(l == dW)
av:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if cd != 0 {
		goto q
	}
	if H != e {
		f = e
		k = K
		g = h
		goto h
	}
	cg = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[320])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[332])))
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aQ, dY)
	a = m.M
	if S == 0 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if ch < 1073741824 {
		goto ax
	}
	if H != S {
		f = e
		k = K
		g = h
		goto h
	}
q:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	ag = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if ag != 0 {
		goto az
	}
	aT = e
	aU = c
	aV = h
	aW = 814
aA:
	if aU == 0 {
		aX = aT
		aY = aV
		aZ = aW
		goto M
	}
	cE = aT
	cF = aU
	cG = aV
	cH = aW
aB:
	ah = cE
	ai = cF
	aj = cG
	ak = cH
	al = 0
p:
	cI = 0
	am = ah
	u = cI
	v = cI
	an = aj
	D = ai
	ao = ak
	w = al
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cJ {
		goto N
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cK
	if cK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if u == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto t
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	aX = am
	aY = an
	aZ = ao
M:
	cS = m.G1
	Fn9234(m, cS+63985, aZ, cS+2736)
	a = m.M
	E = 0
	F = aX
	G = aY
O:
	if F == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto v
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cV {
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cW
	if cW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		goto x
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		V = E
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		V = E
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		V = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = E
	goto f
P:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aA = l2
		goto aC
	}
	ay = l2
	az = b + 104 + l2<<2
	a7 = a6
aD:
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	if df == 0 {
		U = ay
		goto b
	}
	a8 = ay + 1
	a9 = a7 + -1
	if a9 != 0 {
		ay = a8
		az = az + 4
		a7 = a9
		goto aD
	}
	aA = a8
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = aA
	y = b + 104 + aA<<2
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if dg == 0 {
		U = x
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dh != 0 {
		goto aF
	}
	U = x + 1
	goto b
ac:
	dd = m.G1
	de = Fn9374(m, l3, a1, b+112, b+104, l2, W, dd+64004)
	a = m.M
	if de < 0 {
		goto d
	}
	goto P
y:
	if l2 != 2 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto g
z:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	c8 = m.G1
	c9 = Fn9374(m, l3, a1, b+112, b+104, l2, W, c8+64004)
	a = m.M
	if c9 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto P
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	goto z
aF:
	di = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if di == 0 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dj == 0 {
		goto ag
	}
	ba = x + 4
	if ba != 2 {
		x = ba
		y = y + 16
		goto aE
	}
	goto g
Q:
	cR = 0
	aX = cR
	aY = cR
	aZ = 811
	goto M
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aK
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bd, dn)
	a = m.M
	if do == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	be = Fn9237(m, aB)
	a = m.M
	if be == 0 {
		goto Q
	}
	i = be
	goto A
a:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	aT = q
	aU = s
	aV = r
	aW = t
	goto aA
S:
	if 1073741823 < aC {
		ac = Z
		c = aa
		J = ab
		goto l
	}
	bn = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		ac = Z
		c = aa
		J = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ac = Z
	c = aa
	J = ab
	goto l
aj:
	bj = 811
	bk = 0
	Y = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if Y != 0 {
		goto aL
	}
	bl = 0
	q = bk
	o = i
	r = bl
	s = bl
	t = bj
	goto a
ak:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	bi = 0
	aC = bh
	Z = bi
	aa = i
	ab = bi
	goto S
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	if bm == 0 {
		q = bk
		o = i
		r = 0
		s = Y
		t = bj
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = ds
	Z = -1
	aa = Y
	ab = bm
	goto S
T:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto U
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	d5 = Fn9383(m)
	a = m.M
	if d5 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cA = m.G1
	if p != 0 {
		goto aN
	}
	cB = 21106
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA + cB
	d6 = m.G26
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cA+41674, b+32)
	a = m.M
aM:
	am = f
	u = p
	v = 0
	an = g
	D = c
	ao = 811
	w = 0
	goto r
V:
	cE = e
	cF = c
	cG = h
	cH = 813
	goto aB
c:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		E = cu
		F = B
		G = C
		goto O
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	E = cw
	F = B
	G = C
	goto O
W:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = cs
	C = ct
	goto c
i:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv <= 1073741823 {
		goto aP
	}
	B = f
	C = g
	goto c
al:
	bt = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bt != 0 {
		K = k
		d = bt
		goto an
	}
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto i
	}
	dw = m.G27
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn9259(m, bu, dx)
	a = m.M
	if dy != 0 {
		goto aQ
	}
	aH = 0
	am = f
	u = aH
	v = aH
	an = g
	D = c
	ao = 811
	w = aH
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
	aG = aF
	goto C
am:
	if bp <= k {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < br {
		aG = aE
		goto C
	}
	aF = aE
	bs = br
	goto B
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aP:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		B = f
		C = g
		goto c
	}
	cs = f
	ct = g
	goto W
G:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = bS
	h = bT
	goto j
ap:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aR
	}
	q = f
	o = d
	r = g
	s = c
	t = 811
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bK + 1
	N = bJ
	O = aK
	goto F
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH + 1
aT:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bI {
		N = ae
		O = aJ
		goto F
	}
	bJ = ae
	aK = aJ
	bK = bI
	goto E
D:
	if L < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dC = m.G1
	dD = m.G26
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+104471, b)
	a = m.M
	q = f
	o = d
	r = g
	s = c
	t = 811
	goto a
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 2 {
		goto aS
	}
	L = bD
	goto D
aU:
	bE = 811
	if L < 0 {
		q = f
		o = d
		r = g
		s = c
		t = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	bF = m.G1
	if L == 1 {
		goto aV
	}
	bG = 21106
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF + bG
	dG = m.G26
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bF+41674, b+16)
	a = m.M
	q = f
	o = d
	r = g
	s = c
	t = bE
	goto a
aV:
	bG = 104795
	goto aW
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	p = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if p == 0 {
		cx = 0
		goto T
	}
	P = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		cx = 1
		goto T
	}
	dK = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dL = Fn9381(m, dK, 2)
	a = m.M
	if !(0 <= dL) {
		am = f
		u = p
		v = P
		an = g
		D = c
		ao = 811
		w = j
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		e = p
		h = P
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		e = p
		h = P
		goto j
	}
	bR = j
	bS = p
	bT = P
	goto G
ar:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	dO = m.G17
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b0, dP)
	a = m.M
	if dQ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn9237(m, aM)
	a = m.M
	if b1 == 0 {
		goto V
	}
	n = b1
	goto H
as:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	R = aN
	b6 = 3
	A = aO
	b7 = b + 112
	goto at
au:
	cc = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto av
	}
	q = e
	o = l
	r = h
	s = c
	t = 813
	goto a
Z:
	if 1073741823 < aS {
		goto aa
	}
	ck = aS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	if H != T {
		f = e
		k = K
		g = h
		goto h
	}
	goto q
aw:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a0
	}
	dZ = m.G17
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, cj, d0)
	a = m.M
	if d1 == 0 {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	aR = Fn9237(m, aQ)
	a = m.M
	if aR == 0 {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = d2
	T = aR
	goto Z
ax:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	aS = ci
	T = S
	goto Z
aa:
	if H != T {
		f = e
		k = K
		g = h
		goto h
	}
	goto q
az:
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		B = e
		C = h
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		B = e
		C = h
		goto c
	}
	cs = e
	ct = h
	goto W
aN:
	cB = 104795
	goto aO
}
