//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p81"
	"unsafe"
)

func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dl, c, dm, au, av, aG, dn, do, J, ad, dp, dq, dr, ae, aH int32
	var b, aw, f, ds, aI, dt, aJ, du, dv, s, dw, aK, dx, aL, dy, dz int32
	var K, af, ax, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, dA, aV, dB int32
	var aW, dC, dD, j, dE, aX, dF, aY, dG, dH, u, aZ, a0, a1, a2, dI int32
	var dJ, dK, dL, v, a3, a4, a5, a6, dM, a7, dN, a8, dO, dP, L, ay int32
	var a9, ba, bb, bc, bd, dQ, ag, dR, be, dS, dT, g, bf, dU, dV, P int32
	var az, bg, bh, bi, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bj, d5, d6 int32
	var k, d7, bk, d8, bl, d9, ea, w, bm, bn, bo, bp, eb, ec, ed, ee int32
	var d, bq, br, bs, bt, bu, ef, bv, eg, eh, ei, ej, U, aA, bw, bx int32
	var ek, by, el, em, en, eo, ep, bz, eq, bA, er, V, bB, es, bC, bD int32
	var bE, et, ah, bF, bG, bH, bI, eu, ev, x, bJ, bK, bL, ai, bM, ew int32
	var ex, ey, bN, ez, bO, eA, eB, l, eC, bP, eD, bQ, eE, eF, y, bR int32
	var bS, bT, bU, eG, eH, eI, eJ, e, bV, bW, bX, bY, bZ, eK, b0, eL int32
	var eM, eN, eO, W, aB, b1, b2, eP, b3, eQ, eR, eS, eT, eU, b4, eV int32
	var b5, eW, X, eX, b6, Y, b7, b8, eY, aj, eZ, b9, e0, e1, h, ca int32
	var cb, e2, e3, t, cc, cd, e4, e5, ce, ak, cf, e6, cg, e7, e8, e9 int32
	var aC, al, ch, ci, cj, ck, cl, cm, fa, cn, fb, fc, n, fd, co, fe int32
	var cp, ff, fg, z, cq, aD, cr, cs, ct, cu, fh, fi, fj, fk, A, cv int32
	var cw, cx, cy, fl, cz, fm, cA, fn, fo, N, cB, cC, cD, cE, cF, cG int32
	var cH, cI, fp, cJ, fq, cK, fr, fs, Q, ft, fu, B, cL, cM, cN, cO int32
	var cP, am, cQ, fv, fw, cR, cS, cT, cU, cV, cW, cX, R, F, cY, cZ int32
	var fx, c0, fy, c1, fz, fA, c2, c3, c4, an, ao, ap, aq, o, p, q int32
	var r, c5, c6, Z, aa, ab, C, D, E, c7, c8, S, T, G, H, c9 int32
	var da, i, db, fB, aE, ar, dc, dd, I, as, de, df, dg, dh, at, fC int32
	var fD, fE, di, ac int32
	var fF, fG, fH, dj, dk int64
	var fI float64
	_, _ = dr, fE
	aF = 0
	dl = m.G0
	c = dl - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	dm = m.G1
	fF = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fF
	if l3 == aF {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto e
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 8028
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at + 107899
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, at+107279, c)
	a = m.M
e:
	di = m.G1
	Fn1193(m, di+7997, 495, di+2429)
	a = m.M
	ac = 0
i:
	m.G0 = c + 64
	return ac
al:
	if J == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
s:
	aw = 0
	f = m.Env.PyList_New(m, aw)
	a = m.M
	if f == aw {
		goto am
	}
b:
	ds = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aJ == 0 {
		goto an
	}
	du = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, aI)
	a = m.M
	s = du
ao:
	if s != 0 {
		goto ap
	}
	i = 504
a:
	db = m.G1
	Fn1193(m, db+7997, i, db+2429)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = fB
	ar = 0
aq:
	if 1073741823 < aE {
		I = ar
		goto j
	}
	dc = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		I = ar
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = ar
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if as == 0 {
		ac = I
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		ac = I
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		ac = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ac = I
	goto i
u:
	if l2 != 1 {
		goto ak
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	b = ae
	goto s
v:
	dn = m.G1
	do = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, au, dn+8028)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if do < 0 {
		goto al
	}
	if l2 != 0 {
		b = J
		goto s
	}
	if J != 0 {
		b = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad + 8028
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad + 107899
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ad+107279, c+32)
	a = m.M
	goto e
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	goto v
am:
	dd = m.G1
	Fn1193(m, dd+7997, 502, dd+2429)
	a = m.M
	I = aw
	goto j
f:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c9 {
		i = H
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	if da != 0 {
		i = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	goto a
g:
	if S == 0 {
		i = T
		goto a
	}
	G = S
	H = T
	goto f
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		S = C
		T = E
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		S = C
		T = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	S = C
	T = E
	goto g
k:
	if aa == 0 {
		S = Z
		T = ab
		goto g
	}
	C = Z
	D = aa
	E = ab
	goto d
c:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Z = o
	aa = q
	ab = r
	goto k
at:
	o = 0
	p = ao
	q = ap
	r = aq
	goto c
an:
	dv = m.Env.PyObject_GetAttr(m, b, aI)
	a = m.M
	s = dv
	goto ao
ap:
	dw = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[2])))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if aL == 0 {
		goto au
	}
	dy = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	K = dy
av:
	af = 504
	ax = 0
	if K != 0 {
		goto aw
	}
	o = ax
	p = s
	q = 0
	r = af
	goto c
au:
	dz = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	K = dz
	goto av
aw:
	aM = m.Env.PyObject_Size(m, K)
	a = m.M
	if aM == -1 {
		o = ax
		p = s
		q = K
		r = af
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	O = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if O == 0 {
		o = ax
		p = s
		q = 0
		r = af
		goto c
	}
	aP = 0
	aQ = Fn1263(m, s, O)
	a = m.M
	if aQ < aP {
		o = aP
		p = s
		q = O
		r = af
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	if aQ == 0 {
		goto z
	}
	dA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[2])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aW == 0 {
		goto ax
	}
	dC = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	j = dC
ay:
	if j != 0 {
		goto az
	}
	i = 505
	goto a
l:
	goto at
m:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto b
t:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto A
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	fx = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if c1 == 0 {
		goto aA
	}
	fz = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, b, c0, F)
	a = m.M
	c2 = fz
aB:
	if 0 <= c2 {
		goto aC
	}
	G = F
	H = 506
	goto f
h:
	if R != 0 {
		F = R
		goto t
	}
	ao = g
	ap = 0
	aq = 506
	goto l
B:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto b
	}
	an = x
	goto m
C:
	o = h
	p = t
	q = cV
	r = 510
	goto c
D:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto b
	}
	an = B
	goto m
z:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR <= 1073741823 {
		goto aD
	}
	I = f
	goto j
ax:
	dD = m.Env.PyObject_GetAttr(m, b, aV)
	a = m.M
	j = dD
	goto ay
az:
	dE = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if aY == 0 {
		goto aE
	}
	dG = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	u = dG
aF:
	if u != 0 {
		goto aG
	}
	C = 0
	D = j
	E = 505
	goto d
aE:
	dH = m.Env.PyObject_GetAttr(m, b, aX)
	a = m.M
	u = dH
	goto aF
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto E
	}
	dI = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, j, u)
	a = m.M
	v = dI
F:
	if v != 0 {
		goto aH
	}
	ao = u
	ap = j
	aq = 505
	goto l
E:
	if a0 == 0 {
		goto aI
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dJ != 0 {
		dK = Fn1275(m, j, u)
		a = m.M
		v = dK
		goto F
	}
aI:
	dL = Fn1276(m, j, u)
	a = m.M
	v = dL
	goto F
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dM = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[3])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if a8 == 0 {
		goto aJ
	}
	dO = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	L = dO
aK:
	if L != 0 {
		goto aL
	}
	G = v
	H = 505
	goto f
aJ:
	dP = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	L = dP
	goto aK
aL:
	ay = 0
	a9 = m.Env.PySequence_Contains(m, L, v)
	a = m.M
	if !(ay <= a9) {
		o = v
		p = L
		q = ay
		r = 505
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if a9 != 1 {
		goto aM
	}
	dR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	if ag == 0 {
		goto aN
	}
	dS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, be)
	a = m.M
	g = dS
aO:
	if g != 0 {
		goto aP
	}
	i = 506
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if ah == 0 {
		goto aQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 1
aR:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bI
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, ev, c+56, int32(-2147483647), bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
L:
	if x != 0 {
		goto aS
	}
	i = 508
	goto a
aT:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bh != 0 {
		goto aU
	}
	bE = bD
aV:
	et = m.Env.PyLong_FromLong(m, bE+1)
	a = m.M
	R = et
	goto h
aM:
	d4 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
	if ag == 0 {
		goto aW
	}
	d5 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	k = d5
aX:
	if k != 0 {
		goto aY
	}
	i = 507
	goto a
aN:
	dT = m.Env.PyObject_GetAttr(m, b, be)
	a = m.M
	g = dT
	goto aO
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G27
	dV = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[5])))
	if bf != dU {
		goto aZ
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az&1 == 0 {
		goto a0
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		F = P
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
	F = P
	goto t
aZ:
	d1 = m.G25
	if bf != d1 {
		goto a1
	}
	fI = *(*float64)(unsafe.Add(a, uint32(g)+8))
	d2 = m.Env.PyFloat_FromDouble(m, base.F64_add(fI, float64(1)))
	a = m.M
	R = d2
	goto h
a0:
	bh = az & 2
	bi = int32(uint32(az) >> 3)
	if bi == 1 {
		goto aT
	}
	if bi != 2 {
		goto a2
	}
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	dj = fG<<30 | fH
	if bh != 0 {
		goto a3
	}
	dk = dj
a4:
	dW = m.Env.PyLong_FromLongLong(m, dk+1)
	a = m.M
	R = dW
	goto h
a2:
	dX = m.G27
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	R = d0
	goto h
a3:
	dk = 0 - dj
	goto a4
a1:
	d3 = m.Env.PyNumber_InPlaceAdd(m, g, P)
	a = m.M
	R = d3
	goto h
aW:
	d6 = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	k = d6
	goto aX
aY:
	d7 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bl == 0 {
		goto a5
	}
	d9 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, b, bk)
	a = m.M
	w = d9
a6:
	if w != 0 {
		goto a7
	}
	G = k
	H = 507
	goto f
a5:
	ea = m.Env.PyObject_GetAttr(m, b, bk)
	a = m.M
	w = ea
	goto a6
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	if bo == 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto M
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, k, w)
	a = m.M
	d = eb
N:
	if d != 0 {
		goto a8
	}
	o = k
	p = w
	q = ay
	r = 507
	goto c
M:
	if bn == 0 {
		goto a9
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if ec != 0 {
		ed = Fn1275(m, k, w)
		a = m.M
		d = ed
		goto N
	}
a9:
	ee = Fn1276(m, k, w)
	a = m.M
	d = ee
	goto N
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	bu = 1
	ef = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[6])))
	if d == bv {
		ah = bu
		goto n
	}
	eg = m.G5
	if d == eg {
		goto Q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = m.G33
	if eh != ei {
		goto ba
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != 1 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = U & 32
	bw = int32(uint32(U)>>2) & 7
	if bw == 1 {
		goto bb
	}
	if bw != 2 {
		goto bc
	}
	if aA == 0 {
		goto bd
	}
	if U&64 != 0 {
		goto be
	}
	bx = 28
bf:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(d+bx))))
	V = ek
o:
	if V == 34 {
		ah = bu
		goto n
	}
Q:
	ah = 0
	goto n
ba:
	bB = 0
	es = m.Env.PyObject_RichCompare(m, d, bv, int32(2))
	a = m.M
	bC = Fn1252(m, es)
	a = m.M
	if bB <= bC {
		ah = bC
		goto n
	}
	Z = bB
	aa = d
	ab = 507
	goto k
bc:
	if aA == 0 {
		goto bg
	}
	if U&64 != 0 {
		goto bh
	}
	bz = 28
bi:
	bA = d + bz
bj:
	er = *(*int32)(unsafe.Add(a, uint32(bA)))
	V = er
	goto o
bd:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo))))
	V = ep
	goto o
bb:
	if aA == 0 {
		goto bk
	}
	if U&64 != 0 {
		goto bl
	}
	by = 28
bm:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d+by))))
	V = el
	goto o
be:
	bx = 20
	goto bf
bk:
	em = *(*int32)(unsafe.Add(a, uint32(d)+28))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	V = en
	goto o
bl:
	by = 20
	goto bm
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = eq
	goto bj
bh:
	bz = 20
	goto bi
aU:
	bE = 0 - bD
	goto aV
aQ:
	ey = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[2])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bO == 0 {
		goto bn
	}
	eA = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, b, bN)
	a = m.M
	l = eA
bo:
	if l != 0 {
		goto bp
	}
	i = 509
	goto a
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bL <= ai {
		goto R
	}
	if ai <= bL>>1 {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai + 1
	ew = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+ai<<2))) = x
	goto B
R:
	ex = m.Env.PyList_Append(m, f, x)
	a = m.M
	if ex != -1 {
		goto B
	}
	C = 0
	D = x
	E = 508
	goto d
bn:
	eB = m.Env.PyObject_GetAttr(m, b, bN)
	a = m.M
	l = eB
	goto bo
bp:
	eC = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bQ == 0 {
		goto br
	}
	eE = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, b, bP)
	a = m.M
	y = eE
bs:
	if y != 0 {
		goto bt
	}
	C = 0
	D = l
	E = 509
	goto d
br:
	eF = m.Env.PyObject_GetAttr(m, b, bP)
	a = m.M
	y = eF
	goto bs
bt:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bT == 0 {
		goto S
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto S
	}
	eG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	e = eG
T:
	if e != 0 {
		goto bu
	}
	ao = y
	ap = l
	aq = 509
	goto l
S:
	if bS == 0 {
		goto bv
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if eH != 0 {
		eI = Fn1275(m, l, y)
		a = m.M
		e = eI
		goto T
	}
bv:
	eJ = Fn1276(m, l, y)
	a = m.M
	e = eJ
	goto T
bu:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	bZ = 1
	eK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[7])))
	if e == b0 {
		Y = bZ
		goto p
	}
	eL = m.G5
	if e != eL {
		goto bw
	}
	Y = 0
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if Y == 0 {
		goto bx
	}
	eZ = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[8])))
	if aj == 0 {
		goto by
	}
	e0 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, b9)
	a = m.M
	h = e0
bz:
	if h != 0 {
		goto bA
	}
	i = 510
	goto a
bw:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G33
	if eM != eN {
		goto bB
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eO != 1 {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = W & 32
	b1 = int32(uint32(W)>>2) & 7
	if b1 == 1 {
		goto bD
	}
	if b1 != 2 {
		goto bE
	}
	if aB == 0 {
		goto bF
	}
	if W&64 != 0 {
		goto bG
	}
	b2 = 28
bH:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(e+b2))))
	X = eP
q:
	if X == 40 {
		Y = bZ
		goto p
	}
bC:
	Y = 0
	goto p
bB:
	eX = m.Env.PyObject_RichCompare(m, e, b0, int32(2))
	a = m.M
	b6 = Fn1252(m, eX)
	a = m.M
	if b6 < 0 {
		S = e
		T = 509
		goto g
	}
	Y = b6
	goto p
bE:
	if aB == 0 {
		goto bI
	}
	if W&64 != 0 {
		goto bJ
	}
	b4 = 28
bK:
	b5 = e + b4
bL:
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	X = eW
	goto q
bF:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	X = eU
	goto q
bD:
	if aB == 0 {
		goto bM
	}
	if W&64 != 0 {
		goto bN
	}
	b3 = 28
bO:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+b3))))
	X = eQ
	goto q
bG:
	b2 = 20
	goto bH
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	X = eS
	goto q
bN:
	b3 = 20
	goto bO
bI:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = eV
	goto bL
bJ:
	b4 = 20
	goto bK
bx:
	fa = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[2])))
	if aj == 0 {
		goto bP
	}
	fb = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, cn)
	a = m.M
	n = fb
bQ:
	if n != 0 {
		goto bR
	}
	i = 511
	goto a
by:
	e1 = m.Env.PyObject_GetAttr(m, b, b9)
	a = m.M
	h = e1
	goto bz
bA:
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ca {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ca + 1
bS:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cb
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, e3, c+56, int32(-2147483647), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		goto X
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if t == 0 {
		G = h
		H = 510
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e5 = m.G11
	if e4 != e5 {
		goto bT
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ce <= ak {
		goto Y
	}
	if ak <= ce>>1 {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cf + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(e6+ak<<2))) = t
r:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto b
	}
	an = t
	goto m
bT:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	aC = 0
	al = m.Env.PyObject_VectorcallMethod(m, e9, c+56, int32(-2147483646), aC)
	a = m.M
	if al == aC {
		cV = aC
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto r
Y:
	cg = 0
	e7 = m.Env.PyList_Append(m, h, t)
	a = m.M
	if cg <= e7 {
		goto r
	}
	cV = cg
	goto C
bP:
	fc = m.Env.PyObject_GetAttr(m, b, cn)
	a = m.M
	n = fc
	goto bQ
bR:
	fd = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cp == 0 {
		goto bV
	}
	ff = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, b, co)
	a = m.M
	z = ff
bW:
	cq = 511
	aD = 0
	if z == aD {
		ao = n
		ap = aD
		aq = cq
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(cr)+56))
	if ct == 0 {
		goto aa
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		goto aa
	}
	fh = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, n, z)
	a = m.M
	A = fh
ab:
	if A == 0 {
		o = z
		p = n
		q = aD
		r = cq
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[11])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cA == 0 {
		goto bX
	}
	fn = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, b, cz)
	a = m.M
	N = fn
bY:
	cB = 511
	cC = 0
	if N != 0 {
		goto bZ
	}
	C = cC
	D = A
	E = cB
	goto d
bV:
	fg = m.Env.PyObject_GetAttr(m, b, co)
	a = m.M
	z = fg
	goto bW
aa:
	if cs == 0 {
		goto b0
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if fi != 0 {
		fj = Fn1275(m, n, z)
		a = m.M
		A = fj
		goto ab
	}
b0:
	fk = Fn1276(m, n, z)
	a = m.M
	A = fk
	goto ab
bX:
	fo = m.Env.PyObject_GetAttr(m, b, cz)
	a = m.M
	N = fo
	goto bY
bZ:
	cD = m.Env.PySequence_Contains(m, N, A)
	a = m.M
	if !(0 <= cD) {
		C = N
		D = A
		E = cB
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	if cD == 1 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cI + 1
b1:
	fp = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[11])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cK == 0 {
		goto b2
	}
	fr = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, b, cJ)
	a = m.M
	Q = fr
b3:
	if Q != 0 {
		goto b4
	}
	C = cC
	D = b
	E = 514
	goto d
b2:
	fs = m.Env.PyObject_GetAttr(m, b, cJ)
	a = m.M
	Q = fs
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	B = m.Env.PyObject_VectorcallMethod(m, fu, c+56, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	if B == 0 {
		i = 514
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cP <= am {
		goto ai
	}
	if am <= cP>>1 {
		goto ai
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am + 1
	fv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fv+am<<2))) = B
	goto D
ai:
	fw = m.Env.PyList_Append(m, f, B)
	a = m.M
	if fw != -1 {
		goto D
	}
	G = B
	H = 514
	goto f
aD:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	aE = cS
	ar = f
	goto aq
aA:
	fA = m.Env.PyObject_SetAttr(m, b, c0, F)
	a = m.M
	c2 = fA
	goto aB
aC:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto b
	}
	an = F
	goto m
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bg, dS, av, bh, aK, bi, aL, bj, dT, dU, aM, bk, aN, bl int32
	var aw, dV, dW, dX, dY, dZ, bm, aO, aP, bn, d0, bo, bp, aQ, I, J int32
	var d1, d2, d3, d4, bq, d5, br, bs, j, d6, bt, d7, d8, t, bu, d9 int32
	var aR, ea, V, bv, bw, eb, ec, ed, bx, y, by, bz, bA, bB, bC, bD int32
	var bE, ee, aS, ef, W, bF, bG, eg, eh, ei, bH, ej, bI, ek, bJ, el int32
	var em, u, bK, en, aT, eo, X, bL, bM, ep, eq, er, bN, z, bO, bP int32
	var bQ, bR, bS, bT, bU, es, aU, et, Y, bV, bW, eu, ev, ew, bX, ex int32
	var bY, ey, bZ, ez, eA, v, b0, eB, aV, eC, Z, b1, b2, eD, eE, eF int32
	var b3, A, b4, b5, b6, b7, b8, b9, ca, eG, aW, eH, aa, cb, cc, eI int32
	var eJ, eK, cd, ce, cf, cg, k, eL, ch, eM, ci, eN, eO, g, cj, ck int32
	var cl, cm, eP, eQ, d, cn, aX, co, cp, cq, cr, eR, aY, eS, ab, cs int32
	var ct, eT, eU, eV, cu, l, eW, cv, eX, cw, eY, eZ, h, cx, cy, cz int32
	var e0, e1, cA, c, cB, aZ, cC, cD, cE, ac, e2, cF, e3, e4, a0, e5 int32
	var cG, cH, n, e6, e7, e8, e9, fa, ax, cI, cJ, fb, cK, fc, ad, a1 int32
	var cL, a2, cM, cN, cO, cP, ae, cQ, a3, a4, a5, fd, fe, a6, cR, ff int32
	var a7, fg, cS, cT, o, fh, fi, fj, fk, fl, ay, cU, cV, fm, fn, fo int32
	var cW, fp, fq, cX, fr, fs, ft, fu, fv, cY, fw, fx, fy, fz, cZ, p int32
	var fA, fB, fC, fD, fE, az, c0, c1, a8, a9, w, fF, fG, af, c2, aA int32
	var B, c3, fH, ba, fI, ag, c4, c5, fJ, fK, fL, c6, q, fM, c7, fN int32
	var c8, fO, fP, ah, c9, da, fQ, fR, x, fS, db, fT, dc, fU, fV, ai int32
	var dd, de, df, dg, aj, ak, al, dh, aB, aC, aD, aE, di, dj, r, fW int32
	var dk, fX, dl, fY, fZ, am, dm, dn, do, s, f0, dp, f1, dq, f2, f3 int32
	var an, dr, ds, dt, bb, bc, bd, C, K, L, N, du, dv, be, O, P int32
	var Q, R, dw, dx, dy, dz, dA, dB, D, E, S, dC, bf, ao, ap, aq int32
	var ar, dD, dE, F, G, H, dF, dG, i, dH, f, e, aF, dI, dJ, aG int32
	var dK, dL, as, aH, f4, f5, f6, aI, dM, dN, aJ, dO, dP, dQ, at, au int32
	var f7 int64
	var f8, f9, T, U float64
	_, _ = dX, f6
	dR = m.G0
	b = dR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	f7 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f7
	if l3 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto m
	}
	if av == 0 {
		goto B
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto C
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 43809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 29282
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aw+107279, b)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
s:
	dQ = m.G1
	Fn1541(m, dQ+43787, 398, dQ+1088)
	a = m.M
	at = 0
	au = b
o:
	m.G0 = au + 80
	return at
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 43809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 29282
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aH+107279, b+32)
	a = m.M
	goto m
al:
	as = I + 2
	goto h
am:
	as = I + 3
	goto h
p:
	d5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[15])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bt == 0 {
		goto an
	}
	d7 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	t = d7
ao:
	if t != 0 {
		goto ap
	}
	i = 399
c:
	dH = m.G1
	Fn1541(m, dH+43787, i, dH+1088)
	a = m.M
	f = 0
	e = b
b:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if aF == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if aG == 0 {
		at = f
		au = e
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dK {
		at = f
		au = e
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dL
	if dL != 0 {
		at = f
		au = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	at = f
	au = e
	goto o
D:
	bm = (2 - l2) & 3
	if bm == 0 {
		aQ = l2
		goto aq
	}
	aO = l2
	aP = b + 72 + l2<<2
	bn = bm
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if d0 == 0 {
		as = aO
		goto h
	}
	bo = aO + 1
	bp = bn + -1
	if bp != 0 {
		aO = bo
		aP = aP + 4
		bn = bp
		goto ar
	}
	aQ = bo
aq:
	if uint32(l2+1) < 3 {
		goto p
	}
	I = aQ
	J = b + 72 + aQ<<2
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if d1 == 0 {
		as = I
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if d2 != 0 {
		goto at
	}
	as = I + 1
	goto h
ai:
	dY = m.G1
	dZ = Fn1588(m, l3, bh, b+56, b+72, l2, av, dY+43809)
	a = m.M
	if dZ < 0 {
		goto m
	}
	goto D
B:
	if l2 != 2 {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	goto p
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	dT = m.G1
	dU = Fn1588(m, l3, bh, b+56, b+72, l2, av, dT+43809)
	a = m.M
	if dU < 0 {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto D
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto C
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if d3 == 0 {
		goto al
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if d4 == 0 {
		goto am
	}
	bq = I + 4
	if bq != 2 {
		I = bq
		J = J + 16
		goto as
	}
	goto p
an:
	d8 = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	t = d8
	goto ao
ap:
	bu = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	aR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
	ea = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aR, ea)
	a = m.M
	if V == 0 {
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		y = V
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
	y = V
E:
	by = 0
	bz = Fn1589(m, t, y)
	a = m.M
	if by <= bz {
		goto az
	}
	C = t
	K = y
	L = by
	N = 399
q:
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	be = 0
	if K == be {
		D = be
		E = L
		S = N
		goto i
	}
	O = be
	P = K
	Q = L
	R = N
u:
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dw {
		D = O
		E = Q
		S = R
		goto i
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dx
	if dx != 0 {
		D = O
		E = Q
		S = R
		goto i
	}
	dy = O
	dz = P
	dA = Q
	dB = R
aA:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	D = dy
	E = dA
	S = dB
i:
	dC = m.G1
	Fn1541(m, dC+43787, S, dC+1088)
	a = m.M
	bf = 0
	if E == bf {
		F = bf
		G = D
		H = b
		goto v
	}
	ao = bf
	ap = D
	aq = b
	ar = E
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		F = ao
		G = ap
		H = aq
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		F = ao
		G = ap
		H = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	F = ao
	G = ap
	H = aq
v:
	if G == 0 {
		f = F
		e = H
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		f = F
		e = H
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		f = F
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = F
	e = H
	goto b
w:
	C = bb
	K = bc
	L = 0
	N = bd
	goto q
H:
	bb = t
	bc = 0
	bd = 399
	goto w
ay:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aB
	}
	eb = m.G20
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bw, ec)
	a = m.M
	if ed == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bx = Fn1543(m, aR)
	a = m.M
	if bx == 0 {
		goto H
	}
	y = bx
	goto E
az:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bz == 0 {
		goto aC
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[16])))
	aS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	ef = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aS, ef)
	a = m.M
	if W == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		s = W
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
	s = W
K:
	f0 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[19])))
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if dq == 0 {
		goto aE
	}
	f2 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, s, dp)
	a = m.M
	an = f2
aF:
	if an != 0 {
		goto aG
	}
	dr = 0
	O = dr
	P = s
	Q = dr
	R = 400
	goto u
aC:
	ej = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[15])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bJ == 0 {
		goto aH
	}
	el = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, j, bI)
	a = m.M
	u = el
aI:
	if u != 0 {
		goto aJ
	}
	i = 401
	goto c
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	eg = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei != 0 {
		goto aK
	}
	i = 400
	goto c
L:
	bH = Fn1543(m, aS)
	a = m.M
	if bH != 0 {
		s = bH
		goto K
	}
	i = 400
	goto c
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aH:
	em = m.Env.PyObject_GetAttr(m, j, bI)
	a = m.M
	u = em
	goto aI
aJ:
	bK = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[20])))
	eo = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, en, aT, eo)
	a = m.M
	if X == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		z = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bL + 1
	z = X
M:
	bO = 0
	bP = Fn1589(m, u, z)
	a = m.M
	if bO <= bP {
		goto aM
	}
	C = u
	K = z
	L = bO
	N = 401
	goto q
N:
	bb = u
	bc = 0
	bd = 401
	goto w
aL:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aN
	}
	ep = m.G20
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bM, eq)
	a = m.M
	if er == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bN = Fn1543(m, aT)
	a = m.M
	if bN == 0 {
		goto N
	}
	z = bN
	goto M
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if bP == 0 {
		goto aO
	}
	bU = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[16])))
	aU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[18])))
	et = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, es, aU, et)
	a = m.M
	if Y == 0 {
		goto aP
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		r = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV + 1
	r = Y
Q:
	fW = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[21])))
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dl == 0 {
		goto aQ
	}
	fY = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, r, dk)
	a = m.M
	am = fY
aR:
	if am != 0 {
		goto aS
	}
	dm = 0
	O = dm
	P = r
	Q = dm
	R = 402
	goto u
aO:
	ex = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[15])))
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bZ == 0 {
		goto aT
	}
	ez = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	v = ez
aU:
	if v != 0 {
		goto aV
	}
	i = 403
	goto c
aP:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto R
	}
	eu = m.G20
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bW, ev)
	a = m.M
	if ew != 0 {
		goto aW
	}
	i = 402
	goto c
R:
	bX = Fn1543(m, aU)
	a = m.M
	if bX != 0 {
		r = bX
		goto Q
	}
	i = 402
	goto c
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aT:
	eA = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	v = eA
	goto aU
aV:
	b0 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[16])))
	aV = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[22])))
	eC = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aV, eC)
	a = m.M
	if Z == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		A = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1 + 1
	A = Z
S:
	b4 = 0
	b5 = Fn1589(m, v, A)
	a = m.M
	if b4 <= b5 {
		goto aY
	}
	C = v
	K = A
	L = b4
	N = 403
	goto q
T:
	bb = v
	bc = 0
	bd = 403
	goto w
aX:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aZ
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b2, eE)
	a = m.M
	if eF == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b3 = Fn1543(m, aV)
	a = m.M
	if b3 == 0 {
		goto T
	}
	A = b3
	goto S
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if b5 == 0 {
		goto a0
	}
	ca = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[16])))
	aW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[18])))
	eH = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aW, eH)
	a = m.M
	if aa == 0 {
		goto a1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		k = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb + 1
	k = aa
W:
	eL = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[19])))
	eM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if ci == 0 {
		goto a2
	}
	eN = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, k, ch)
	a = m.M
	g = eN
a3:
	if g != 0 {
		goto a4
	}
	cj = 0
	aB = cj
	aC = k
	aD = cj
	aE = 404
a5:
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dj
	if dj != 0 {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dy = aB
	dz = aC
	dA = aD
	dB = aE
	goto aA
a0:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		f = ce
		e = b
		goto b
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	f = cg
	e = b
	goto b
a1:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto X
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cc, eJ)
	a = m.M
	if eK != 0 {
		goto a6
	}
	i = 404
	goto c
X:
	cd = Fn1543(m, aW)
	a = m.M
	if cd != 0 {
		k = cd
		goto W
	}
	i = 404
	goto c
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a2:
	eO = m.Env.PyObject_GetAttr(m, k, ch)
	a = m.M
	g = eO
	goto a3
a4:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto x
	}
	aX = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		cp = aX
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto x
	}
	cp = co
a8:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if d == 0 {
		i = 404
		goto c
	}
	cr = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[16])))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	eS = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aY, eS)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		l = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
	l = ab
Z:
	eW = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[21])))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cw == 0 {
		goto ba
	}
	eY = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	h = eY
bb:
	if h != 0 {
		goto bc
	}
	C = l
	K = 0
	L = d
	N = 405
	goto q
j:
	dh = m.G1
	Fn1541(m, dh+43787, al, dh+1088)
	a = m.M
	ao = 0
	ap = ak
	aq = b
	ar = d
	goto G
aa:
	ak = 0
	al = 405
	goto j
a9:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bd
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, ct, eU)
	a = m.M
	if eV == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cu = Fn1543(m, aY)
	a = m.M
	if cu == 0 {
		goto aa
	}
	l = cu
	goto Z
ba:
	eZ = m.Env.PyObject_GetAttr(m, l, cv)
	a = m.M
	h = eZ
	goto bb
bc:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cz + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cA = 0
	c = m.Env.PyObject_VectorcallMethod(m, e1, b+56, int32(-2147483646), cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto y
	}
	aZ = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		cD = aZ
		goto bf
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC
bf:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		ak = cA
		al = 405
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = m.G25
	if ac != e2 {
		goto bg
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G25
	if cF != e3 {
		goto bh
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(f8, f9) == 0 {
		goto a
	}
d:
	c3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[16])))
	ba = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[18])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if ag == 0 {
		goto bi
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		q = ag
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c4 + 1
	q = ag
ac:
	fM = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[19])))
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if c8 == 0 {
		goto bj
	}
	fO = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, q, c7)
	a = m.M
	ah = fO
bk:
	if ah != 0 {
		goto bl
	}
	O = c
	P = q
	Q = d
	R = 407
	goto u
k:
	ak = c
	al = 406
	goto j
l:
	ao = aj
	ap = c
	aq = b
	ar = d
	goto G
ad:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	aj = df
	goto l
a:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[18])))
	x = Fn1536(m, fR)
	a = m.M
	if x != 0 {
		goto bm
	}
	ak = c
	al = 409
	goto j
e:
	if B == 0 {
		goto a
	}
	goto d
r:
	B = int32(uint32(aA) >> 31)
	goto e
z:
	if af == 0 {
		goto a
	}
	if ad&2 != 0 {
		goto bn
	}
	c2 = af
bo:
	aA = c2
	goto r
bp:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = fF - fG
	goto z
f:
	if w < 0 {
		goto k
	}
	B = w
	goto e
A:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	w = a8
	goto f
g:
	cZ = 0
	p = m.Env.PyObject_RichCompare(m, d, c, cZ)
	a = m.M
	if p == cZ {
		goto k
	}
	fA = m.G26
	if p == fA {
		goto ae
	}
	fB = m.G14
	if p == fB {
		goto ae
	}
	fC = m.G5
	if p != fC {
		goto bq
	}
ae:
	fD = m.G26
	az = base.B2i32(p == fD)
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		w = az
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		w = az
		goto f
	}
	a8 = az
	a9 = p
	goto A
bg:
	fb = m.G27
	if ac != fb {
		goto bs
	}
	if d == c {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G27
	if cK != fc {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad != a1 {
		goto bu
	}
	ae = int32(uint32(ad) >> 3)
bv:
	if ae == 0 {
		goto a
	}
	if ae == 1 {
		goto bp
	}
	cQ = ae<<2 + 8
	a3 = d + cQ
	a4 = c + cQ
	a5 = ae
bw:
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = fd - fe
	if uint32(a5) < 2 {
		af = a6
		goto z
	}
	cR = -4
	if a6 == 0 {
		a3 = a3 + cR
		a4 = a4 + cR
		a5 = a5 + -1
		goto bw
	}
	af = a6
	goto z
bh:
	e4 = m.G27
	if cF != e4 {
		goto g
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto bx
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(T, base.F64_convert_i32_s(e5*(1-a0&3))) == 0 {
		goto a
	}
	goto d
bx:
	if uint64(base.I64_reinterpret_f64(T)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_lt(T, float64(0)) == 0 {
		goto a
	}
	goto d
by:
	cG = a0 & 3
	if base.F64_ge(T, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(cG) {
		goto a
	}
	if base.F64_lt(T, float64(1.073741824e+09)) != 0 {
		goto d
	}
bA:
	cH = 0
	n = m.Env.PyObject_RichCompare(m, d, c, cH)
	a = m.M
	if n == cH {
		goto k
	}
	e6 = m.G26
	if n == e6 {
		goto af
	}
	e7 = m.G14
	if n == e7 {
		goto af
	}
	e8 = m.G5
	if n != e8 {
		goto bB
	}
af:
	e9 = m.G26
	ax = base.B2i32(n == e9)
bC:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		w = ax
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ == 0 {
		a8 = ax
		a9 = n
		goto A
	}
	w = ax
	goto f
bz:
	if cG == 0 {
		goto d
	}
	if base.F64_gt(T, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	fa = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ax = fa
	goto bC
bs:
	fm = m.G33
	if ac != fm {
		goto bD
	}
	if d == c {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G33
	if fn != fo {
		goto g
	}
	cW = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if cW != -1 {
		goto bE
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto k
	}
bE:
	B = int32(uint32(cW) >> 31)
	goto e
bt:
	ff = m.G25
	if cK != ff {
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a7) {
		goto bF
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(U, base.F64_convert_i32_s(fg*(1-a7&3))) != 0 {
		goto d
	}
	goto a
bu:
	cL = 3
	a2 = ad & cL
	cM = a1 & cL
	if !(uint32(a2) <= uint32(cM)) {
		aA = -1
		goto r
	}
	if !(uint32(cM) <= uint32(a2)) {
		aA = 1
		goto r
	}
	cN = 3
	cO = int32(uint32(ad) >> (uint(cN) % 32))
	cP = (cO - int32(uint32(a1)>>(uint(cN)%32))) * (1 - a2)
	if cP != 0 {
		aA = cP
		goto r
	}
	ae = cO
	goto bv
bF:
	if uint64(base.I64_reinterpret_f64(U)<<1) < 18437736874454810624 {
		goto bG
	}
	if base.F64_gt(U, float64(0)) == 0 {
		goto a
	}
	goto d
bG:
	cS = a7 & 3
	if base.F64_ge(U, float64(0)) == 0 {
		goto bH
	}
	if 1 < uint32(cS) {
		goto d
	}
	if base.F64_lt(U, float64(1.073741824e+09)) != 0 {
		goto a
	}
bI:
	cT = 0
	o = m.Env.PyObject_RichCompare(m, d, c, cT)
	a = m.M
	if o == cT {
		goto k
	}
	fh = m.G26
	if o == fh {
		goto ag
	}
	fi = m.G14
	if o == fi {
		goto ag
	}
	fj = m.G5
	if o != fj {
		goto bJ
	}
ag:
	fk = m.G26
	ay = base.B2i32(o == fk)
bK:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		w = ay
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV == 0 {
		a8 = ay
		a9 = o
		goto A
	}
	w = ay
	goto f
bH:
	if cS == 0 {
		goto a
	}
	if base.F64_gt(U, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bI
bJ:
	fl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ay = fl
	goto bK
bD:
	fq = m.G42
	if ac != fq {
		goto bL
	}
	if d == c {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = m.G42
	if cX != fr {
		goto bM
	}
	fs = Fn1637(m, d, c)
	a = m.M
	B = fs
	goto e
bL:
	fv = m.G38
	if ac != fv {
		goto g
	}
	if d == c {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G38
	if cY != fw {
		goto bN
	}
	fx = Fn1639(m, d, c)
	a = m.M
	B = fx
	goto e
bM:
	ft = m.G38
	if cX != ft {
		goto g
	}
	fu = Fn1638(m, d, c)
	a = m.M
	B = fu
	goto e
bN:
	fy = m.G42
	if cY != fy {
		goto g
	}
	fz = Fn1640(m, d, c)
	a = m.M
	B = fz
	goto e
bq:
	fE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	az = fE
	goto br
bn:
	c2 = 0 - af
	goto bo
ah:
	ak = c
	al = 407
	goto j
bi:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bO
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c5, fK)
	a = m.M
	if fL == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c6 = Fn1543(m, ba)
	a = m.M
	if c6 == 0 {
		goto ah
	}
	q = c6
	goto ac
bj:
	fP = m.Env.PyObject_GetAttr(m, q, c7)
	a = m.M
	ah = fP
	goto bk
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		aj = ah
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da == 0 {
		df = ah
		dg = q
		goto ad
	}
	aj = ah
	goto l
bm:
	fS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[21])))
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if dc == 0 {
		goto bP
	}
	fU = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, x, db)
	a = m.M
	ai = fU
bQ:
	if ai != 0 {
		goto bR
	}
	aB = c
	aC = x
	aD = d
	aE = 409
	goto a5
bP:
	fV = m.Env.PyObject_GetAttr(m, x, db)
	a = m.M
	ai = fV
	goto bQ
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		aj = ai
		goto l
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		aj = ai
		goto l
	}
	df = ai
	dg = x
	goto ad
aQ:
	fZ = m.Env.PyObject_GetAttr(m, r, dk)
	a = m.M
	am = fZ
	goto aR
aS:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		f = am
		e = b
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		f = am
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = am
	e = b
	goto b
aE:
	f3 = m.Env.PyObject_GetAttr(m, s, dp)
	a = m.M
	an = f3
	goto aF
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		f = an
		e = b
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		f = an
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = an
	e = b
	goto b
}
func Fn3987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, eu, b, ev, bh, bi, bN, bj, ew, ex, V, aT, ey, ez, eA, aU int32
	var bO, ap, bP, aV, bQ, eB, bR, bS, aC, eC, aW, eD, eE, eF, bT, bU int32
	var bk, eG, bV, bW, bX, bY, bZ, b0, c, b1, eH, aX, eI, b2, eJ, b3 int32
	var eK, eL, h, eM, eN, eO, eP, bl, b4, b5, y, b6, b7, b8, z, b9 int32
	var ca, eQ, eR, eS, aY, cb, eT, eU, eV, aD, eW, eX, eY, eZ, A, aE int32
	var B, cc, e0, aZ, e1, cd, e2, ce, e3, e4, W, e5, e6, X, cf, e7 int32
	var e8, a0, cg, ch, ci, cj, ck, cl, cm, bm, bn, cn, Y, co, cp, d int32
	var e9, cq, bo, fa, cr, fb, fc, i, cs, fd, fe, ff, fg, ct, cu, cv int32
	var cw, cx, fh, cy, bp, fi, cz, fj, fk, j, fl, fm, fn, fo, cA, cB int32
	var cC, cD, cE, k, cF, bq, cG, fp, fq, fr, a1, cH, fs, ft, fu, aF int32
	var fv, fw, fx, fy, e, aG, C, cI, fz, a2, fA, cJ, fB, cK, fC, fD int32
	var Z, fE, fF, aa, cL, fG, fH, a3, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, fI, cX, br, fJ, cY, fK, fL, l, fM, fN, fO, fP, cZ int32
	var c0, c1, c2, c3, n, c4, bs, c5, fQ, fR, fS, c6, c7, fT, fU, fV int32
	var bt, aH, fW, fX, fY, fZ, N, aI, D, c8, f0, a4, f1, c9, f2, da int32
	var f3, f4, ab, f5, f6, ac, db, f7, f8, a5, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, bu, bv, bw, bx, ad, ae, af, ag, by int32
	var dp, dq, a6, a7, a8, a9, dr, f, g, f9, ds, bz, ga, dt, gb, gc int32
	var o, du, gd, ge, gf, gg, dv, dw, dx, dy, dz, gh, dA, bA, gi, dB int32
	var gj, gk, p, gl, gm, gn, gp, dC, dD, dE, dF, dG, q, dH, bB, dI int32
	var gq, gr, gs, ba, dJ, gt, gu, gv, aJ, gw, gx, gy, gz, E, aK, F int32
	var dK, gA, bb, gB, dL, gC, dM, gD, gE, ah, gF, gG, ai, dN, gH, gI int32
	var bc, dO, dP, dQ, dR, dS, dT, dU, bC, bD, dV, dW, dX, aq, dY, dZ int32
	var d0, bE, bF, d1, d2, aL, aM, aN, aO, aP, aQ, bG, bH, bI, d3, bJ int32
	var d4, d5, d6, d7, d8, d9, ea, r, s, t, u, v, w, x, bK, eb int32
	var ec, O, P, Q, R, S, T, U, ed, ee, ar, as, at, au, av, aw int32
	var aj, ak, al, am, an, ao, ef, eg, bd, be, bf, bL, G, H, I, J int32
	var K, L, eh, ax, aR, ay, az, aA, aB, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, bg, es, et, aS int32
	var gJ int64
	_, _, _ = eA, eC, eF
	bM = 0
	eu = m.G0
	b = eu - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	ev = m.G1
	gJ = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gJ
	if l3 == bM {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto c
	}
	if bh == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 45381
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW + 107899
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aW+107279, b)
	a = m.M
c:
	b0 = m.G1
	Fn3811(m, b0+45352, 1152, b0+1634)
	a = m.M
	aS = 0
j:
	m.G0 = b + 80
	return aS
n:
	if aA == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	if ax == 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	if aB == 0 {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if az == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ep
	if ep != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		aS = ay
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < es {
		aS = ay
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = et
	if et != 0 {
		aS = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aS = ay
	goto j
a:
	eh = m.G1
	Fn3811(m, eh+45352, L, eh+1634)
	a = m.M
	ax = G
	aR = H
	ay = 0
	az = I
	aA = J
	aB = K
	goto n
k:
	bL = 0
	G = bd
	H = be
	I = bL
	J = bL
	K = bL
	L = bf
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		aX = ap
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b1 + 1
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = eH
am:
	eI = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[27])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b3 == 0 {
		goto an
	}
	eK = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aX, b2)
	a = m.M
	h = eK
ao:
	if h != 0 {
		goto ap
	}
	bd = 0
	be = c
	bf = 1153
	goto k
D:
	bk = 0
	eG = *(*int32)(unsafe.Add(a, uint32(aV)+152))
	bV = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, aV, bk)
	a = m.M
	if bV != 0 {
		c = bV
		goto C
	}
	bW = 1152
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		bd = bk
		be = bX
		bf = bW
		goto k
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	bd = bk
	be = bZ
	bf = bW
	goto k
aq:
	if V == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
s:
	bP = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[25])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[26])))
	if bQ < 1 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if eB != 12 {
		goto D
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[26]))) = bS
	aC = *(*int32)(unsafe.Add(a, uint32(bR+943860+bS<<2)+2312))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	eC = m.Env.PyObject_Init(m, aC, aV)
	a = m.M
	m.Env.PyObject_GC_Track(m, aC)
	a = m.M
	c = aC
	goto C
z:
	if l2 != 1 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	ap = aU
	goto s
A:
	bj = 0
	ew = m.G1
	ex = Fn3972(m, l3, l1+l2<<2, b+64, bj, b+60, l2, bh, ew+45381, bj)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ex < bj {
		goto aq
	}
	if l2 != 0 {
		ap = V
		goto s
	}
	if V != 0 {
		ap = V
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 45381
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 107899
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, aT+107279, b+32)
	a = m.M
	goto c
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	goto A
an:
	eL = m.Env.PyObject_GetAttr(m, aX, b2)
	a = m.M
	h = eL
	goto ao
ap:
	eM = m.G26
	if h == eM {
		goto E
	}
	eN = m.G14
	if h == eN {
		goto E
	}
	eO = m.G5
	if h != eO {
		goto at
	}
E:
	eP = m.G26
	b6 = base.B2i32(h == eP)
au:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto F
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if b6 != 0 {
		goto av
	}
	d = 0
t:
	e9 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[27])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cr == 0 {
		goto aw
	}
	fb = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, bo, cq)
	a = m.M
	i = fb
ax:
	cs = 1168
	if i == 0 {
		bG = cs
		goto G
	}
	fd = m.G26
	if i == fd {
		goto H
	}
	fe = m.G14
	if i == fe {
		goto H
	}
	ff = m.G5
	if i != ff {
		goto ay
	}
H:
	fg = m.G26
	cv = base.B2i32(i == fg)
az:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if cv == 0 {
		goto J
	}
	fh = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[32])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cz == 0 {
		goto aA
	}
	fj = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, bp, cy)
	a = m.M
	j = fj
aB:
	if j == 0 {
		bG = cs
		goto G
	}
	fl = m.G26
	if j == fl {
		goto K
	}
	fm = m.G14
	if j == fm {
		goto K
	}
	fn = m.G5
	if j != fn {
		goto aC
	}
K:
	fo = m.G26
	cC = base.B2i32(j == fo)
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if cC == 0 {
		goto J
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aE
	}
	bG = 1170
G:
	bH = 0
	bI = bG
M:
	d3 = 0
	G = bH
	H = c
	I = d3
	J = d
	K = d3
	L = bI
	goto a
d:
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		G = aj
		H = c
		I = ak
		J = al
		K = am
		L = an
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		G = aj
		H = c
		I = ak
		J = al
		K = am
		L = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	G = aj
	H = c
	I = ak
	J = al
	K = am
	L = an
	goto a
e:
	if aw == 0 {
		G = ar
		H = c
		I = as
		J = at
		K = au
		L = av
		goto a
	}
	aj = ar
	ak = as
	al = at
	am = au
	an = av
	ao = aw
	goto d
f:
	if T == 0 {
		ar = O
		as = P
		at = Q
		au = R
		av = S
		aw = U
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ed {
		ar = O
		as = P
		at = Q
		au = R
		av = S
		aw = U
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ee
	if ee != 0 {
		ar = O
		as = P
		at = Q
		au = R
		av = S
		aw = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ar = O
	as = P
	at = Q
	au = R
	av = S
	aw = U
	goto e
b:
	bK = 0
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		U = bK
		goto f
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		U = bK
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = r
	P = t
	Q = u
	R = v
	S = w
	T = x
	U = bK
	goto f
N:
	ea = 0
	r = ea
	s = d5
	t = d6
	u = d7
	v = ea
	w = d8
	x = d9
	goto b
u:
	d4 = 0
	d5 = z
	d6 = d4
	d7 = d4
	d8 = 1155
	d9 = bJ
	goto N
g:
	O = aL
	P = aM
	Q = aN
	R = aO
	S = aP
	T = aQ
	U = 0
	goto f
at:
	bl = 0
	b4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bl <= b4 {
		b6 = b4
		goto au
	}
	b5 = 1153
	y = 0
	if h == y {
		aL = bl
		aM = y
		aN = y
		aO = y
		aP = b5
		aQ = y
		goto g
	}
	r = bl
	s = h
	t = y
	u = y
	v = y
	w = b5
	x = y
	goto b
av:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		bd = 0
		be = c
		bf = 1155
		goto k
	}
	b9 = 0
	ca = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[28])))
	eR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[29])))
	eS = m.Env.PyDict_SetItem(m, z, eQ, eR)
	a = m.M
	if eS < b9 {
		bJ = b9
		goto u
	}
	aY = 0
	cb = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[30])))
	eU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[31])))
	eV = m.Env.PyDict_SetItem(m, z, eT, eU)
	a = m.M
	if eV < aY {
		bJ = aY
		goto u
	}
	aD = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[33])))
	eX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[34])))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[35])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[36])))
	A = Fn3795(m, aD+766528, 8, eW, c, eX, eY, eZ)
	a = m.M
	if A == 0 {
		bJ = aY
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = z
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	if aE == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		aZ = B
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cc + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = e0
aF:
	e1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[27])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if ce == 0 {
		goto aG
	}
	e3 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, aZ, cd)
	a = m.M
	W = e3
aH:
	if W != 0 {
		goto aI
	}
	d5 = B
	d6 = 0
	d7 = A
	d8 = 1167
	d9 = aY
	goto N
aG:
	e4 = m.Env.PyObject_GetAttr(m, aZ, cd)
	a = m.M
	W = e4
	goto aH
aI:
	e5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	e6 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[37])))
	if X != 0 {
		goto aJ
	}
	bm = B
	bn = W
aK:
	cn = 1167
	Y = 0
	if bm == Y {
		aL = Y
		aM = Y
		aN = A
		aO = Y
		aP = cn
		aQ = bn
		goto g
	}
	r = Y
	s = bm
	t = Y
	u = A
	v = Y
	w = cn
	x = bn
	goto b
aL:
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		d = A
		goto t
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cp
	if cp != 0 {
		d = A
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	d = A
	goto t
aJ:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cf + 1
aM:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[38])))
	a0 = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483645), X)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	if a0 != 0 {
		goto aL
	}
	cm = 0
	bm = cm
	bn = cm
	goto aK
aw:
	fc = m.Env.PyObject_GetAttr(m, bo, cq)
	a = m.M
	i = fc
	goto ax
h:
	f9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[27])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if dt == 0 {
		goto aN
	}
	gb = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, bz, ds)
	a = m.M
	o = gb
aO:
	du = 1196
	if o != 0 {
		goto aP
	}
	G = f
	H = c
	I = 0
	J = d
	K = g
	L = du
	goto a
J:
	dr = 0
	f = dr
	g = dr
	goto h
l:
	aL = a6
	aM = 0
	aN = d
	aO = a7
	aP = a8
	aQ = a9
	goto g
i:
	by = 0
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		a6 = ad
		a7 = by
		a8 = af
		a9 = ag
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dq
	if dq != 0 {
		a6 = ad
		a7 = by
		a8 = af
		a9 = ag
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	a6 = ad
	a7 = by
	a8 = af
	a9 = ag
	goto l
R:
	if bv != 0 {
		ad = bu
		ae = bv
		af = bw
		ag = bx
		goto i
	}
	a6 = bu
	a7 = 0
	a8 = bw
	a9 = bx
	goto l
S:
	bu = dn
	bv = do
	bw = 1168
	bx = 0
	goto R
ay:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cu < ct {
		dn = ct
		do = i
		goto S
	}
	cv = cu
	goto az
aA:
	fk = m.Env.PyObject_GetAttr(m, bp, cy)
	a = m.M
	j = fk
	goto aB
aC:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cB < cA {
		dn = cA
		do = j
		goto S
	}
	cC = cB
	goto aD
aE:
	cF = 0
	bq = 1170
	cG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[28])))
	fq = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[29])))
	fr = m.Env.PyDict_SetItem(m, k, fp, fq)
	a = m.M
	if !(cF <= fr) {
		ad = 0
		ae = k
		af = bq
		ag = cF
		goto i
	}
	a1 = 0
	cH = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[30])))
	ft = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[39])))
	fu = m.Env.PyDict_SetItem(m, k, fs, ft)
	a = m.M
	if !(a1 <= fu) {
		ad = 0
		ae = k
		af = bq
		ag = a1
		goto i
	}
	aF = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[40])))
	fw = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	fx = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[35])))
	fy = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	e = Fn3795(m, aF+766544, 8, fv, c, fw, fx, fy)
	a = m.M
	if e == 0 {
		ad = 0
		ae = k
		af = bq
		ag = a1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = k
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
	if aG == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		a2 = C
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cI + 1
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = fz
aQ:
	fA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[32])))
	fB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cK == 0 {
		goto aR
	}
	fC = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, a2, cJ)
	a = m.M
	Z = fC
aS:
	if Z != 0 {
		goto aT
	}
	ad = e
	ae = C
	af = 1184
	ag = a1
	goto i
aR:
	fD = m.Env.PyObject_GetAttr(m, a2, cJ)
	a = m.M
	Z = fD
	goto aS
aT:
	fE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	fF = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[37])))
	if aa != 0 {
		goto aU
	}
	cT = C
	cU = Z
aV:
	bu = e
	bv = cT
	bw = 1184
	bx = cU
	goto R
aW:
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cV {
		goto T
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cW
	if cW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
T:
	fI = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[42])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cY == 0 {
		goto aX
	}
	fK = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, br, cX)
	a = m.M
	l = fK
aY:
	if l != 0 {
		goto aZ
	}
	bH = e
	bI = 1186
	goto M
aU:
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL + 1
a0:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[38])))
	a3 = m.Env.PyObject_VectorcallMethod(m, fH, b+64, int32(-2147483645), aa)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	if a3 != 0 {
		goto aW
	}
	cS = 0
	cT = cS
	cU = cS
	goto aV
aX:
	fL = m.Env.PyObject_GetAttr(m, br, cX)
	a = m.M
	l = fL
	goto aY
aZ:
	fM = m.G26
	if l == fM {
		goto X
	}
	fN = m.G14
	if l == fN {
		goto X
	}
	fO = m.G5
	if l != fO {
		goto a1
	}
X:
	fP = m.G26
	c1 = base.B2i32(l == fP)
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto Y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if c1 != 0 {
		goto a3
	}
	f = e
	g = 0
	goto h
a1:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto a2
	}
	ar = e
	as = cZ
	at = d
	au = 0
	av = 1186
	aw = l
	goto e
a3:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		bH = e
		bI = 1188
		goto M
	}
	c4 = 0
	bs = 1188
	c5 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[28])))
	fR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[29])))
	fS = m.Env.PyDict_SetItem(m, n, fQ, fR)
	a = m.M
	if !(c4 <= fS) {
		aj = e
		ak = 0
		al = d
		am = c4
		an = bs
		ao = n
		goto d
	}
	c6 = 0
	c7 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[30])))
	fU = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[39])))
	fV = m.Env.PyDict_SetItem(m, n, fT, fU)
	a = m.M
	if !(c6 <= fV) {
		aj = e
		ak = 0
		al = d
		am = c6
		an = bs
		ao = n
		goto d
	}
	bt = 0
	aH = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[43])))
	fX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
	fY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[44])))
	N = Fn3795(m, aH+766560, 8, fW, bt, fX, fY, fZ)
	a = m.M
	if N == 0 {
		aj = e
		ak = bt
		al = d
		am = 0
		an = bs
		ao = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = n
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI + 1
	if aI == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c8 {
		a4 = D
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c8 + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = f0
a4:
	f1 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[42])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	da = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if da == 0 {
		goto a5
	}
	f3 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, a4, c9)
	a = m.M
	ab = f3
a6:
	if ab != 0 {
		goto a7
	}
	aj = e
	ak = bt
	al = d
	am = N
	an = 1192
	ao = D
	goto d
a5:
	f4 = m.Env.PyObject_GetAttr(m, a4, c9)
	a = m.M
	ab = f4
	goto a6
a7:
	f5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	f6 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[37])))
	if ac == 0 {
		dj = ab
		dk = D
		goto a8
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = db + 1
a9:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[38])))
	a5 = m.Env.PyObject_VectorcallMethod(m, f8, b+64, int32(-2147483645), ac)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto Z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	if a5 != 0 {
		goto ba
	}
	di = 0
	dj = di
	dk = di
a8:
	O = e
	P = 0
	Q = d
	R = N
	S = 1191
	T = dj
	U = dk
	goto f
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dl {
		f = e
		g = N
		goto h
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm
	if dm != 0 {
		f = e
		g = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	f = e
	g = N
	goto h
aN:
	gc = m.Env.PyObject_GetAttr(m, bz, ds)
	a = m.M
	o = gc
	goto aO
aP:
	gd = m.G26
	if o == gd {
		goto ac
	}
	ge = m.G14
	if o == ge {
		goto ac
	}
	gf = m.G5
	if o != gf {
		goto bb
	}
ac:
	gg = m.G26
	dx = base.B2i32(o == gg)
bc:
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if dx != 0 {
		goto bd
	}
	aq = 0
m:
	dY = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		ax = f
		aR = c
		ay = dY
		az = aq
		aA = d
		aB = g
		goto n
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ + 1
	ax = f
	aR = c
	ay = d0
	az = aq
	aA = d
	aB = g
	goto n
ae:
	d1 = 1196
	d2 = 0
	if bE != 0 {
		r = f
		s = bE
		t = bF
		u = d
		v = g
		w = d1
		x = d2
		goto b
	}
	aL = f
	aM = bF
	aN = d
	aO = g
	aP = d1
	aQ = d2
	goto g
bb:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dw < dv {
		bE = o
		bF = dv
		goto ae
	}
	dx = dw
	goto bc
bd:
	gh = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[45])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if dB == 0 {
		goto be
	}
	gj = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bA, dA)
	a = m.M
	p = gj
bf:
	if p != 0 {
		goto bg
	}
	G = f
	H = c
	I = 0
	J = d
	K = g
	L = du
	goto a
be:
	gk = m.Env.PyObject_GetAttr(m, bA, dA)
	a = m.M
	p = gk
	goto bf
bg:
	gl = m.G26
	if p == gl {
		goto af
	}
	gm = m.G14
	if p == gm {
		goto af
	}
	gn = m.G5
	if p != gn {
		goto bh
	}
af:
	gp = m.G26
	dE = base.B2i32(p == gp)
bi:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto ag
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if dE != 0 {
		goto bj
	}
	aq = 0
	goto m
bh:
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dD < dC {
		bE = p
		bF = dC
		goto ae
	}
	dE = dD
	goto bi
bj:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		G = f
		H = c
		I = 0
		J = d
		K = g
		L = 1198
		goto a
	}
	dH = 0
	bB = 1198
	dI = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28])))
	gr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[29])))
	gs = m.Env.PyDict_SetItem(m, q, gq, gr)
	a = m.M
	if !(dH <= gs) {
		r = f
		s = q
		t = 0
		u = d
		v = g
		w = bB
		x = dH
		goto b
	}
	ba = 0
	dJ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	gu = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[39])))
	gv = m.Env.PyDict_SetItem(m, q, gt, gu)
	a = m.M
	if !(ba <= gv) {
		r = f
		s = q
		t = 0
		u = d
		v = g
		w = bB
		x = ba
		goto b
	}
	aJ = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34])))
	gy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35])))
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47])))
	E = Fn3795(m, aJ+766576, 8, gw, c, gx, gy, gz)
	a = m.M
	if E == 0 {
		r = f
		s = q
		t = 0
		u = d
		v = g
		w = bB
		x = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = q
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	if aK == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		bb = F
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dK + 1
	gA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = gA
bk:
	gB = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[45])))
	gC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dM == 0 {
		goto bl
	}
	gD = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, bb, dL)
	a = m.M
	ah = gD
bm:
	if ah != 0 {
		goto bn
	}
	r = f
	s = F
	t = E
	u = d
	v = g
	w = 1205
	x = ba
	goto b
bl:
	gE = m.Env.PyObject_GetAttr(m, bb, dL)
	a = m.M
	ah = gE
	goto bm
bn:
	gF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	gG = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[37])))
	if ai != 0 {
		goto bo
	}
	bC = F
	bD = ah
bp:
	dV = 1205
	if bC == 0 {
		aL = f
		aM = E
		aN = d
		aO = g
		aP = dV
		aQ = bD
		goto g
	}
	r = f
	s = bC
	t = E
	u = d
	v = g
	w = dV
	x = bD
	goto b
bq:
	dW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dW {
		aq = E
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dX
	if dX != 0 {
		aq = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aq = E
	goto m
bo:
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dN + 1
br:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[38])))
	bc = m.Env.PyObject_VectorcallMethod(m, gI, b+64, int32(-2147483645), ai)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto ah
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	if bc != 0 {
		goto bq
	}
	dU = 0
	bC = dU
	bD = dU
	goto bp
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dB, b, aG, ah, aH, dC, dD, f, v, d, ai, aI, dE, dF, dG int32
	var dH, dI, aJ, aK, aj, dJ, dK, dL, dM, aL, dN, ak, dO, C, aM, aN int32
	var dP, dQ, dR, aO, T, dS, dT, dU, g, aP, dV, al, dW, D, aQ, aR int32
	var dX, dY, dZ, aS, w, d0, d1, am, an, aT, aU, aV, aW, E, aX, aY int32
	var x, aZ, h, a0, a1, a2, a3, a4, a5, d2, d3, d4, d5, a6, a7, a8 int32
	var a9, d6, ba, d7, bb, d8, d9, bc, bd, be, bf, bg, ea, ao, eb, F int32
	var bh, bi, ec, ed, ee, bj, i, bk, ef, ap, eg, G, bl, bm, eh, ei int32
	var ej, bn, y, ek, el, aq, ar, bo, bp, bq, br, H, bs, bt, z, bu int32
	var j, bv, bw, bx, by, bz, bA, em, en, eo, ep, bB, bC, bD, bE, eq int32
	var bF, er, bG, es, et, bH, bI, bJ, bK, bL, eu, as, ev, I, bM, bN int32
	var ew, ex, ey, bO, k, bP, ez, at, eA, J, bQ, bR, eB, eC, eD, bS int32
	var A, eE, eF, au, av, bT, bU, bV, bW, K, bX, bY, B, bZ, l, b0 int32
	var b1, b2, b3, b4, b5, eG, eH, eI, eJ, b6, b7, b8, b9, eK, ca, eL int32
	var cb, eM, eN, cc, cd, ce, cf, eO, eP, q, eQ, eR, L, eS, eT, aw int32
	var ax, cg, ch, ci, cj, N, ck, cl, ay, n, cm, cn, co, cp, eU, eV int32
	var eW, eX, cq, cr, cs, ct, eY, cu, eZ, cv, e0, e1, cw, cx, cy, cz int32
	var e2, e3, r, e4, e5, O, e6, e7, az, aA, cA, cB, cC, cD, P, cE int32
	var cF, aB, o, cG, cH, cI, cJ, e8, e9, fa, fb, cK, cL, cM, cN, fc int32
	var cO, fd, cP, fe, ff, cQ, cR, cS, cT, fg, fh, s, fi, fj, Q, fk int32
	var fl, aC, aD, cU, cV, cW, cX, R, cY, cZ, aE, p, c0, c1, c2, c3 int32
	var fm, fn, fo, fp, c4, c5, c6, c7, fq, c8, fr, c9, fs, ft, da, db int32
	var dc, dd, de, df, dg, U, V, dh, di, W, X, dj, dk, t, u, dl int32
	var dm, Y, Z, dn, do, aa, ab, c, dp, e, ac, dq, dr, ad, ds, dt int32
	var ae, du, dv, af, dw, dx, ag, dy, dz, dA, S int32
	var fu, fv int64
	_, _, _ = dI, dM, dU
	aF = 0
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	fu = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fv
	if l3 == aF {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	aH = 0
	dC = m.G1
	dD = Fn4926(m, l3, l1+l2<<2, b+64, b+80, aH, ah, dC+4547)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dD < aH {
		goto ag
	}
	if f != 0 {
		goto ah
	}
	ai = b + 64
q:
	aI = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 4547
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aI+97391, b+48)
	a = m.M
ag:
	if f == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	dA = m.G1
	Fn4659(m, dA+4520, 481, dA+1823)
	a = m.M
	S = 0
e:
	m.G0 = b + 96
	return S
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ds {
		goto j
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dt
	if dt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		S = e
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		S = e
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		S = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = e
	goto e
a:
	dp = m.G1
	Fn4659(m, dp+4520, c, dp+1823)
	a = m.M
	e = 0
	goto b
k:
	aP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[51])))
	al = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	dW = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dV, al, dW)
	a = m.M
	if D == 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		w = D
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ + 1
	w = D
r:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d1 = m.G32
	if d0 == d1 {
		goto aj
	}
	E = g
	aX = b + 68
	aY = -2147483646
	x = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	aZ = 0
	h = Fn4655(m, E, aX, aY, aZ)
	a = m.M
	if x == aZ {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if h != 0 {
		goto al
	}
	c = 484
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 4547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 29282
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, T+107279, b+16)
	a = m.M
	goto c
am:
	aL = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
	ak = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[53])))
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ak, dO)
	a = m.M
	if C == 0 {
		goto an
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		g = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
	g = C
	goto k
o:
	if l2 != 0 {
		goto p
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 4547
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aj+97391, b)
	a = m.M
	goto c
ah:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		ai = b + 64 | 4
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d != 0 {
		goto am
	}
	ai = b + 64 | 8
	goto q
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto u
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, aN, dQ)
	a = m.M
	if dR != 0 {
		goto ao
	}
	c = 484
	goto a
u:
	aO = Fn4666(m, ak)
	a = m.M
	if aO != 0 {
		g = aO
		goto k
	}
	c = 484
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
f:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c = aa
	goto a
v:
	dn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dn {
		c = Y
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = do
	if do != 0 {
		c = Y
		goto a
	}
	aa = Y
	ab = Z
	goto f
ai:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ap
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, aR, dY)
	a = m.M
	if dZ == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aS = Fn4666(m, al)
	a = m.M
	if aS != 0 {
		w = aS
		goto r
	}
aq:
	Y = 484
	Z = g
	goto v
aj:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
as:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = am
	aX = b + 64
	aY = 3
	x = an
	goto ak
al:
	d2 = m.G26
	if h == d2 {
		goto x
	}
	d3 = m.G14
	if h == d3 {
		goto x
	}
	d4 = m.G5
	if h != d4 {
		goto at
	}
x:
	d5 = m.G26
	a7 = base.B2i32(h == d5)
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if a7 == 0 {
		goto av
	}
	d6 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[54])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if bb == 0 {
		goto aw
	}
	d8 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, f)
	a = m.M
	bc = d8
ax:
	if 0 <= bc {
		goto ay
	}
	c = 485
	goto a
d:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dl {
		c = t
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dm
	if dm != 0 {
		c = t
		goto a
	}
	aa = t
	ab = u
	goto f
at:
	a6 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto au
	}
	t = 484
	u = h
	goto d
av:
	bg = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[51])))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[53])))
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ea, ao, eb)
	a = m.M
	if F == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		i = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh + 1
	i = F
z:
	bk = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
	eg = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ef, ap, eg)
	a = m.M
	if G == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		y = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bl + 1
	y = G
A:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	el = m.G32
	if ek == el {
		goto aB
	}
	H = i
	bs = b + 68
	bt = -2147483646
	z = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bu = 0
	j = Fn4655(m, H, bs, bt, bu)
	a = m.M
	if z == bu {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	if j != 0 {
		goto aD
	}
	c = 487
	goto a
aw:
	d9 = m.Env.PyObject_SetAttr(m, d, ba, f)
	a = m.M
	bc = d9
	goto ax
ay:
	bd = m.G26
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		e = bd
		goto b
	}
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	e = bf
	goto b
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto D
	}
	ec = m.G20
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bi, ed)
	a = m.M
	if ee != 0 {
		goto aE
	}
	c = 487
	goto a
D:
	bj = Fn4666(m, ao)
	a = m.M
	if bj != 0 {
		i = bj
		goto z
	}
	c = 487
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
E:
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		c = W
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk == 0 {
		aa = W
		ab = X
		goto f
	}
	c = W
	goto a
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aF
	}
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bm, ei)
	a = m.M
	if ej == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bn = Fn4666(m, ap)
	a = m.M
	if bn != 0 {
		y = bn
		goto A
	}
aG:
	W = 487
	X = i
	goto E
aB:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo + 1
aH:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bp + 1
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	H = aq
	bs = b + 64
	bt = 3
	z = ar
	goto aC
aD:
	em = m.G26
	if j == em {
		goto G
	}
	en = m.G14
	if j == en {
		goto G
	}
	eo = m.G5
	if j != eo {
		goto aJ
	}
G:
	ep = m.G26
	bC = base.B2i32(j == ep)
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bC == 0 {
		goto aL
	}
	eq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[56])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(er)+76))
	if bG == 0 {
		goto aM
	}
	es = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, d, bF, f)
	a = m.M
	bH = es
aN:
	if 0 <= bH {
		goto aO
	}
	c = 488
	goto a
aJ:
	bB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aK
	}
	t = 487
	u = j
	goto d
aL:
	bL = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[51])))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[53])))
	ev = *(*int32)(unsafe.Add(a, uint32(as)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eu, as, ev)
	a = m.M
	if I == 0 {
		goto aP
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		k = I
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bM + 1
	k = I
I:
	bP = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[51])))
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[57])))
	eA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, ez, at, eA)
	a = m.M
	if J == 0 {
		goto aQ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		A = J
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ + 1
	A = J
J:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = m.G32
	if eE == eF {
		goto aR
	}
	K = k
	bX = b + 68
	bY = -2147483646
	B = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	bZ = 0
	l = Fn4655(m, K, bX, bY, bZ)
	a = m.M
	if B == bZ {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	if l != 0 {
		goto aT
	}
	c = 490
	goto a
aM:
	et = m.Env.PyObject_SetAttr(m, d, bF, f)
	a = m.M
	bH = et
	goto aN
aO:
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		e = bI
		goto b
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	e = bK
	goto b
aP:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto M
	}
	ew = m.G20
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bN, ex)
	a = m.M
	if ey != 0 {
		goto aU
	}
	c = 490
	goto a
M:
	bO = Fn4666(m, as)
	a = m.M
	if bO != 0 {
		k = bO
		goto I
	}
	c = 490
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		c = U
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di == 0 {
		aa = U
		ab = V
		goto f
	}
	c = U
	goto a
aQ:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aV
	}
	eB = m.G20
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bR, eC)
	a = m.M
	if eD == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bS = Fn4666(m, at)
	a = m.M
	if bS != 0 {
		A = bS
		goto J
	}
aW:
	U = 490
	V = k
	goto N
aR:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	K = au
	bX = b + 64
	bY = 3
	B = av
	goto aS
aT:
	eG = m.G26
	if l == eG {
		goto P
	}
	eH = m.G14
	if l == eH {
		goto P
	}
	eI = m.G5
	if l != eI {
		goto aZ
	}
P:
	eJ = m.G26
	b7 = base.B2i32(l == eJ)
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if b7 == 0 {
		goto a1
	}
	eK = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[58])))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if cb == 0 {
		goto a2
	}
	eM = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, d, ca, f)
	a = m.M
	cc = eM
a3:
	if 0 <= cc {
		goto a4
	}
	c = 491
	goto a
aZ:
	b6 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto a0
	}
	t = 490
	u = l
	goto d
a1:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[53])))
	q = Fn4654(m, eP)
	a = m.M
	if q != 0 {
		goto a5
	}
	c = 493
	goto a
a2:
	eN = m.Env.PyObject_SetAttr(m, d, ca, f)
	a = m.M
	cc = eN
	goto a3
a4:
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		e = cd
		goto b
	}
	cf = m.G26
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	e = cf
	goto b
a5:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[59])))
	L = Fn4654(m, eR)
	a = m.M
	if L == 0 {
		Y = 493
		Z = q
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = m.G32
	if eS == eT {
		goto a6
	}
	N = q
	ck = b + 68
	cl = -2147483646
	ay = 0
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	n = Fn4655(m, N, ck, cl, 0)
	a = m.M
	Fn4616(m, ay)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	if n != 0 {
		goto a8
	}
	c = 493
	goto a
a6:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cg + 1
a9:
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ch {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ch + 1
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	N = aw
	ck = b + 64
	cl = 3
	ay = ax
	goto a7
a8:
	eU = m.G26
	if n == eU {
		goto U
	}
	eV = m.G14
	if n == eV {
		goto U
	}
	eW = m.G5
	if n != eW {
		goto bb
	}
U:
	eX = m.G26
	cr = base.B2i32(n == eX)
bc:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto V
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if cr == 0 {
		goto bd
	}
	eY = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[60])))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if cv == 0 {
		goto be
	}
	e0 = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, d, cu, f)
	a = m.M
	cw = e0
bf:
	if 0 <= cw {
		goto bg
	}
	c = 494
	goto a
bb:
	cq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto bc
	}
	t = 493
	u = n
	goto d
bd:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[53])))
	r = Fn4654(m, e3)
	a = m.M
	if r != 0 {
		goto bh
	}
	c = 496
	goto a
be:
	e1 = m.Env.PyObject_SetAttr(m, d, cu, f)
	a = m.M
	cw = e1
	goto bf
bg:
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		e = cx
		goto b
	}
	cz = m.G26
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	e = cz
	goto b
bh:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[61])))
	O = Fn4654(m, e5)
	a = m.M
	if O == 0 {
		W = 496
		X = r
		goto E
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e7 = m.G32
	if e6 == e7 {
		goto bi
	}
	P = r
	cE = b + 68
	cF = -2147483646
	aB = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	o = Fn4655(m, P, cE, cF, 0)
	a = m.M
	Fn4616(m, aB)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto W
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	cI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if o != 0 {
		goto bk
	}
	c = 496
	goto a
bi:
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cA + 1
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cB + 1
bm:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	P = az
	cE = b + 64
	cF = 3
	aB = aA
	goto bj
bk:
	e8 = m.G26
	if o == e8 {
		goto Z
	}
	e9 = m.G14
	if o == e9 {
		goto Z
	}
	fa = m.G5
	if o != fa {
		goto bn
	}
Z:
	fb = m.G26
	cL = base.B2i32(o == fb)
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto aa
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if cL == 0 {
		goto bp
	}
	fc = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[62])))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if cP == 0 {
		goto bq
	}
	fe = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, f)
	a = m.M
	cQ = fe
br:
	if 0 <= cQ {
		goto bs
	}
	c = 497
	goto a
bn:
	cK = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto bo
	}
	t = 496
	u = o
	goto d
bp:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[53])))
	s = Fn4654(m, fh)
	a = m.M
	if s != 0 {
		goto bt
	}
	c = 499
	goto a
bq:
	ff = m.Env.PyObject_SetAttr(m, d, cO, f)
	a = m.M
	cQ = ff
	goto br
bs:
	cR = m.G26
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		e = cR
		goto b
	}
	cT = m.G26
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS + 1
	e = cT
	goto b
bt:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[63])))
	Q = Fn4654(m, fj)
	a = m.M
	if Q == 0 {
		U = 499
		V = s
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fl = m.G32
	if fk == fl {
		goto bu
	}
	R = s
	cY = b + 68
	cZ = -2147483646
	aE = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	p = Fn4655(m, R, cY, cZ, 0)
	a = m.M
	Fn4616(m, aE)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	if p != 0 {
		goto bw
	}
	c = 499
	goto a
bu:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU + 1
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cV + 1
by:
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	R = aC
	cY = b + 64
	cZ = 3
	aE = aD
	goto bv
bw:
	fm = m.G26
	if p == fm {
		goto ae
	}
	fn = m.G14
	if p == fn {
		goto ae
	}
	fo = m.G5
	if p != fo {
		goto bz
	}
ae:
	fp = m.G26
	c5 = base.B2i32(p == fp)
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	if c5 == 0 {
		goto bB
	}
	fq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[64])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if c9 == 0 {
		goto bC
	}
	fs = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, d, c8, f)
	a = m.M
	da = fs
bD:
	if 0 <= da {
		goto bE
	}
	c = 500
	goto a
bz:
	c4 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bA
	}
	t = 499
	u = p
	goto d
bB:
	de = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < df {
		e = de
		goto b
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = df + 1
	e = dg
	goto b
bC:
	ft = m.Env.PyObject_SetAttr(m, d, c8, f)
	a = m.M
	da = ft
	goto bD
bE:
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		e = db
		goto b
	}
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	e = dd
	goto b
}
func Fn5161(m *base.Module, l0 int32) int32 {
	a := m.M
	var dw, b, dx, aV, dy, dz, dA, aW, aX, ab, ap, aY, aZ, a0, a1, a2 int32
	var a3, aq, dB, dC, dD, dE, ar, a4, as, a5, dF, a6, at, dG, a7, dH int32
	var a8, a9, ba, bb, bc, bd, be, au, h, Q, bf, bg, av, dI, dJ, D int32
	var ac, w, dK, dL, bh, bi, dM, bj, bk, aw, R, dN, dO, ax, ad, ay int32
	var az, ae, af, aA, ag, aB, aC, dP, dQ, bl, bm, ah, dR, ai, bn, bo int32
	var dS, bp, bq, dT, aD, br, dU, bs, bt, dV, bu, bv, bw, aE, bx, by int32
	var dW, dX, dY, bz, dZ, bA, d0, bB, S, bC, bD, bE, bF, d1, d2, aF int32
	var d3, d4, d5, bG, bH, bI, bJ, bK, bL, bM, d6, d7, d8, d9, ea, aG int32
	var eb, ec, ed, ee, aH, ef, eg, bN, eh, ei, s, aI, ej, ek, el, em int32
	var en, eo, bO, ep, bP, eq, x, bQ, er, bR, E, es, et, eu, bS, bT int32
	var bU, bV, aJ, ev, ew, bW, ex, l, bX, bY, aj, bZ, F, ey, ez, eA int32
	var b0, b1, G, eB, eC, eD, b2, b3, b4, b5, b6, eE, b7, eF, y, b8 int32
	var eG, b9, H, eH, eI, eJ, ca, cb, cc, cd, ce, eK, cf, eL, z, cg int32
	var eM, ch, I, eN, eO, eP, ci, cj, ck, cl, cm, eQ, cn, eR, A, co int32
	var eS, cp, J, eT, eU, eV, cq, cr, cs, ct, cu, eW, aK, eX, B, cv int32
	var eY, cw, K, eZ, e0, e1, cx, cy, cz, cA, aL, e2, e3, e4, n, cB int32
	var cC, ak, cD, L, e5, e6, e7, cE, cF, N, e8, e9, fa, cG, cH, cI int32
	var cJ, cK, fb, T, fc, C, cL, fd, cM, O, fe, ff, fg, cN, cO, cP int32
	var cQ, i, cR, al, cS, fh, fi, fj, cT, cU, fk, fl, fm, aM, cV, fn int32
	var fo, fp, U, fq, fr, fs, ft, t, fu, V, cW, fv, fw, fx, cX, cY int32
	var j, am, cZ, fy, fz, fA, c0, fB, fC, fD, c1, fE, fF, fG, W, fH int32
	var fI, fJ, fK, u, fL, X, c2, c3, fM, fN, fO, c4, c5, k, c6, an int32
	var c7, fP, fQ, fR, c8, c9, fS, fT, fU, aN, da, fV, fW, fX, Y, fY int32
	var fZ, f0, f1, v, f2, Z, db, f3, f4, f5, dc, dd, P, de, f6, f7 int32
	var f8, df, dg, o, p, e, f, g, dh, di, q, r, aO, dj, dk, aa int32
	var aP, aQ, dl, dm, f9, ga, gb, aR, aS, dn, do, dp, dq, c, d, gc int32
	var dr, gd, ge, aT, ds, ao, gf, dt, du, gg, gh, gi, gj, gk, gl, dv int32
	var aU int32
	_, _, _, _ = dF, fu, fL, f2
	dw = m.G0
	b = dw - 256
	m.G0 = b
	dx = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[65])))
	if aV == 0 {
		goto N
	}
	if aV != l0 {
		goto O
	}
	aU = 0
l:
	m.G0 = b + 256
	return aU
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aW {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW + 1
P:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[65]))) = l0
	ab = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66]))) = ab
	ap = 0
	if ab != 0 {
		goto Q
	}
	c = ap
	d = 1
a:
	gc = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[65])))
	if dr == 0 {
		goto R
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[66])))
	if c^1|base.B2i32(ge == 0) != 0 {
		ao = dr
		goto S
	}
	aT = m.G1
	Fn5172(m, aT+19471, d, aT+1420)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[65])))
	if ds == 0 {
		goto e
	}
	ao = ds
S:
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[65]))) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
e:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[65])))
	if gl != 0 {
		goto T
	}
	dv = -1
U:
	aU = dv
	goto l
O:
	dy = m.G1
	dz = m.G6
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+102096)
	a = m.M
	aU = -1
	goto l
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aY {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY + 1
V:
	aZ = m.G1
	a0 = m.Env.PyImport_AddModuleRef(m, aZ+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67]))) = a0
	if a0 == 0 {
		c = ap
		d = 1
		goto a
	}
	a1 = m.G1
	a2 = m.Env.PyImport_AddModuleRef(m, a1+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[68]))) = a2
	if a2 == 0 {
		c = ap
		d = 1
		goto a
	}
	a3 = 0
	aq = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[65])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[67])))
	dD = m.Env.PyObject_SetAttrString(m, dB, aq+89047, dC)
	a = m.M
	if !(a3 <= dD) {
		c = a3
		d = 1
		goto a
	}
	dE = m.G7
	ar = *(*int32)(unsafe.Add(a, uint32(dE)))
	if ar&-65536 == 51314688 {
		goto W
	}
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ar) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ar)>>(uint(a4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + 19476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 58501
	a5 = b + 48
	dF = m.Env.PyOS_snprintf(m, a5, int32(200), as+80033, b+a4)
	a = m.M
	a6 = 1
	at = 0
	dG = m.Env.PyErr_WarnEx(m, at, a5, a6)
	a = m.M
	if dG < at {
		c = at
		d = a6
		goto a
	}
W:
	a7 = 0
	dH = m.G1
	a8 = m.Env.PyTuple_New(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[69]))) = a8
	if a8 == 0 {
		c = a7
		d = 1
		goto a
	}
	a9 = 0
	ba = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, ba+107899, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[70]))) = bb
	if bb == 0 {
		c = a9
		d = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, bd+107899, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[71]))) = be
	if be == 0 {
		c = bc
		d = 1
		goto a
	}
	au = 0
	h = m.Env.PyBytes_FromStringAndSize(m, au, int32(800))
	a = m.M
	if h == au {
		c = au
		d = 1
		goto a
	}
	Q = h + 16
	bf = 0
	bg = bf
	av = bf
X:
	dI = m.G1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+342336+av))))
	D = bg
	ac = dJ | 65280
	w = av + 1
Y:
	if ac&1 == 0 {
		goto Z
	}
	dK = m.G1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+342336+w))))
	*(*uint8)(unsafe.Add(a, uint32(Q+D))) = uint8(dL)
	bh = 1
	ae = D + bh
	af = w + bh
aa:
	if 800 <= uint32(ae) {
		goto ab
	}
	if ac&512 == 0 {
		bg = ae
		av = af
		goto X
	}
	D = ae
	ac = int32(uint32(ac) >> 1)
	w = af
	goto Y
ab:
	if af != 525 {
		goto ac
	}
	aA = 0
	ag = aA
	aB = aA
	aC = aA
ad:
	dP = m.G1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+342080+ag))))
	bl = dQ & 63
	bm = 0
	ah = m.Env.PyUnicode_DecodeUTF8(m, Q+aB, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	if ah == bm {
		ai = ah
		goto m
	}
	if uint32(aC) < 7 {
		ai = ah
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = dR
m:
	if ai != 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	c = 0
	d = 1
	goto a
Z:
	bi = w + 2
	dM = m.G1
	bj = dM + 342336 + w
	bk = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	aw = bk & 255
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if bk <= -1 {
		goto af
	}
	ax = bi
	ad = R
	ay = aw
o:
	az = ad + 3
	if az == 0 {
		goto ag
	}
	base.MemoryCopy(m, Q+D, Q+(D-(ay+ad))+-3, az)
ag:
	ae = az + D
	af = ax
	goto aa
af:
	if !(base.I32_extend8_s(R) < 0) {
		ax = bi
		ad = R & 31
		ay = R<<2&384 + aw
		goto o
	}
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+342336+w+2))))
	ax = w + 3
	ad = dO
	ay = R<<7&16256 + aw
	goto o
p:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = dp
	d = dq
	goto a
ac:
	f9 = m.G1
	ga = m.G6
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetString(m, gb, f9+78537)
	a = m.M
	aR = 0
	aS = 1
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		c = aR
		d = aS
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		c = aR
		d = aS
		goto a
	}
	dp = aR
	dq = aS
	goto p
ah:
	dT = m.G1
	aD = Q + bp
	br = m.Env.PyBytes_FromStringAndSize(m, aD, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[72]))) = br
	if br == 0 {
		goto h
	}
	dU = m.G1
	bs = 10
	bt = m.Env.PyBytes_FromStringAndSize(m, aD+bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[73]))) = bt
	if bt == 0 {
		goto h
	}
	dV = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, aD+20, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[74]))) = bu
	if bu == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aE = 132
ai:
	bx = 0
	by = 1
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW+956516+aE)))
	dY = m.Env.PyObject_Hash(m, dX)
	a = m.M
	if dY == -1 {
		c = bx
		d = by
		goto a
	}
	bz = aE + 4
	if bz != 392 {
		aE = bz
		goto ai
	}
	dZ = m.G1
	bA = m.Env.PyLong_FromLong(m, int32(422))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[75]))) = bA
	if bA == 0 {
		c = bx
		d = by
		goto a
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bB = 1
	S = m.Env.PyTuple_Pack(m, bB, b)
	a = m.M
	if S == 0 {
		goto aj
	}
	bC = m.G1
	bD = Fn5162(m, 0, bC+787536, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[76]))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		aF = bD
		goto ak
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[76])))
	aF = d2
ak:
	if aF != 0 {
		bG = aF
		goto am
	}
aj:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		aa = bB
		goto g
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[76])))
	bG = d5
am:
	bH = m.G1
	bI = 0
	bJ = Fn5162(m, bG, bH+787624, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[77]))) = bJ
	if bJ == bI {
		goto an
	}
	bK = m.G1
	bL = 0
	bM = Fn5162(m, bL, bK+787644, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[78]))) = bM
	if bM != 0 {
		goto ao
	}
an:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 != 0 {
		goto c
	}
ao:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 != 0 {
		goto c
	}
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 != 0 {
		goto c
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[79])))
	if ea == 0 {
		goto ap
	}
	aG = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[65])))
	ec = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[81])))
	ee = m.Env.PyObject_SetAttr(m, eb, ec, ed)
	a = m.M
	if ee < 0 {
		goto c
	}
ap:
	aH = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aH == 0 {
		goto c
	}
	ef = m.G1
	eg = m.Env.PyDict_GetItemString(m, aH, ef+19476)
	a = m.M
	if eg != 0 {
		goto aq
	}
	bN = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[65])))
	ei = m.Env.PyDict_SetItemString(m, aH, bN+19476, eh)
	a = m.M
	if ei < 0 {
		goto c
	}
aq:
	s = m.G1
	aI = m.G9
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85]))) = s + 956884
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))) = s + 956828
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87]))) = s + 956816
	ej = Fn5163(m)
	a = m.M
	if ej < 0 {
		goto c
	}
	ek = Fn5164(m)
	a = m.M
	if ek < 0 {
		goto c
	}
	el = Fn5165(m)
	a = m.M
	if el < 0 {
		goto c
	}
	em = Fn5166(m)
	a = m.M
	if em < 0 {
		goto c
	}
	en = Fn5167(m)
	a = m.M
	if en < 0 {
		goto c
	}
	eo = Fn5168(m)
	a = m.M
	if eo < 0 {
		goto c
	}
	bO = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	bP = 1
	eq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[89])))
	x = Fn5169(m, eq, b+48, bP)
	a = m.M
	if x == 0 {
		aa = bP
		goto g
	}
	bQ = 1
	er = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[88])))
	E = Fn5170(m, x, bR)
	a = m.M
	if E == 0 {
		o = x
		p = bQ
		goto d
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[66])))
	eu = m.Env.PyDict_SetItem(m, et, bR, E)
	a = m.M
	if eu < 0 {
		e = x
		f = bQ
		g = E
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	aJ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	bW = 2
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[92])))
	l = Fn5169(m, ex, b+48, bW)
	a = m.M
	if l == 0 {
		aa = bW
		goto g
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[91])))
	aj = 2
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[90])))
	F = Fn5170(m, l, bZ)
	a = m.M
	if F == 0 {
		o = l
		p = aj
		goto d
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[66])))
	eA = m.Env.PyDict_SetItem(m, ez, bZ, F)
	a = m.M
	if eA < 0 {
		e = l
		f = aj
		g = F
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	G = Fn5170(m, l, bY)
	a = m.M
	if G == 0 {
		o = l
		p = aj
		goto d
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[66])))
	eD = m.Env.PyDict_SetItem(m, eC, bY, G)
	a = m.M
	if eD < 0 {
		e = l
		f = aj
		g = G
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	b6 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	b7 = 1
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[94])))
	y = Fn5169(m, eF, b+48, b7)
	a = m.M
	if y != 0 {
		goto ar
	}
	c = b7
	d = 3
	goto a
ae:
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(dS+956516+ag+132))) = ai
	bp = aB + bl
	bq = aC + 1
	if bq != 62 {
		ag = ag + 4
		aB = bp
		aC = bq
		goto ad
	}
	goto ah
h:
	aP = 0
	aQ = 1
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		c = aP
		d = aQ
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm == 0 {
		dp = aP
		dq = aQ
		goto p
	}
	c = aP
	d = aQ
	goto a
g:
	c = 1
	d = aa
	goto a
c:
	aa = 1
	goto g
f:
	aO = 1
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		c = aO
		d = q
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		c = aO
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aO
	d = q
	goto a
b:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if g == 0 {
		aa = f
		goto g
	}
	q = f
	r = g
	goto f
d:
	e = o
	f = p
	g = 0
	goto b
ar:
	b8 = 3
	eG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[93])))
	H = Fn5170(m, y, b9)
	a = m.M
	if H == 0 {
		o = y
		p = b8
		goto d
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[66])))
	eJ = m.Env.PyDict_SetItem(m, eI, b9, H)
	a = m.M
	if eJ < 0 {
		e = y
		f = b8
		g = H
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	ce = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	cf = 1
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[96])))
	z = Fn5169(m, eL, b+48, cf)
	a = m.M
	if z == 0 {
		c = cf
		d = 4
		goto a
	}
	cg = 4
	eM = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[95])))
	I = Fn5170(m, z, ch)
	a = m.M
	if I == 0 {
		o = z
		p = cg
		goto d
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[66])))
	eP = m.Env.PyDict_SetItem(m, eO, ch, I)
	a = m.M
	if eP < 0 {
		e = z
		f = cg
		g = I
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cm = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	cn = 1
	eR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[98])))
	A = Fn5169(m, eR, b+48, cn)
	a = m.M
	if A == 0 {
		c = cn
		d = 5
		goto a
	}
	co = 5
	eS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[97])))
	J = Fn5170(m, A, cp)
	a = m.M
	if J == 0 {
		o = A
		p = co
		goto d
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[66])))
	eV = m.Env.PyDict_SetItem(m, eU, cp, J)
	a = m.M
	if eV < 0 {
		e = A
		f = co
		g = J
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	cu = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	aK = 1
	eX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100])))
	B = Fn5169(m, eX, b+48, aK)
	a = m.M
	if B == 0 {
		c = aK
		d = 6
		goto a
	}
	cv = 6
	eY = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[99])))
	K = Fn5170(m, B, cw)
	a = m.M
	if K == 0 {
		o = B
		p = cv
		goto d
	}
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[66])))
	e1 = m.Env.PyDict_SetItem(m, e0, cw, K)
	a = m.M
	if e1 < 0 {
		e = B
		f = cv
		g = K
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto D
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	aL = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[103])))
	n = Fn5169(m, e4, b+48, 2)
	a = m.M
	if n == 0 {
		c = aK
		d = 7
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[102])))
	ak = 7
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101])))
	L = Fn5170(m, n, cD)
	a = m.M
	if L == 0 {
		o = n
		p = ak
		goto d
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[66])))
	e7 = m.Env.PyDict_SetItem(m, e6, cD, L)
	a = m.M
	if e7 < 0 {
		e = n
		f = ak
		g = L
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	N = Fn5170(m, n, cC)
	a = m.M
	if N == 0 {
		o = n
		p = ak
		goto d
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[66])))
	fa = m.Env.PyDict_SetItem(m, e9, cC, N)
	a = m.M
	if fa < 0 {
		e = n
		f = ak
		g = N
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	T = 1
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[105])))
	C = Fn5169(m, fc, b+48, T)
	a = m.M
	if C == 0 {
		c = T
		d = 8
		goto a
	}
	cL = 8
	fd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[104])))
	O = Fn5170(m, C, cM)
	a = m.M
	if O == 0 {
		o = C
		p = cL
		goto d
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[66])))
	fg = m.Env.PyDict_SetItem(m, ff, cM, O)
	a = m.M
	if fg < 0 {
		e = C
		f = cL
		g = O
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto J
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = T
		d = 11
		goto a
	}
	cR = 0
	al = 11
	cS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[106])))
	fi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[99])))
	fj = m.Env.PyDict_SetItem(m, i, fh, fi)
	a = m.M
	if fj < cR {
		e = i
		f = al
		g = cR
		goto b
	}
	cT = 0
	cU = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
	fl = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[97])))
	fm = m.Env.PyDict_SetItem(m, i, fk, fl)
	a = m.M
	if fm < cT {
		e = i
		f = al
		g = cT
		goto b
	}
	aM = 0
	cV = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[108])))
	fo = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[102])))
	fp = m.Env.PyDict_SetItem(m, i, fn, fo)
	a = m.M
	if fp < aM {
		e = i
		f = al
		g = aM
		goto b
	}
	U = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	fr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[111])))
	t = Fn5171(m, U+787488, fq, fr, fs, ft)
	a = m.M
	if t == 0 {
		e = i
		f = al
		g = aM
		goto b
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = i
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	if V == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	cW = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[66])))
	fw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[109])))
	fx = m.Env.PyDict_SetItem(m, fv, fw, t)
	a = m.M
	if !(0 <= fx) {
		q = 11
		r = t
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = T
		d = 20
		goto a
	}
	am = 20
	cZ = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[106])))
	fz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[99])))
	fA = m.Env.PyDict_SetItem(m, j, fy, fz)
	a = m.M
	if fA < 0 {
		q = am
		r = j
		goto f
	}
	c0 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[107])))
	fC = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[90])))
	fD = m.Env.PyDict_SetItem(m, j, fB, fC)
	a = m.M
	if fD < 0 {
		q = am
		r = j
		goto f
	}
	c1 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[108])))
	fF = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[101])))
	fG = m.Env.PyDict_SetItem(m, j, fE, fF)
	a = m.M
	if fG < 0 {
		q = am
		r = j
		goto f
	}
	W = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112])))
	fI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[110])))
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[66])))
	fK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[113])))
	u = Fn5171(m, W+787504, fH, fI, fJ, fK)
	a = m.M
	if u == 0 {
		q = am
		r = j
		goto f
	}
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = j
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	if X == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	c2 = 0
	c3 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[66])))
	fN = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[112])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, u)
	a = m.M
	if !(c2 <= fO) {
		e = u
		f = 20
		g = c2
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		c = T
		d = 29
		goto a
	}
	c6 = 0
	an = 29
	c7 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[114])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[95])))
	fR = m.Env.PyDict_SetItem(m, k, fP, fQ)
	a = m.M
	if fR < c6 {
		e = k
		f = an
		g = c6
		goto b
	}
	c8 = 0
	c9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[107])))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[91])))
	fU = m.Env.PyDict_SetItem(m, k, fS, fT)
	a = m.M
	if fU < c8 {
		e = k
		f = an
		g = c8
		goto b
	}
	aN = 0
	da = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[108])))
	fW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[115])))
	fX = m.Env.PyDict_SetItem(m, k, fV, fW)
	a = m.M
	if fX < aN {
		e = k
		f = an
		g = aN
		goto b
	}
	Y = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	f0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66])))
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[117])))
	v = Fn5171(m, Y+787520, fY, fZ, f0, f1)
	a = m.M
	if v == 0 {
		e = k
		f = an
		g = aN
		goto b
	}
	f2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	if Z == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	db = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[66])))
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[116])))
	f5 = m.Env.PyDict_SetItem(m, f3, f4, v)
	a = m.M
	if !(0 <= f5) {
		q = 29
		r = v
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	if dd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto c
	}
	de = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[66])))
	f7 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[118])))
	f8 = m.Env.PyDict_SetItem(m, f6, f7, P)
	a = m.M
	if !(0 <= f8) {
		q = 1
		r = P
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto e
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
R:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto e
	}
	gh = m.G1
	gi = m.G3
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+19471)
	a = m.M
	goto e
T:
	dv = 0
	goto U
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cg, b, ch, c, s, t, av, u, aw, ci, cj, ck, v, ax, cl int32
	var w, ay, cm, cn, az, co, cp, cq, cr, x, aA, cs, y, aB, ct, z int32
	var aC, cu, A, aD, cv, B, aE, cw, C, aF, cx, D, aG, cy, cz, aH int32
	var cA, cB, cC, cD, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM int32
	var cN, cO, cP, aL, cQ, cR, cS, cT, aM, cU, cV, cW, cX, aN, cY, cZ int32
	var c0, c1, aO, c2, c3, c4, E, aP, c5, F, aQ, c6, G, aR, c7, H int32
	var aS, c8, I, aT, c9, J, aU, da, K, aV, db, L, aW, dc, N, aX int32
	var dd, O, aY, de, P, aZ, df, dg, a0, dh, di, dj, Q, a1, dk, dl int32
	var a2, dm, dn, a3, h, a4, R, do, i, dp, dq, dr, j, a5, a6, S int32
	var a7, ds, a8, T, a9, dt, U, ba, du, dv, bb, dw, dx, dy, dz, V int32
	var bc, dA, W, bd, dB, X, be, dC, Y, bf, dD, Z, bg, dE, aa, bh int32
	var dF, ab, bi, dG, dH, bj, dI, dJ, dK, dL, bk, dM, dN, dO, dP, bl int32
	var dQ, dR, dS, dT, bm, dU, dV, dW, dX, bn, dY, dZ, d0, d1, bo, d2 int32
	var d3, d4, d5, bp, d6, d7, d8, d9, bq, ea, eb, ec, ac, br, ed, ad int32
	var bs, ee, ae, bt, ef, af, bu, eg, ag, bv, eh, ah, bw, ei, ai, bx int32
	var ej, aj, by, ek, ak, bz, el, al, bA, em, am, bB, en, eo, bC, ep int32
	var eq, er, an, bD, es, et, bE, eu, ev, bF, k, bG, l, e, ew, ex int32
	var ey, g, ez, bH, bI, bJ, eA, eB, eC, ao, n, bK, bL, bM, bN, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var bO, bP, bQ, o, ap, fa, fb, fc, bR, bS, fd, fe, d, bT, bU, aq int32
	var bV, ar, ff, f, bW, fg, fh, p, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, as, b8, b9, ca, cb, at, au, q, cc, cd, ce, cf int32
	_, _, _ = dr, ez, eC
	r = 0
	cg = m.G0
	b = cg - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(136))
	ch = m.G1
	base.MemoryCopy(m, b+64, ch+801728, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87756
	ez = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bH = g + 7868
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 1 {
		goto u
	}
	bI = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	if l2 < 1 {
		goto w
	}
	bJ = g + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, g+107279, b)
	a = m.M
c:
	ao = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+ao)))
	if n == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bM = ao + 4
	if bM != 136 {
		ao = bM
		goto y
	}
	bN = m.G1
	Fn5981(m, bN+86157, 616, bN+1665)
	a = m.M
	cf = 0
z:
	m.G0 = b + 352
	return cf
e:
	au = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+au)))
	if q == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ce = au + 4
	if ce != 136 {
		au = ce
		goto A
	}
	cf = at
	goto z
a:
	cb = m.G1
	Fn5981(m, cb+86157, 666, cb+1665)
	a = m.M
	at = 0
	goto e
B:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bP = b + 68
	bQ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[121])))
	if ap != fa {
		goto D
	}
	bR = 24
E:
	bS = *(*int32)(unsafe.Add(a, uint32(o+bR)))
	if bS == 0 {
		goto j
	}
	fd = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bP, -2147483646, 0)
	a = m.M
	d = fd
F:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		ar = aq
		goto G
	}
	bV = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	ar = bV
G:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ff = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[122])))
	if f == 0 {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
I:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[123])))
	p = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), f)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b5 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		at = b5
		goto e
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	at = b7
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	ew = m.G1
	ex = m.G6
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+53379)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a6 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ci = m.G1
	cj = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, s, ci+87756)
	a = m.M
	if cj < 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ck != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cl != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cm != 0 {
		goto O
	}
	cn = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < az {
		goto P
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = az + 1
P:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cp
O:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cq != 0 {
		goto Q
	}
	cr = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[119])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cs != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ct != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cu != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cv != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cw != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cx != 0 {
		goto ac
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cy != 0 {
		goto ae
	}
	cz = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aH {
		goto af
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aH + 1
af:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cB
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cC != 0 {
		goto ag
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ah
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ah:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cF
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cG != 0 {
		goto ai
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto aj
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
aj:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cJ
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cK != 0 {
		goto ak
	}
	cL = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aK {
		goto al
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK + 1
al:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cN
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cO != 0 {
		goto am
	}
	cP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aL {
		goto an
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL + 1
an:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cR
am:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cS != 0 {
		goto ao
	}
	cT = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aM {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM + 1
ap:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cV
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cW != 0 {
		goto aq
	}
	cX = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aN {
		goto ar
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aN + 1
ar:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cZ
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if c0 != 0 {
		goto as
	}
	c1 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aO {
		goto at
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aO + 1
at:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c3
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if c4 != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c5 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c6 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c7 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c8 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c9 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	da = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if da != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	db = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if db != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dc != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dd != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	de = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if de != 0 {
		goto aO
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = P
aO:
	df = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if df != 0 {
		goto aQ
	}
	dg = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < a0 {
		goto aR
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = a0 + 1
aR:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = di
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dj != 0 {
		goto aS
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Q
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dk != 0 {
		goto aU
	}
	dl = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a2 {
		goto aV
	}
	dm = m.G26
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2 + 1
aV:
	dn = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dn
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if a3 != 0 {
		R = a3
		goto aW
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h
	R = h
aW:
	if l2 != 0 {
		l = R
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if do != 0 {
		l = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, i+107279, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	ds = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a8 = ds
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	if a8 != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dt != 0 {
		goto a3
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
a3:
	du = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if du != 0 {
		goto a5
	}
	dv = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < bb {
		goto a6
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb + 1
a6:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
a5:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dy != 0 {
		goto a7
	}
	dz = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[119])))
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bc + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V
a7:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dA != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
a9:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dB != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
bb:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dC != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Y
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dD != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Z
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dE != 0 {
		goto bh
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aa
bh:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dF != 0 {
		goto bj
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ab
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bj {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bj + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bk {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bk + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bl {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bl + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bm {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bm + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bn {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bn + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bo {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bo + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d4 != 0 {
		goto bx
	}
	d5 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bp {
		goto by
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = bp + 1
by:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d7
bx:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d8 != 0 {
		goto bz
	}
	d9 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bq {
		goto bA
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bq + 1
bA:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eb
bz:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ec != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ac
bB:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ed != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ad
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ee != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ae
bF:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ef != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
bH:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eg != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bv {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eh != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ah
bL:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ei != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ai
bN:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ej != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aj
bP:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ek != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ak
bR:
	el = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if el != 0 {
		goto bT
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bA + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = al
bT:
	em = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if em != 0 {
		goto bV
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = am
bV:
	en = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if en != 0 {
		goto bX
	}
	eo = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bC {
		goto bY
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bC + 1
bY:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eq
bX:
	er = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if er != 0 {
		goto bZ
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = an
bZ:
	es = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if es != 0 {
		goto b1
	}
	et = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bE {
		goto b2
	}
	eu = m.G26
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE + 1
b2:
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ev
b1:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bF != 0 {
		l = bF
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a6 = j
	goto p
s:
	bH = g + 8549
	goto t
u:
	bI = 1
	goto v
w:
	bJ = g + 107899
	goto x
j:
	fe = m.Env.PyObject_VectorcallDict(m, o, bP, int32(-2147483646), int32(0))
	a = m.M
	d = fe
	goto F
D:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+85)))
	if fb&8 == 0 {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	bR = fc
	goto E
H:
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		b9 = as
		goto b5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8
b5:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cg, b, ch, c, s, t, av, u, aw, ci, cj, ck, v, ax, cl int32
	var w, ay, cm, cn, az, co, cp, cq, cr, x, aA, cs, y, aB, ct, z int32
	var aC, cu, A, aD, cv, B, aE, cw, C, aF, cx, D, aG, cy, cz, aH int32
	var cA, cB, cC, cD, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM int32
	var cN, cO, cP, aL, cQ, cR, cS, cT, aM, cU, cV, cW, cX, aN, cY, cZ int32
	var c0, c1, aO, c2, c3, c4, E, aP, c5, F, aQ, c6, G, aR, c7, H int32
	var aS, c8, I, aT, c9, J, aU, da, K, aV, db, L, aW, dc, N, aX int32
	var dd, O, aY, de, P, aZ, df, dg, a0, dh, di, dj, Q, a1, dk, dl int32
	var a2, dm, dn, a3, h, a4, R, do, i, dp, dq, dr, j, a5, a6, S int32
	var a7, ds, a8, T, a9, dt, U, ba, du, dv, bb, dw, dx, dy, dz, V int32
	var bc, dA, W, bd, dB, X, be, dC, Y, bf, dD, Z, bg, dE, aa, bh int32
	var dF, ab, bi, dG, dH, bj, dI, dJ, dK, dL, bk, dM, dN, dO, dP, bl int32
	var dQ, dR, dS, dT, bm, dU, dV, dW, dX, bn, dY, dZ, d0, d1, bo, d2 int32
	var d3, d4, d5, bp, d6, d7, d8, d9, bq, ea, eb, ec, ac, br, ed, ad int32
	var bs, ee, ae, bt, ef, af, bu, eg, ag, bv, eh, ah, bw, ei, ai, bx int32
	var ej, aj, by, ek, ak, bz, el, al, bA, em, am, bB, en, eo, bC, ep int32
	var eq, er, an, bD, es, et, bE, eu, ev, bF, k, bG, l, e, ew, ex int32
	var ey, g, ez, bH, bI, bJ, eA, eB, eC, ao, n, bK, bL, bM, bN, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var bO, bP, bQ, o, ap, fa, fb, fc, bR, bS, fd, fe, d, bT, bU, aq int32
	var bV, ar, ff, f, bW, fg, fh, p, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, as, b8, b9, ca, cb, at, au, q, cc, cd, ce, cf int32
	_, _, _ = dr, ez, eC
	r = 0
	cg = m.G0
	b = cg - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(136))
	ch = m.G1
	base.MemoryCopy(m, b+64, ch+801728, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87756
	ez = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bH = g + 7868
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 1 {
		goto u
	}
	bI = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	if l2 < 1 {
		goto w
	}
	bJ = g + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, g+107279, b)
	a = m.M
c:
	ao = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+ao)))
	if n == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bM = ao + 4
	if bM != 136 {
		ao = bM
		goto y
	}
	bN = m.G1
	Fn5981(m, bN+87137, 704, bN+1665)
	a = m.M
	cf = 0
z:
	m.G0 = b + 352
	return cf
e:
	au = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+au)))
	if q == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ce = au + 4
	if ce != 136 {
		au = ce
		goto A
	}
	cf = at
	goto z
a:
	cb = m.G1
	Fn5981(m, cb+87137, 754, cb+1665)
	a = m.M
	at = 0
	goto e
B:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bP = b + 68
	bQ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[121])))
	if ap != fa {
		goto D
	}
	bR = 24
E:
	bS = *(*int32)(unsafe.Add(a, uint32(o+bR)))
	if bS == 0 {
		goto j
	}
	fd = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bP, -2147483646, 0)
	a = m.M
	d = fd
F:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		ar = aq
		goto G
	}
	bV = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	ar = bV
G:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ff = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[122])))
	if f == 0 {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
I:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[123])))
	p = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), f)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b5 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		at = b5
		goto e
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	at = b7
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	ew = m.G1
	ex = m.G6
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+53379)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a6 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ci = m.G1
	cj = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, s, ci+87756)
	a = m.M
	if cj < 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ck != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cl != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cm != 0 {
		goto O
	}
	cn = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < az {
		goto P
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = az + 1
P:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cp
O:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cq != 0 {
		goto Q
	}
	cr = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[124])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cs != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ct != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cu != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cv != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cw != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cx != 0 {
		goto ac
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cy != 0 {
		goto ae
	}
	cz = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aH {
		goto af
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aH + 1
af:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cB
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cC != 0 {
		goto ag
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ah
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ah:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cF
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cG != 0 {
		goto ai
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto aj
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
aj:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cJ
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cK != 0 {
		goto ak
	}
	cL = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aK {
		goto al
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK + 1
al:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cN
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cO != 0 {
		goto am
	}
	cP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aL {
		goto an
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL + 1
an:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cR
am:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cS != 0 {
		goto ao
	}
	cT = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aM {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM + 1
ap:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cV
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cW != 0 {
		goto aq
	}
	cX = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aN {
		goto ar
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aN + 1
ar:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cZ
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if c0 != 0 {
		goto as
	}
	c1 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aO {
		goto at
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aO + 1
at:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c3
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if c4 != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c5 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c6 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c7 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c8 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c9 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	da = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if da != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	db = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if db != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dc != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dd != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	de = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if de != 0 {
		goto aO
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = P
aO:
	df = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if df != 0 {
		goto aQ
	}
	dg = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < a0 {
		goto aR
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = a0 + 1
aR:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = di
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dj != 0 {
		goto aS
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Q
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dk != 0 {
		goto aU
	}
	dl = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a2 {
		goto aV
	}
	dm = m.G26
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2 + 1
aV:
	dn = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dn
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if a3 != 0 {
		R = a3
		goto aW
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h
	R = h
aW:
	if l2 != 0 {
		l = R
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if do != 0 {
		l = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, i+107279, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	ds = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a8 = ds
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	if a8 != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dt != 0 {
		goto a3
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
a3:
	du = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if du != 0 {
		goto a5
	}
	dv = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < bb {
		goto a6
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb + 1
a6:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
a5:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dy != 0 {
		goto a7
	}
	dz = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[124])))
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bc + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V
a7:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dA != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
a9:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dB != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
bb:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dC != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Y
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dD != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Z
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dE != 0 {
		goto bh
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aa
bh:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dF != 0 {
		goto bj
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ab
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bj {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bj + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bk {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bk + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bl {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bl + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bm {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bm + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bn {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bn + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bo {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bo + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d4 != 0 {
		goto bx
	}
	d5 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bp {
		goto by
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = bp + 1
by:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d7
bx:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d8 != 0 {
		goto bz
	}
	d9 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bq {
		goto bA
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bq + 1
bA:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eb
bz:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ec != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ac
bB:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ed != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ad
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ee != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ae
bF:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ef != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
bH:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eg != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bv {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eh != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ah
bL:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ei != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ai
bN:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ej != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aj
bP:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ek != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ak
bR:
	el = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if el != 0 {
		goto bT
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bA + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = al
bT:
	em = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if em != 0 {
		goto bV
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = am
bV:
	en = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if en != 0 {
		goto bX
	}
	eo = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bC {
		goto bY
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bC + 1
bY:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eq
bX:
	er = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if er != 0 {
		goto bZ
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = an
bZ:
	es = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if es != 0 {
		goto b1
	}
	et = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bE {
		goto b2
	}
	eu = m.G26
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE + 1
b2:
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ev
b1:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bF != 0 {
		l = bF
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a6 = j
	goto p
s:
	bH = g + 8549
	goto t
u:
	bI = 1
	goto v
w:
	bJ = g + 107899
	goto x
j:
	fe = m.Env.PyObject_VectorcallDict(m, o, bP, int32(-2147483646), int32(0))
	a = m.M
	d = fe
	goto F
D:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+85)))
	if fb&8 == 0 {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	bR = fc
	goto E
H:
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		b9 = as
		goto b5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8
b5:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dY, b, a8, dZ, Z, a9, aA, ba, aB, bb, aC, d0, d1, aD, bc, aE int32
	var bd, aa, d2, d3, d4, aF, d5, d6, be, aG, aH, bf, d7, bg, bh, aI int32
	var D, E, d8, d9, ea, eb, bi, F, c, aJ, ec, bj, ed, bk, ee, ef int32
	var G, bl, bm, eg, eh, bn, ei, bo, ej, ek, s, el, bp, bq, t, em int32
	var br, bs, en, eo, bt, d, bu, ep, bv, bw, u, aK, bx, by, aL, eq int32
	var p, aM, er, ab, aN, bz, bA, bB, bC, bD, S, bE, bF, aO, ac, ad int32
	var bG, bH, bI, bJ, bK, bL, aP, bM, bN, ae, es, aQ, v, et, bO, aR int32
	var bP, aS, bQ, eu, w, f, g, ev, bR, ew, bS, ex, ey, H, aT, bT int32
	var bU, ez, bV, eA, aU, eB, T, bW, bX, eC, eD, eE, bY, j, eF, bZ int32
	var eG, b0, eH, eI, i, b1, b2, eJ, b3, eK, b4, eL, eM, k, eN, b5 int32
	var eO, b6, eP, eQ, q, eR, b7, eS, b8, eT, eU, x, aV, eV, eW, I int32
	var U, b9, ca, aW, aX, cb, cc, af, l, ag, y, eX, r, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, J, eY, ct int32
	var eZ, cu, e0, e1, cv, cw, cx, aY, aZ, a0, a1, a2, V, cy, cz, cA int32
	var cB, ah, ai, aj, ak, al, cC, cD, z, A, B, C, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, e2, cO, e3, cP, e4, e5, e6, cQ, e7, e8 int32
	var e9, fa, K, cR, cS, cT, cU, fb, fc, a3, cV, cW, cX, a4, a5, cY int32
	var n, L, o, am, cZ, c0, c1, c2, c3, an, c4, c5, c6, c7, c8, c9 int32
	var N, O, P, Q, fd, da, fe, ff, fg, db, fh, fi, fj, fk, h, dc int32
	var dd, de, df, fl, fm, fn, fo, fp, a6, dg, dh, fq, a7, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, ao, dr, ds, dt, du, dv, dw, dx, dy, fr int32
	var dz, fs, dA, ft, fu, ap, dB, aq, dC, dD, dE, dF, ar, dG, dH, e int32
	var as, dI, dJ, R, at, dK, dL, au, dM, dN, dO, W, av, dP, dQ, aw int32
	var dR, dS, X, ax, fv, fw, fx, ay, dT, dU, az, dV, dW, dX, Y int32
	var fy int64
	_, _ = d4, fx
	dY = m.G0
	b = dY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a8 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	fy = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fy
	if l3 == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto J
	}
	a9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto K
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 29282
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aa+107279, b)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dV {
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dW
	if dW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dX = m.G1
	Fn6255(m, dX+6471, 1865, dX+2714)
	a = m.M
	Y = 0
h:
	m.G0 = b + 96
	return Y
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dU
	if dU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 29282
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ax+107279, b+32)
	a = m.M
	goto f
as:
	X = D + 2
	goto c
at:
	X = D + 3
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	ec = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[127])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bk == aJ {
		goto au
	}
	ee = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	G = ee
av:
	if G != 0 {
		goto aw
	}
	R = 1868
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dK {
		goto l
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dL
	if dL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto m
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto m
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dO = m.G1
	Fn6255(m, dO+6471, R, dO+2714)
	a = m.M
	W = 0
ax:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		Y = W
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		Y = W
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		Y = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Y = W
	goto h
L:
	be = (2 - l2) & 3
	if be == 0 {
		aI = l2
		goto ay
	}
	aG = l2
	aH = b + 56 + l2<<2
	bf = be
az:
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if d7 == 0 {
		X = aG
		goto c
	}
	bg = aG + 1
	bh = bf + -1
	if bh != 0 {
		aG = bg
		aH = aH + 4
		bf = bh
		goto az
	}
	aI = bg
ay:
	if uint32(l2+1) < 3 {
		goto i
	}
	D = aI
	E = b + 56 + aI<<2
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d8 == 0 {
		X = D
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d9 != 0 {
		goto aB
	}
	X = D + 1
	goto c
ap:
	aF = 0
	d5 = m.G1
	d6 = Fn6687(m, l3, a9, b+64, aF, b+56, l2, Z, d5+6503, aF)
	a = m.M
	if d6 < aF {
		goto f
	}
	goto L
J:
	if l2 != 2 {
		goto ar
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto i
K:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = 0
	d0 = m.G1
	d1 = Fn6687(m, l3, a9, b+64, aC, b+56, l2, Z, d0+6503, aC)
	a = m.M
	if d1 < aC {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto L
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto K
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ea == 0 {
		goto as
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if eb == 0 {
		goto at
	}
	bi = D + 4
	if bi != 2 {
		D = bi
		E = E + 16
		goto aA
	}
	goto i
au:
	ef = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	G = ef
	goto av
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eg = m.G5
	if G != eg {
		goto b
	}
	eh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[128])))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bo == 0 {
		goto aG
	}
	ej = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, F, bn)
	a = m.M
	s = ej
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		goto aI
	}
	R = 1869
	goto d
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		R = e
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		R = e
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dJ
	if dJ != 0 {
		R = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	R = e
	goto d
j:
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = w
	if aq == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ar = 1869
	if f == 0 {
		e = ar
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		e = ar
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = ar
	goto a
b:
	fr = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[127])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if dA == 0 {
		goto aJ
	}
	ft = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	ap = ft
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap != 0 {
		W = ap
		goto ax
	}
	e = 1876
	goto a
aG:
	ek = m.Env.PyObject_GetAttr(m, F, bn)
	a = m.M
	s = ek
	goto aH
aI:
	el = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[129])))
	t = m.Env.X_PyType_Lookup(m, bp, bq)
	a = m.M
	if t == 0 {
		goto aL
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(em)+136))
	if br != 0 {
		goto aM
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = t
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
	d = t
N:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	ep = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[130])))
	u = m.Env.X_PyType_Lookup(m, bv, bw)
	a = m.M
	if u == bu {
		goto aN
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)+136))
	if bx != 0 {
		goto aO
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		p = u
		aM = aK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = by + 1
	p = u
	aM = aK
O:
	er = m.G32
	if aM == er {
		goto aP
	}
	bD = 0
	S = p
	bE = b + 68
	bF = -2147483648
aQ:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ac = Fn6235(m, S, bE, bF, aO)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == aO {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if ac == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aQ = es
aR:
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if v == 0 {
		goto aS
	}
	et = m.G5
	if v != et {
		goto aT
	}
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bO != 0 {
		aQ = bO
		goto aR
	}
	aR = 0
	w = aR
	f = aR
	g = aR
aU:
	ev = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[127])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bS == 0 {
		goto aV
	}
	ex = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	H = ex
aW:
	if H != 0 {
		goto aX
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	n = aT
	L = 1870
	o = aT
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am == 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	if o == c1 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	if n == c6 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	c9 = m.G1
	Fn6255(m, c9+6471, L, c9+2714)
	a = m.M
	Fn6697(m, ae, b+92, b+88, b+84)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if Q == 0 {
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fd)+64))
	if da != 0 {
		goto aY
	}
	fe = m.Env.PyObject_Call(m, d, Q, int32(0))
	a = m.M
	h = fe
S:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto T
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto U
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	if h == 0 {
		goto j
	}
	fl = m.G26
	if h == fl {
		goto V
	}
	fm = m.G14
	if h == fm {
		goto V
	}
	fn = m.G5
	if h != fn {
		goto aZ
	}
V:
	fo = m.G26
	a6 = base.B2i32(h == fo)
a0:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if a6 < 0 {
		goto j
	}
	if a6 != 0 {
		goto a1
	}
	fq = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6286(m, fq, N, O, P)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
aM:
	bt = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, t, s, bp)
	a = m.M
	if bt != 0 {
		d = bt
		goto N
	}
	e = 1869
	goto a
aL:
	en = m.G4
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetObject(m, eo, bq)
	a = m.M
	e = 1869
	goto a
X:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto b
w:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	n = a4
	L = a5
	o = cY
	goto e
Y:
	a4 = 0
	a5 = cX
	goto w
Z:
	cX = 1871
	goto Y
r:
	a3 = 1869
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		e = a3
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		e = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = a3
	goto a
aN:
	fb = m.G4
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetObject(m, fc, bw)
	a = m.M
	goto r
aO:
	aL = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, u, s, bv)
	a = m.M
	if aL == 0 {
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	p = aL
	aM = eq
	goto O
aP:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz + 1
a2:
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA + 1
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto aa
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	bD = ab
	S = aN
	bE = b + 64
	bF = 1
	goto aQ
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bP + 1
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ + 1
a5:
	eu = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	f = eu
	g = aS
	goto aU
aV:
	ey = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	H = ey
	goto aW
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto ab
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ez = m.G5
	if H != ez {
		goto ac
	}
	bV = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[131])))
	aU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[132])))
	eB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aU, eB)
	a = m.M
	if T == 0 {
		goto a6
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		j = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
	j = T
ad:
	eF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[133])))
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b0 == 0 {
		goto a7
	}
	eH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	i = eH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	if i != 0 {
		goto a9
	}
	a4 = j
	a5 = 1871
	goto w
ac:
	if g == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	e2 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[134])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(e3)+64))
	if cP != 0 {
		goto ba
	}
	e4 = m.Env.PyObject_Call(m, d, cO, int32(0))
	a = m.M
	K = e4
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if K != 0 {
		goto bb
	}
	e = 1869
	goto a
a6:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto bc
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bX, eD)
	a = m.M
	if eE == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	bY = Fn6258(m, aU)
	a = m.M
	if bY == 0 {
		goto Z
	}
	j = bY
	goto ad
a7:
	eI = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	i = eI
	goto a8
a9:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto ag
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	eJ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[135])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b4 == 0 {
		goto bd
	}
	eL = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	k = eL
be:
	if k != 0 {
		goto bf
	}
	cX = 1872
	goto Y
bd:
	eM = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	k = eM
	goto be
bf:
	eN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[136])))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b6 == 0 {
		goto bg
	}
	eP = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, F, b5)
	a = m.M
	q = eP
bh:
	if q != 0 {
		goto bi
	}
	a4 = k
	a5 = 1873
	goto w
bg:
	eQ = m.Env.PyObject_GetAttr(m, F, b5)
	a = m.M
	q = eQ
	goto bh
bi:
	eR = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[137])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b8 == 0 {
		goto bj
	}
	eT = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	x = eT
bk:
	if x != 0 {
		goto bl
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	ah = aV
	ai = k
	aj = 1874
	ak = q
	al = aV
bm:
	cC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cC {
		z = ah
		A = ai
		B = aj
		C = al
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD
	if cD != 0 {
		z = ah
		A = ai
		B = aj
		C = al
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = ah
	A = ai
	B = aj
	C = al
A:
	if z == 0 {
		n = A
		L = B
		o = C
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cE {
		n = A
		L = B
		o = C
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	if cF != 0 {
		n = A
		L = B
		o = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
	L = B
	o = C
	goto e
bj:
	eU = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	x = eU
	goto bk
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ac
bl:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eW = m.G32
	if eV == eW {
		goto bo
	}
	af = b + 64 | 4
	l = 0
	ag = -2147483648
	y = i
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	eX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		aZ = x
		a0 = k
		a1 = q
		a2 = l
		V = 0
		goto bp
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cd + 1
bq:
	ce = m.Env.PyObject_Vectorcall(m, y, af, ag, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	if l == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto ak
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto al
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto am
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ce == cs {
		cx = cp
		goto br
	}
	eY = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[127])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if cu == 0 {
		goto bs
	}
	e0 = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, J)
	a = m.M
	cv = e0
bt:
	cw = 0
	if cw <= cv {
		goto bn
	}
	cx = cw
br:
	aY = 0
	aZ = cx
	a0 = aY
	a1 = aY
	a2 = aY
	V = J
bp:
	if V == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	cB = 1871
	if a1 == cA {
		z = aZ
		A = a0
		B = cB
		C = a2
		goto A
	}
	ah = aZ
	ai = a0
	aj = cB
	ak = a1
	al = a2
	goto bm
bo:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
bu:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ca + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	aW = 1
	aX = b + 64
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		af = aX
		l = U
		ag = aW
		y = I
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		af = aX
		l = U
		ag = aW
		y = I
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	af = aX
	l = U
	ag = aW
	y = I
	goto B
bs:
	e1 = m.Env.PyObject_SetAttr(m, c, ct, J)
	a = m.M
	cv = e1
	goto bt
ba:
	e5 = m.G1
	e6 = m.Env.Py_EnterRecursiveCall(m, e5+14230)
	a = m.M
	if e6 != 0 {
		goto an
	}
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cQ != 0 {
		K = cQ
		goto ae
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 != 0 {
		goto an
	}
	e8 = m.G1
	e9 = m.G24
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	m.Env.PyErr_SetString(m, fa, e8+53532)
	a = m.M
an:
	K = 0
	goto ae
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto b
	}
	dy = K
	goto X
aY:
	ff = m.G1
	fg = m.Env.Py_EnterRecursiveCall(m, ff+14230)
	a = m.M
	if fg != 0 {
		goto ao
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		h = db
		goto S
	}
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh != 0 {
		goto ao
	}
	fi = m.G1
	fj = m.G24
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, fk, fi+53532)
	a = m.M
ao:
	h = 0
	goto S
aZ:
	fp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	a6 = fp
	goto a0
a1:
	if N == 0 {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	if O == dk {
		goto F
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	if P == dn {
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto G
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = w
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	if ao == dr {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if f == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dw {
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto b
	}
	dy = f
	goto X
aJ:
	fu = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	ap = fu
	goto aK
}
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, ep, b, c, eq, er, bu, bv, es, et, eu, ev, aR, C, ew, bw int32
	var aS, bx, aT, by, ex, h, i, j, bz, ey, aU, ez, ae, bA, bB, eA int32
	var eB, eC, aV, d, eD, bC, aW, eE, bD, eF, eG, D, eH, eI, O, af int32
	var bE, bF, aX, aY, bG, bH, E, aw, s, ax, eJ, bI, P, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, eK, ay, bT, bU, aZ, a0, a1, bV, bW int32
	var a2, a3, Q, R, bX, az, bY, bZ, b0, b1, b2, b3, b4, aA, b5, b6 int32
	var b7, b8, a4, a5, a6, ag, t, u, b9, aB, ca, cb, cc, cd, eL, F int32
	var v, eM, ce, eN, eO, eP, eQ, eR, a7, cf, cg, a8, eS, ch, a9, ci int32
	var eT, eU, ba, aC, eV, bb, eW, ah, cj, ck, eX, eY, eZ, cl, k, e0 int32
	var e1, bc, bd, cm, cn, co, cp, G, S, cq, cr, cs, e2, H, ct, ai int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, aj, e3, be, cD, cE, e4, cF int32
	var I, w, e5, cG, e6, e7, e8, e9, fa, bf, cH, cI, bg, fb, cJ, bh int32
	var cK, fc, fd, bi, cL, T, cM, fe, cN, ff, cO, fg, fh, l, aD, cP int32
	var fi, bj, fj, ak, cQ, cR, fk, fl, fm, cS, n, fn, cT, fo, cU, fp int32
	var fq, J, cV, cW, cX, cY, cZ, c0, c1, c2, al, fr, fs, x, c3, ft int32
	var fu, bk, bl, c4, c5, c6, c7, aE, U, c8, c9, da, fv, K, db, am int32
	var dc, dd, de, df, dg, dh, di, an, fw, dj, dk, aF, fx, ao, ap, dl int32
	var dm, fy, fz, fA, bm, V, fB, y, fC, fD, bn, bo, dn, do, dp, dq int32
	var W, aG, dr, ds, dt, fE, L, du, aq, dv, dw, dx, dy, ar, fF, dz int32
	var dA, dB, z, A, as, B, X, aH, dC, dD, dE, dF, dG, dH, dI, o int32
	var bp, fG, dJ, dK, bq, dL, at, dM, br, dN, au, dO, av, bs, dP, dQ int32
	var dR, dS, aI, dT, dU, dV, dW, dX, dY, Y, aJ, aK, fH, fI, aL, dZ int32
	var d0, d1, d2, d3, d4, aM, e, f, g, N, Z, aa, ab, d5, aN, d6 int32
	var d7, d8, d9, ea, eb, ac, p, q, ad, aO, ec, ed, aP, ee, ef, aQ int32
	var eg, eh, ei, ej, ek, el, fJ, em, bt, fK, en, eo int32
	_ = fI
	r = 0
	ep = m.G0
	b = ep - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eq {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		en = b
		eo = r
	}
ar:
	m.G0 = en + 48
	return eo
N:
	fK = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	en = bt
	eo = fK
	goto ar
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	bt = b
	goto N
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO == 0 {
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto k
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aP == 0 {
		goto l
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto l
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ == 0 {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eg {
		goto m
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eh
	if eh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto n
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ek {
		goto o
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if fJ == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	em = m.G1
	Fn6255(m, em+57179, ad, em+2714)
	a = m.M
	goto b
d:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aB == b9 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eL = m.G70
	if cd == cc {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	v = *(*int32)(unsafe.Add(a, uint32(eL)))
	if F == v {
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eM)+84))
	if ce&67108864 == 0 {
		goto as
	}
	eN = Fn6732(m, F, v)
	a = m.M
	ba = eN
O:
	if ba == 0 {
		goto r
	}
q:
	aC = m.G1
	Fn6255(m, aC+57142, 2352, aC+2714)
	a = m.M
	Fn6697(m, l1, b+40, b+36, b+32)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[131])))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	eW = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eV, bb, eW)
	a = m.M
	if ah == 0 {
		goto at
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		k = ah
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj + 1
	k = ah
P:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G32
	if e0 == e1 {
		goto au
	}
	G = 0
	S = k
	cq = -2147483648
	cr = b + 12
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	cs = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e2
	H = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[141])))
	if H == 0 {
		cB = G
		cC = S
		goto aw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
ax:
	ai = m.Env.PyObject_Vectorcall(m, S, cr, cq, H)
	a = m.M
	if G == 0 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto s
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	if ai != 0 {
		goto ay
	}
	cA = 0
	cB = cA
	cC = cA
aw:
	N = l1
	Z = cB
	aa = cC
	ab = 2354
S:
	d5 = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = ag
	if aN == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if u == 0 {
		ac = N
		p = Z
		q = aa
		ad = ab
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		ac = N
		p = Z
		q = aa
		ad = ab
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		ac = N
		p = Z
		q = aa
		ad = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ac = N
	p = Z
	q = aa
	ad = ab
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ag = a4
	t = a5
	u = a6
	goto d
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		ag = h
		t = i
		u = j
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		ag = h
		t = i
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = h
	t = i
	u = j
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ag = h
	t = i
	u = j
	goto d
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto f
w:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	az = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = a3
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	if az == bY {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	if Q == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if R == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bV
	if l2 == bV {
		a4 = aZ
		a5 = a0
		a6 = a1
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		a2 = l2
		a3 = aZ
		Q = a0
		R = a1
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	a2 = l2
	a3 = aZ
	Q = a0
	R = a1
	goto w
ap:
	er = m.G5
	if l2 == er {
		goto aB
	}
	bu = 0
	bv = 2350
	if l2 != 0 {
		goto aC
	}
	ac = l1
	p = 0
	q = bu
	ad = bv
	goto c
aB:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = ev
aD:
	C = *(*int32)(unsafe.Add(a, uint32(aR)))
	if C == 0 {
		goto aE
	}
	ew = m.G5
	if C != ew {
		goto aF
	}
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bw != 0 {
		aR = bw
		goto aD
	}
	aS = 0
	h = aS
	i = aS
	j = aS
aG:
	bz = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[131])))
	aU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[142])))
	ez = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aU, ez)
	a = m.M
	if ae == 0 {
		goto aH
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	d = ae
aJ:
	eD = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[143])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bD == 0 {
		goto aK
	}
	eF = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, aW, bC)
	a = m.M
	D = eF
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	if D == 0 {
		goto az
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = m.G32
	if eH == eI {
		goto aM
	}
	E = d
	aw = b + 12
	s = 0
	ax = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	bI = 0
	P = Fn6235(m, E, aw, ax, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	if s == bI {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto A
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	if P == bP {
		goto aA
	}
	bQ = Fn6701(m, l0, P, b+44)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	if bQ == 1 {
		goto aN
	}
	if bQ != 0 {
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = eK
	a3 = h
	Q = i
	R = j
	goto w
aC:
	es = m.G1
	et = m.G16
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetString(m, eu, es+68829)
	a = m.M
	ac = l1
	p = 0
	q = bu
	ad = bv
	goto c
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bx + 1
aO:
	aT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = by + 1
aP:
	ex = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	h = C
	i = aT
	j = ex
	goto aG
aH:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto W
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bB, eB)
	a = m.M
	if eC != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a4 = h
	a5 = i
	a6 = j
	goto v
W:
	aV = Fn6258(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	if aV == 0 {
		a4 = h
		a5 = i
		a6 = j
		goto v
	}
	d = aV
	goto aJ
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aK:
	eG = m.Env.PyObject_GetAttr(m, aW, bC)
	a = m.M
	D = eG
	goto aL
aM:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bE {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bE + 1
aR:
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	aX = 3
	aY = b + 8
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		E = O
		aw = aY
		s = af
		ax = aX
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		E = O
		aw = aY
		s = af
		ax = aX
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = O
	aw = aY
	s = af
	ax = aX
	goto z
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bT {
		goto B
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU
	if bU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bt = b
	goto N
a:
	N = e
	Z = 0
	aa = f
	ab = g
	goto S
X:
	e = l1
	f = 0
	g = 2354
	goto a
g:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if A == aH {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if z == 0 {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto E
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dI = *(*int32)(unsafe.Add(a, uint32(X)+92))
	o = *(*int32)(unsafe.Add(a, uint32(dI)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(dI))) = bp
	if o == bp {
		goto aT
	}
	fG = m.G5
	if o != fG {
		goto aU
	}
aT:
	if o == 0 {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	dN = 0
	au = dN
	dO = bp
	av = dN
aV:
	Fn6697(m, X, b+28, b+24, b+20)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(X)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dO
	if aI == dR {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if av == 0 {
		goto H
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto H
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	if au == 0 {
		goto I
	}
	dX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dX {
		goto I
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aK == 0 {
		goto Z
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if fH == Y {
		goto Z
	}
	fI = m.Env.PyException_SetTraceback(m, aK, Y)
	a = m.M
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(X)+88))
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = aK
	if aL == 0 {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	if Y == 0 {
		goto L
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d3 {
		goto L
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d4
	if d4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	e = X
	f = aM
	g = as
	goto a
aa:
	dB = 0
	z = l
	A = dB
	as = aD
	B = dB
	goto g
e:
	dm = 0
	fy = m.G34
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn6734(m, l1, fz)
	a = m.M
	if fA != 0 {
		goto aW
	}
	e = l1
	f = dm
	g = 2352
	goto a
r:
	e4 = m.G71
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cF == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e4)))
	if I == w {
		goto M
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(e5)+84))
	if cG&67108864 == 0 {
		goto aX
	}
	e6 = Fn6732(m, I, w)
	a = m.M
	bi = e6
ab:
	if bi == 0 {
		goto e
	}
M:
	cL = m.G1
	Fn6255(m, cL+57142, 2352, cL+2714)
	a = m.M
	Fn6697(m, l1, b+32, b+36, b+40)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cM + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	fe = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[144])))
	ff = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cO == 0 {
		goto aZ
	}
	fg = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, T, cN)
	a = m.M
	l = fg
a0:
	aD = 2356
	if l == 0 {
		c3 = aD
		goto ac
	}
	cP = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[131])))
	bj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[144])))
	fj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fi, bj, fj)
	a = m.M
	if ak == 0 {
		goto a1
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		n = ak
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ + 1
	n = ak
ad:
	fn = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[145])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cU == 0 {
		goto a2
	}
	fp = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, n, cT)
	a = m.M
	J = fp
a3:
	if J != 0 {
		goto a4
	}
	z = l
	A = n
	as = aD
	B = 0
	goto g
as:
	eO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if -1 < eP {
		goto i
	}
	if -1 < ce {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if eQ&1073741824 == 0 {
		goto i
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if eR&64 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if a7 == 0 {
		goto a5
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cf < 1 {
		goto r
	}
	cg = cf
	a8 = a7 + 16
a6:
	eS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eS == v {
		goto q
	}
	ch = cg + -1
	if ch == 0 {
		goto r
	}
	cg = ch
	a8 = a8 + 4
	goto a6
i:
	eU = m.Env.PyErr_GivenExceptionMatches(m, F, v)
	a = m.M
	ba = eU
	goto O
a5:
	a9 = F
a7:
	if a9 == 0 {
		goto a8
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if ci != v {
		a9 = ci
		goto a7
	}
	goto q
a8:
	eT = m.G23
	ba = base.B2i32(v == eT)
	goto O
at:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a9
	}
	eX = m.G20
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, ck, eY)
	a = m.M
	if eZ == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cl = Fn6258(m, bb)
	a = m.M
	if cl == 0 {
		goto X
	}
	k = cl
	goto P
au:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm + 1
ba:
	cn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cn + 1
bb:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	G = bd
	S = bc
	cq = 1
	cr = b + 8
	goto av
ay:
	aj = 0
	e3 = m.G5
	Fn6291(m, ai, aj, aj, e3)
	a = m.M
	be = 2354
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cD {
		e = l1
		f = aj
		g = be
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	if cE != 0 {
		e = l1
		f = aj
		g = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = l1
	f = aj
	g = be
	goto a
aX:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+84))
	if -1 < e8 {
		goto j
	}
	if -1 < cG {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if e9&1073741824 == 0 {
		goto j
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if fa&64 == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bf == 0 {
		goto bc
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if cH < 1 {
		goto e
	}
	cI = cH
	bg = bf + 16
bd:
	fb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fb == w {
		goto M
	}
	cJ = cI + -1
	if cJ == 0 {
		goto e
	}
	cI = cJ
	bg = bg + 4
	goto bd
j:
	fd = m.Env.PyErr_GivenExceptionMatches(m, I, w)
	a = m.M
	bi = fd
	goto ab
bc:
	bh = I
be:
	if bh == 0 {
		goto bf
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if cK != w {
		bh = cK
		goto be
	}
	goto M
bf:
	fc = m.G23
	bi = base.B2i32(w == fc)
	goto ab
aZ:
	fh = m.Env.PyObject_GetAttr(m, T, cN)
	a = m.M
	l = fh
	goto a0
h:
	dl = 0
	z = dl
	A = dl
	as = ao
	B = ap
	goto g
bg:
	aF = 0
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn6291(m, fx, aF, aF, aF)
	a = m.M
	ao = 2358
	ap = aF
	goto h
bh:
	ft = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fu = m.G32
	if ft == fu {
		goto bi
	}
	aE = 0
	U = x
	c8 = -2147483648
	c9 = b + 12
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	da = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fv
	K = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[141])))
	if K == 0 {
		dh = aE
		di = U
		goto bk
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = db + 1
bl:
	am = m.Env.PyObject_Vectorcall(m, U, c9, c8, K)
	a = m.M
	Fn6160(m, aE)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	if am != 0 {
		goto bm
	}
	dg = 0
	dh = dg
	di = dg
bk:
	z = dh
	A = di
	as = al
	B = 0
	goto g
ac:
	ao = c3
	ap = 0
	goto h
a1:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bn
	}
	fk = m.G20
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cR, fl)
	a = m.M
	if fm == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cS = Fn6258(m, bj)
	a = m.M
	if cS == 0 {
		goto aa
	}
	n = cS
	goto ad
a2:
	fq = m.Env.PyObject_GetAttr(m, n, cT)
	a = m.M
	J = fq
	goto a3
a4:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto ah
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	cX = 0
	cY = Fn6847(m, l, J)
	a = m.M
	if cY < cX {
		z = l
		A = cX
		as = aD
		B = J
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto ai
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	if cY == 0 {
		goto bg
	}
	al = 2357
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[139])))
	x = Fn6228(m, fs)
	a = m.M
	if x != 0 {
		goto bh
	}
	c3 = al
	goto ac
bi:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c4 + 1
bo:
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c5 + 1
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	aE = bl
	U = bk
	c8 = 1
	c9 = b + 8
	goto bj
bm:
	an = 0
	fw = m.G5
	Fn6291(m, am, an, an, fw)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		ao = al
		ap = an
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		ao = al
		ap = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = al
	ap = an
	goto h
aW:
	bm = m.G1
	Fn6255(m, bm+57142, 2352, bm+2714)
	a = m.M
	Fn6697(m, l1, b+40, b+36, b+32)
	a = m.M
	V = 2360
	fB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[139])))
	y = Fn6228(m, fB)
	a = m.M
	if y == 0 {
		e = l1
		f = dm
		g = V
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fD = m.G32
	if fC == fD {
		goto bq
	}
	W = y
	aG = 0
	dr = -2147483648
	ds = b + 12
br:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	dt = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	L = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[141])))
	if L == 0 {
		N = l1
		Z = W
		aa = aG
		ab = V
		goto S
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < du {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = du + 1
bs:
	aq = m.Env.PyObject_Vectorcall(m, W, ds, dr, L)
	a = m.M
	Fn6160(m, aG)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	dx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	if aq != 0 {
		goto bt
	}
	e = l1
	f = 0
	g = V
	goto a
bq:
	bn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dn + 1
bu:
	do = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = do + 1
bv:
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	W = bn
	aG = bo
	dr = 1
	ds = b + 8
	goto br
bt:
	ar = 0
	fF = m.G5
	Fn6291(m, aq, ar, ar, fF)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		e = l1
		f = ar
		g = V
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		e = l1
		f = ar
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = l1
	f = ar
	g = V
	goto a
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dL {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dL + 1
bw:
	at = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if at != 0 {
		goto bx
	}
	br = 0
ao:
	au = br
	dO = o
	av = bq
	goto aV
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		br = at
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dM + 1
	br = at
	goto ao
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
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 62234
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29282
	bf = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto E
	}
	ag = j + 7868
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
	bi = m.Env.PyErr_Format(m, bh, j+107279, b)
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
	Fn6255(m, a2+62208, 3080, a2+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 62234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, v+107279, b+32)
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
	m.Env.PyErr_SetString(m, bm, bk+53379)
	a = m.M
	e = 3086
a:
	aL = m.G1
	Fn6255(m, aL+62208, e, aL+2714)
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
	a7 = Fn6687(m, l3, l1+l2<<2, b+64, H, b+96, l2, C, a6+62234, H)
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
	ag = j + 8549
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
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[152])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[153])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[154])))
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
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d3, b, E, d4, ax, ay, a7, az, a8, aA, a9, aB, ba, aC, bb, aD int32
	var bc, aE, bd, aF, be, d5, d6, bf, d7, bg, d8, bh, F, bi, d9, bj int32
	var ea, bk, G, bl, eb, bm, ec, bn, H, bo, ed, bp, ee, bq, I, br int32
	var ef, bs, eg, bt, J, eh, aG, ei, aH, ej, aI, bu, aJ, bv, aK, bw int32
	var aL, bx, aM, by, aN, bz, aO, bA, aP, bB, bC, ek, bD, el, bE, aQ int32
	var bF, em, bG, en, bH, aR, bI, eo, bJ, ep, bK, aS, bL, eq, bM, er int32
	var bN, aT, bO, es, bP, et, bQ, K, eu, bR, bS, ev, ew, ex, c, u int32
	var v, w, x, ey, ez, eA, bT, eB, eC, eD, eE, bU, bV, aa, bW, bX int32
	var y, bY, eF, aU, eG, L, bZ, b0, eH, eI, eJ, b1, d, b2, eK, aV int32
	var eL, N, b3, b4, eM, eN, eO, b5, e, b6, eP, aW, eQ, O, b7, b8 int32
	var eR, eS, eT, b9, h, P, f, ca, eU, eV, eW, cb, eX, eY, eZ, cc int32
	var e0, e1, e2, cd, e3, e4, e5, e6, e7, aX, aY, ce, cf, cg, ch, ci int32
	var Q, z, cj, i, ck, cl, cm, cn, co, cp, cq, cr, aZ, e8, e9, R int32
	var p, cs, ct, cu, cv, fa, cw, a0, fb, cx, cy, cz, cA, q, S, cB int32
	var cC, T, cD, A, cE, cF, cG, cH, cI, cJ, cK, cL, r, fc, fd, fe int32
	var cM, cN, cO, ab, a1, ff, fg, fh, cP, cQ, fi, fj, g, cR, cS, cT int32
	var fk, s, cU, fl, fm, ac, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, a2, c6, c7, c8, c9, U, V, W, X, da, db, dc, dd, de, df int32
	var j, k, l, n, o, t, B, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, a3, C, D, dr, ds, ad, a4, a5, dt, ae, Y, du, dv, af int32
	var dw, dx, ag, dy, dz, ah, dA, dB, ai, dC, dD, aj, dE, dF, ak, dG int32
	var dH, al, dI, dJ, am, dK, dL, a6, an, fn, fo, fp, ao, dM, dN, ap int32
	var dO, dP, aq, dQ, dR, ar, dS, dT, as, dU, dV, at, dW, dX, au, dY int32
	var dZ, av, d0, d1, d2, Z int32
	var aw, fq, fr, fs, ft int64
	_, _, _ = eu, ex, fp
	d3 = m.G0
	b = d3 - 144
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	E = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
	fq = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	if l3 == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto f
	}
	if ax == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 29282
	eu = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto av
	}
	bR = K + 7868
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	if l2 < 3 {
		goto ax
	}
	bS = 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, K+107279, b)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP
	if dP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto h
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at == 0 {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if au == 0 {
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av == 0 {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d0 {
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d1
	if d1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	d2 = m.G1
	Fn7312(m, d2+85120, 553, d2+3488)
	a = m.M
	Z = 0
e:
	m.G0 = b + 144
	return Z
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	if dN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 29282
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, an+107279, b+32)
	a = m.M
	goto f
a:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
az:
	eB = m.G26
	if c == eB {
		goto P
	}
	eC = m.G14
	if c == eC {
		goto P
	}
	eD = m.G5
	if c != eD {
		goto aA
	}
P:
	eE = m.G26
	bV = base.B2i32(c == eE)
aB:
	if bV == 0 {
		goto aC
	}
	y = c
o:
	bY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[160])))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[161])))
	eG = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aU, eG)
	a = m.M
	if L == 0 {
		goto aD
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		d = L
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ + 1
	d = L
Q:
	b2 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[160])))
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[162])))
	eL = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aV, eL)
	a = m.M
	if N == 0 {
		goto aE
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		e = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b3 + 1
	e = N
R:
	b6 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[160])))
	aW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[163])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aW, eQ)
	a = m.M
	if O == 0 {
		goto aF
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		h = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b7 + 1
	h = O
S:
	P = 628
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aG
	}
	da = h
	db = 0
	dc = e
	dd = d
	de = P
aH:
	df = 0
	j = df
	k = da
	l = db
	n = dc
	o = dd
	t = df
	B = de
b:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if l == 0 {
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto p
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto r
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dn
	if dn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		goto s
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	dq = m.G1
	Fn7312(m, dq+85120, B, dq+3488)
	a = m.M
	a3 = 0
	if t == a3 {
		ad = a3
		goto t
	}
	C = a3
	D = t
u:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		ad = C
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		ad = C
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ad = C
t:
	ae = y
	Y = ad
aI:
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto U
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj == 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if al == 0 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if am == 0 {
		Z = Y
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		Z = Y
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		Z = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Z = Y
	goto e
G:
	switch l2 + -3 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aJ
	default:
		goto au
	}
H:
	d5 = m.G1
	d6 = Fn7418(m, l3, l1+l2<<2, b+64, b+112, l2, ax, d5+87756)
	a = m.M
	if d6 < 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bf != 0 {
		F = bf
		goto aK
	}
	d7 = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bg {
		goto aL
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bg + 1
aL:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	F = bh
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi != 0 {
		G = bi
		goto aM
	}
	d9 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bj {
		goto aN
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bj + 1
aN:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	G = bk
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bl != 0 {
		H = bl
		goto aO
	}
	eb = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bm {
		goto aP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bm + 1
aP:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	H = bn
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bo != 0 {
		I = bo
		goto aQ
	}
	ed = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bp {
		goto aR
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp + 1
aR:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	I = bq
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if br != 0 {
		J = br
		goto aS
	}
	ef = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bs {
		goto aT
	}
	eg = m.G26
	*(*int32)(unsafe.Add(a, uint32(eg))) = bs + 1
aT:
	bt = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	J = bt
aS:
	if 2 < uint32(l2) {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if eh != 0 {
		goto aU
	}
	a6 = l2
	goto n
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	goto H
J:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto I
K:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	goto J
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	goto K
M:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	goto L
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	goto M
O:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	goto N
at:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	goto O
aU:
	aG = l2 + 1
	if aG == 3 {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b+112+aG<<2)))
	if ei == 0 {
		a6 = aG
		goto n
	}
	aH = l2 + 2
	if aH == 3 {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b+112+aH<<2)))
	if ej == 0 {
		a6 = aH
		goto n
	}
	c = H
	u = F
	v = G
	w = I
	x = J
	goto a
V:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bz + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	bC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bC != 0 {
		aQ = bC
		goto a6
	}
	ek = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bD {
		goto a7
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bD + 1
a7:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	aQ = bE
a6:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		aR = bF
		goto a8
	}
	em = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bG {
		goto a9
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bG + 1
a9:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	aR = bH
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI != 0 {
		aS = bI
		goto ba
	}
	eo = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bJ {
		goto bb
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bJ + 1
bb:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	aS = bK
ba:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		aT = bL
		goto bc
	}
	eq = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bM {
		goto bd
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bM + 1
bd:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	aT = bN
bc:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		c = aS
		u = aQ
		v = aR
		w = aT
		x = bO
		goto a
	}
	es = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < bP {
		goto be
	}
	et = m.G26
	*(*int32)(unsafe.Add(a, uint32(et))) = bP + 1
be:
	bQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	c = aS
	u = aQ
	v = aR
	w = aT
	x = bQ
	goto a
W:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = by + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto V
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bx + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	goto W
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bw + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	goto X
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bv + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	goto Y
aJ:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	goto Z
av:
	bR = K + 8549
	goto aw
ax:
	bS = 3
	goto ay
C:
	dt = m.G1
	Fn7312(m, dt+85120, a5, dt+3488)
	a = m.M
	ae = a4
	Y = 0
	goto aI
aA:
	bU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aB
	}
	a4 = c
	a5 = 622
	goto C
aC:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		a4 = c
		a5 = 623
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		y = aa
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		y = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = aa
	goto o
D:
	a4 = y
	a5 = 624
	goto C
aD:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto bk
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, b0, eI)
	a = m.M
	if eJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	b1 = Fn7319(m, aU)
	a = m.M
	if b1 == 0 {
		goto D
	}
	d = b1
	goto Q
c:
	da = 0
	db = U
	dc = V
	dd = W
	de = X
	goto aH
aa:
	c9 = 0
	U = c9
	V = c9
	W = d
	X = 625
	goto c
aE:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bl
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b4, eN)
	a = m.M
	if eO == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	b5 = Fn7319(m, aV)
	a = m.M
	if b5 == 0 {
		goto aa
	}
	e = b5
	goto R
ab:
	U = 0
	V = c7
	W = d
	X = c8
	goto c
ac:
	c7 = e
	c8 = 626
	goto ab
aF:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto bm
	}
	eR = m.G20
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, b8, eS)
	a = m.M
	if eT == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	b9 = Fn7319(m, aW)
	a = m.M
	if b9 == 0 {
		goto ac
	}
	h = b9
	goto S
aG:
	ca = 0
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[164])))
	eW = m.Env.PyDict_SetItem(m, f, eV, ez)
	a = m.M
	if !(ca <= eW) {
		j = f
		k = h
		l = ca
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cb = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[165])))
	eZ = m.Env.PyDict_SetItem(m, f, eY, ey)
	a = m.M
	if !(cb <= eZ) {
		j = f
		k = h
		l = cb
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cc = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[166])))
	e2 = m.Env.PyDict_SetItem(m, f, e1, u)
	a = m.M
	if !(cc <= e2) {
		j = f
		k = h
		l = cc
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cd = 0
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[167])))
	e5 = m.Env.PyDict_SetItem(m, f, e4, y)
	a = m.M
	if !(cd <= e5) {
		j = f
		k = h
		l = 0
		n = e
		o = d
		t = cd
		B = P
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G32
	if e6 == e7 {
		goto bn
	}
	ci = b + 68
	Q = e
	z = 0
	cj = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	i = Fn7310(m, Q, ci, cj)
	a = m.M
	if z == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	aZ = 0
	if i != 0 {
		goto bp
	}
	c7 = aZ
	c8 = 625
	goto ab
bn:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ce {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ce + 1
bq:
	cf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cf {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cf + 1
br:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	ci = b + 64
	Q = aX
	z = aY
	cj = 3
	goto bo
bp:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e9 = m.G32
	if e8 != e9 {
		goto bs
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cs {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cs + 1
bt:
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ct {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ct + 1
bu:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	fa = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[168])))
	if cw == 0 {
		goto bv
	}
	q = cw
	S = R
	cB = b + 64
	cC = 1
	T = p
bw:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cD + 1
bx:
	A = m.Env.PyObject_Vectorcall(m, S, cB, cC, q)
	a = m.M
	if T == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	if A == 0 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto by
	}
	fc = m.G1
	fd = m.G6
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+53379)
	a = m.M
al:
	c6 = m.G1
	Fn7312(m, c6+85120, 635, c6+3488)
	a = m.M
	C = 0
	D = A
	goto u
bv:
	cy = 624
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	U = i
	V = aZ
	W = R
	X = cy
	goto c
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fb = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[168])))
	if cx != a0 {
		q = cx
		S = d
		cB = b + 68
		cC = -2147483648
		T = a0
		goto bw
	}
	U = i
	V = 0
	W = d
	X = 624
	goto c
am:
	U = i
	V = aZ
	W = R
	X = cy
	goto c
by:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cN = b + 68
	cO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[169])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[170])))
	if a1 != ff {
		goto bA
	}
	cP = 24
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab+cP)))
	if cQ == 0 {
		goto an
	}
	fi = m.T0[cQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, cN, -2147483646, 0)
	a = m.M
	g = fi
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if g == 0 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	fk = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[171])))
	if s == 0 {
		goto bE
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
bF:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[172])))
	ac = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483647), s)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto aq
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto ar
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if ac == 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto as
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		C = c3
		D = A
		goto u
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	C = c5
	D = A
	goto u
an:
	fj = m.Env.PyObject_VectorcallDict(m, ab, cN, int32(-2147483646), int32(0))
	a = m.M
	g = fj
	goto bC
bA:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+85)))
	if fg&8 == 0 {
		goto an
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	cP = fh
	goto bB
bE:
	a2 = 0
	j = a2
	k = a2
	l = a2
	n = g
	o = g
	t = A
	B = 635
	goto b
}
func Fn7994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, dt, b, du, aj, ak, aE, dv, dw, x, ad, dx, dy, dz, ae, aF int32
	var I, dA, aG, dB, aH, dC, af, dD, dE, dF, aI, aJ, dG, c, aK, dH int32
	var dI, aL, dJ, dK, dL, h, dM, dN, dO, dP, aM, aN, aO, aP, aQ, aR int32
	var dQ, dR, aS, dS, dT, dU, z, aT, aU, dV, dW, aV, dX, al, dY, J int32
	var aW, aX, dZ, d0, d1, aY, e, aZ, d2, am, d3, K, a0, a1, d4, d5 int32
	var d6, a2, q, d7, a3, d8, a4, d9, ea, r, a5, a6, eb, ec, an, ao int32
	var a7, a8, a9, ba, L, A, bb, bc, bd, N, be, bf, bg, bh, ed, ee int32
	var ap, aq, bi, bj, bk, bl, B, bm, O, bn, l, bo, bp, bq, br, bs int32
	var bt, ef, eg, eh, ei, bu, bv, bw, bx, ej, by, ek, el, bz, em, en int32
	var eo, i, ep, eq, er, es, bA, bB, bC, bD, bE, et, eu, bF, ev, ew int32
	var ex, C, bG, bH, ey, ez, bI, eA, ar, eB, P, bJ, bK, eC, eD, eE int32
	var bL, f, bM, eF, as, eG, Q, bN, bO, eH, eI, eJ, bP, s, eK, bQ int32
	var eL, bR, eM, eN, t, bS, bT, eO, eP, at, au, bU, bV, bW, bX, R int32
	var D, bY, bZ, b0, S, b1, b2, b3, b4, eQ, eR, av, aw, b5, b6, b7 int32
	var b8, E, b9, T, ca, n, cb, cc, cd, ce, cf, cg, eS, eT, eU, eV int32
	var ch, ci, cj, ck, eW, cl, eX, eY, cm, eZ, e0, e1, j, e2, e3, e4 int32
	var e5, cn, co, cp, cq, cr, e6, e7, cs, e8, e9, fa, F, ct, cu, fb int32
	var fc, cv, fd, ax, fe, U, cw, cx, ff, fg, fh, cy, g, cz, fi, ay int32
	var fj, V, cA, cB, fk, fl, fm, cC, u, fn, fo, az, aA, cD, cE, cF int32
	var cG, W, G, cH, cI, cJ, X, cK, cL, cM, cN, fp, fq, aB, aC, cO int32
	var cP, cQ, cR, H, Y, cS, cT, o, cU, cV, cW, cX, cY, cZ, fr, fs int32
	var ft, fu, c0, v, w, c1, c2, c3, c4, c5, c6, c7, c8, fv, fw, p int32
	var c9, Z, da, db, dc, dd, de, df, aa, dg, dh, di, dj, dk, dl, ag int32
	var ah, k, dm, d, dn, ab, do, dp, y, ai, dq, dr, ds, ac int32
	var fx int64
	_, _ = dz, dF
	aD = 0
	dt = m.G0
	b = dt - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	du = m.G1
	fx = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fx
	if l3 == aD {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 78615
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 107899
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, af+107279, b)
	a = m.M
d:
	ds = m.G1
	Fn7830(m, ds+78575, 187, ds+2662)
	a = m.M
	ac = 0
f:
	m.G0 = b + 64
	return ac
u:
	if c == 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = m.G9
	dI = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[175])))
	if aK == dH {
		goto ax
	}
	dJ = m.G10
	if aK != dJ {
		goto ay
	}
ax:
	dK = Fn7973(m, c, aL)
	a = m.M
	h = dK
az:
	if h != 0 {
		goto aA
	}
	d = 191
a:
	dn = m.G1
	Fn7830(m, dn+78575, d, dn+2662)
	a = m.M
aB:
	ab = 0
v:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		y = ab
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		y = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = ab
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == 0 {
		ac = y
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dq {
		ac = y
		goto f
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dr
	if dr != 0 {
		ac = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ac = y
	goto f
aC:
	dG = m.Env.PyObject_GetAttr(m, I, aG)
	a = m.M
	c = dG
	goto u
aD:
	if x == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
i:
	dA = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[174])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aH == 0 {
		goto aC
	}
	dC = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, I, aG)
	a = m.M
	c = dC
	goto u
s:
	if l2 != 1 {
		goto av
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	I = ae
	goto i
t:
	dv = m.G1
	dw = Fn7962(m, l3, l1+l2<<2, b+56, b+52, l2, aj, dv+78615)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dw < 0 {
		goto aD
	}
	if l2 != 0 {
		I = x
		goto i
	}
	if x != 0 {
		I = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 78615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 107899
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, ad+107279, b+32)
	a = m.M
	goto d
au:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	goto t
b:
	dm = m.G1
	Fn7830(m, dm+78575, k, dm+2662)
	a = m.M
	goto aB
g:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	k = ag
	goto b
w:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	di = 194
	if aa == 0 {
		k = di
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dj {
		k = di
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dk
	dl = 194
	if dk != 0 {
		k = dl
		goto b
	}
	ag = dl
	ah = aa
	goto g
j:
	aa = 0
	goto w
y:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	dc = 201
	if Z == 0 {
		k = dc
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dd {
		k = dc
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = de
	df = 201
	if de == 0 {
		ag = df
		ah = Z
		goto g
	}
	k = df
	goto b
k:
	Z = 0
	goto y
c:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		ab = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c9 + 1
	ab = p
	goto v
A:
	fw = m.G14
	p = fw
	goto c
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	fv = m.G26
	if c6 == 0 {
		p = fv
		goto c
	}
	goto A
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		k = 208
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	c5 = 208
	if c4 != 0 {
		k = c5
		goto b
	}
	ag = c5
	ah = g
	goto g
e:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		k = v
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 == 0 {
		ag = v
		ah = w
		goto g
	}
	k = v
	goto b
D:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G9
	dR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[176])))
	if aR == dQ {
		goto aG
	}
	dS = m.G10
	if aR != dS {
		goto aH
	}
aG:
	dT = Fn7973(m, c, aS)
	a = m.M
	z = dT
aI:
	if z != 0 {
		goto aJ
	}
	d = 193
	goto a
aw:
	aN = m.G1
	Fn7830(m, aN+78575, 188, aN+2662)
	a = m.M
	y = 0
	goto h
ay:
	dL = m.Env.PyObject_GetItem(m, c, aL)
	a = m.M
	h = dL
	goto az
aA:
	dM = m.G26
	if h == dM {
		goto G
	}
	dN = m.G14
	if h == dN {
		goto G
	}
	dO = m.G5
	if h != dO {
		goto aK
	}
G:
	dP = m.G26
	aO = base.B2i32(h == dP)
	goto D
aK:
	aM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto D
	}
	v = 191
	w = h
	goto e
F:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G9
	el = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[177])))
	if by == ek {
		goto aL
	}
	em = m.G10
	if by != em {
		goto aM
	}
aL:
	en = Fn7973(m, c, bz)
	a = m.M
	i = en
aN:
	if i != 0 {
		goto aO
	}
	d = 198
	goto a
aH:
	dU = m.Env.PyObject_GetItem(m, c, aS)
	a = m.M
	z = dU
	goto aI
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	dV = m.G5
	dW = m.G26
	if z != dV {
		p = dW
		goto c
	}
	aV = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[178])))
	al = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[179])))
	dY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dX, al, dY)
	a = m.M
	if J == 0 {
		goto aP
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		e = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aW + 1
	e = J
I:
	aZ = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[178])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[180])))
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d2, am, d3)
	a = m.M
	if K == 0 {
		goto aQ
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		q = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	q = K
J:
	d7 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[181])))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if a4 == 0 {
		goto aR
	}
	d9 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, q, a3)
	a = m.M
	r = d9
aS:
	if r == 0 {
		aa = q
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ec = m.G32
	if eb == ec {
		goto aT
	}
	L = r
	A = 0
	bb = b + 60
	bc = -2147483648
aU:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	N = Fn7829(m, L, bb, bc)
	a = m.M
	if A == bd {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if N == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G32
	if ed == ee {
		goto aV
	}
	B = 0
	bm = b + 60
	O = e
	bn = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	l = Fn7829(m, O, bm, bn)
	a = m.M
	if B == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	if l != 0 {
		goto aX
	}
	d = 194
	goto a
aP:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto O
	}
	dZ = m.G20
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, aX, d0)
	a = m.M
	if d1 != 0 {
		goto aY
	}
	d = 194
	goto a
O:
	aY = Fn7833(m, al)
	a = m.M
	if aY != 0 {
		e = aY
		goto I
	}
	d = 194
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aQ:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aZ
	}
	d4 = m.G20
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, a1, d5)
	a = m.M
	if d6 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a2 = Fn7833(m, am)
	a = m.M
	if a2 == 0 {
		goto j
	}
	q = a2
	goto J
aR:
	ea = m.Env.PyObject_GetAttr(m, q, a3)
	a = m.M
	r = ea
	goto aS
aT:
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
a0:
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto P
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	L = an
	A = ao
	bb = b + 56
	bc = 1
	goto aU
aV:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj + 1
a3:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto Q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	B = aq
	bm = b + 56
	O = ap
	bn = 2
	goto aW
aX:
	ef = m.G26
	if l == ef {
		goto R
	}
	eg = m.G14
	if l == eg {
		goto R
	}
	eh = m.G5
	if l != eh {
		goto a4
	}
R:
	ei = m.G26
	bv = base.B2i32(l == ei)
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ej = m.G26
	if bv == 0 {
		p = ej
		goto c
	}
	goto F
a4:
	bu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto a5
	}
	v = 194
	w = l
	goto e
aM:
	eo = m.Env.PyObject_GetItem(m, c, bz)
	a = m.M
	i = eo
	goto aN
aO:
	ep = m.G26
	if i == ep {
		goto T
	}
	eq = m.G14
	if i == eq {
		goto T
	}
	er = m.G5
	if i != er {
		goto a6
	}
T:
	es = m.G26
	bB = base.B2i32(i == es)
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if bB == 0 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G9
	eu = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[182])))
	if bE == et {
		goto a8
	}
	ev = m.G10
	if bE != ev {
		goto a9
	}
a8:
	ew = Fn7973(m, c, bF)
	a = m.M
	C = ew
ba:
	if C != 0 {
		goto bb
	}
	d = 200
	goto a
a6:
	bA = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto a7
	}
	v = 198
	w = i
	goto e
V:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G9
	eY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[183])))
	if cl == eX {
		goto bc
	}
	eZ = m.G10
	if cl != eZ {
		goto bd
	}
bc:
	e0 = Fn7973(m, c, cm)
	a = m.M
	j = e0
be:
	if j != 0 {
		goto bf
	}
	d = 205
	goto a
a9:
	ex = m.Env.PyObject_GetItem(m, c, bF)
	a = m.M
	C = ex
	goto ba
bb:
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	ey = m.G5
	ez = m.G26
	if C != ey {
		p = ez
		goto c
	}
	bI = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[178])))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[179])))
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eA, ar, eB)
	a = m.M
	if P == 0 {
		goto bg
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		f = P
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	f = P
X:
	bM = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[178])))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[177])))
	eG = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eF, as, eG)
	a = m.M
	if Q == 0 {
		goto bh
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		s = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN + 1
	s = Q
Y:
	eK = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[184])))
	eL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bR == 0 {
		goto bi
	}
	eM = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, s, bQ)
	a = m.M
	t = eM
bj:
	if t == 0 {
		Z = s
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	eO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eP = m.G32
	if eO == eP {
		goto bk
	}
	R = t
	D = 0
	bY = b + 60
	bZ = -2147483648
bl:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	S = Fn7829(m, R, bY, bZ)
	a = m.M
	if D == b0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if S == 0 {
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G32
	if eQ == eR {
		goto bm
	}
	E = 0
	b9 = b + 60
	T = f
	ca = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	n = Fn7829(m, T, b9, ca)
	a = m.M
	if E == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	if n != 0 {
		goto bo
	}
	d = 201
	goto a
bg:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto ad
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bK, eD)
	a = m.M
	if eE != 0 {
		goto bp
	}
	d = 201
	goto a
ad:
	bL = Fn7833(m, ar)
	a = m.M
	if bL != 0 {
		f = bL
		goto X
	}
	d = 201
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bh:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bq
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bO, eI)
	a = m.M
	if eJ == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	bP = Fn7833(m, as)
	a = m.M
	if bP == 0 {
		goto k
	}
	s = bP
	goto Y
bi:
	eN = m.Env.PyObject_GetAttr(m, s, bQ)
	a = m.M
	t = eN
	goto bj
bk:
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
br:
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bV + 1
bs:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto ae
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	R = at
	D = au
	bY = b + 56
	bZ = 1
	goto bl
bm:
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b5 + 1
bt:
	b6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b6 + 1
bu:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto af
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	E = aw
	b9 = b + 56
	T = av
	ca = 2
	goto bn
bo:
	eS = m.G26
	if n == eS {
		goto ag
	}
	eT = m.G14
	if n == eT {
		goto ag
	}
	eU = m.G5
	if n != eU {
		goto bv
	}
ag:
	eV = m.G26
	ci = base.B2i32(n == eV)
bw:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	eW = m.G26
	if ci == 0 {
		p = eW
		goto c
	}
	goto V
bv:
	ch = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= ch {
		ci = ch
		goto bw
	}
	v = 201
	w = n
	goto e
bd:
	e1 = m.Env.PyObject_GetItem(m, c, cm)
	a = m.M
	j = e1
	goto be
bf:
	e2 = m.G26
	if j == e2 {
		goto ai
	}
	e3 = m.G14
	if j == e3 {
		goto ai
	}
	e4 = m.G5
	if j != e4 {
		goto bx
	}
ai:
	e5 = m.G26
	co = base.B2i32(j == e5)
by:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto aj
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if co == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = m.G9
	e7 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[185])))
	if cr == e6 {
		goto bz
	}
	e8 = m.G10
	if cr != e8 {
		goto bA
	}
bz:
	e9 = Fn7973(m, c, cs)
	a = m.M
	F = e9
bB:
	if F != 0 {
		goto bC
	}
	d = 207
	goto a
bx:
	cn = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cn {
		co = cn
		goto by
	}
	v = 205
	w = j
	goto e
bA:
	fa = m.Env.PyObject_GetItem(m, c, cs)
	a = m.M
	F = fa
	goto bB
bC:
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	fb = m.G5
	fc = m.G26
	if F != fb {
		p = fc
		goto c
	}
	cv = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[178])))
	ax = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[179])))
	fe = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fd, ax, fe)
	a = m.M
	if U == 0 {
		goto bD
	}
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		g = U
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cw + 1
	g = U
al:
	cz = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[178])))
	ay = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[186])))
	fj = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fi, ay, fj)
	a = m.M
	if V == 0 {
		goto bE
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		u = V
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cA + 1
	u = V
am:
	fn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fo = m.G32
	if fn == fo {
		goto bF
	}
	W = u
	G = 0
	cH = b + 60
	cI = -2147483648
bG:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	X = Fn7829(m, W, cH, cI)
	a = m.M
	if G == cJ {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	if X == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fq = m.G32
	if fp == fq {
		goto bH
	}
	H = 0
	Y = g
	cS = b + 60
	cT = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	o = Fn7829(m, Y, cS, cT)
	a = m.M
	if H == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto ap
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	if o != 0 {
		goto bJ
	}
	d = 208
	goto a
bD:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aq
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cx, fg)
	a = m.M
	if fh != 0 {
		goto bK
	}
	d = 208
	goto a
aq:
	cy = Fn7833(m, ax)
	a = m.M
	if cy != 0 {
		g = cy
		goto al
	}
	d = 208
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bE:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bL
	}
	fk = m.G20
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cB, fl)
	a = m.M
	if fm == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cC = Fn7833(m, ay)
	a = m.M
	if cC == 0 {
		goto l
	}
	u = cC
	goto am
bF:
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cD {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cD + 1
bM:
	cE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cE {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cE + 1
bN:
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto ar
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	W = az
	G = aA
	cH = b + 56
	cI = 1
	goto bG
bH:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cO {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cO + 1
bO:
	cP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cP + 1
bP:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto as
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	H = aC
	Y = aB
	cS = b + 56
	cT = 2
	goto bI
bJ:
	fr = m.G26
	if o == fr {
		goto at
	}
	fs = m.G14
	if o == fs {
		goto at
	}
	ft = m.G5
	if o != ft {
		goto bQ
	}
at:
	fu = m.G26
	c6 = base.B2i32(o == fu)
	goto B
bQ:
	c0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= c0 {
		c6 = c0
		goto B
	}
	v = 208
	w = o
	goto e
}
