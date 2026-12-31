//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p84"
	"unsafe"
)

func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bu, eh, aS, aT, bv, aU, bw, aV, ei, ej, bx, ek, by, el int32
	var bz, aW, em, aw, en, eo, ep, ax, bA, bB, ay, bC, aX, aY, bD, eq int32
	var bE, er, bF, p, E, aZ, bG, es, z, bH, Y, et, bI, bJ, bK, eu int32
	var ev, ew, az, bL, bM, bN, bO, bP, ex, ey, d, bQ, bR, ez, bS, a0 int32
	var bT, bU, bV, eA, eB, a1, a2, e, eC, bW, eD, eE, eF, eG, eH, bX int32
	var bY, bZ, F, b0, eI, a3, b1, eJ, eK, a4, h, ac, ad, ae, eL, a5 int32
	var G, eM, b2, a6, b3, a7, b4, eN, H, t, q, b5, w, b6, b7, eO int32
	var eP, I, b8, a8, b9, ca, cb, cc, cd, eQ, eR, eS, a9, eT, eU, ce int32
	var eV, cf, eW, eX, eY, eZ, Z, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var x, A, aA, cp, e0, i, e1, J, e2, v, e3, e4, e5, af, ba, bb int32
	var cq, cr, bc, bd, cs, be, e6, bf, ct, e7, cu, bg, cv, bh, bi, cw int32
	var cx, bj, cy, e8, u, aB, e9, fa, cz, cA, ag, ah, cB, aC, cC, cD int32
	var cE, cF, fb, cG, cH, aD, cI, cJ, cK, aE, cL, cM, cN, aF, cO, cP int32
	var cQ, aG, cR, cS, cT, cU, cV, fc, fd, cW, cX, fe, cY, ff, cZ, c0 int32
	var fg, c1, c2, c3, c4, c5, f, g, B, C, c, K, fh, bk, L, fi int32
	var c6, bl, c7, bm, c8, fj, N, r, s, c9, fk, aa, da, fl, fm, db int32
	var O, dc, dd, fn, de, df, dg, dh, di, dj, dk, dl, dm, dn, fo, ab int32
	var bn, fp, fq, bo, do, dp, fr, aH, dq, dr, ds, aI, dt, du, bp, ai int32
	var fs, P, D, ft, dv, fu, fv, fw, fx, fy, bq, dw, br, dx, fz, dy int32
	var bs, dz, fA, fB, bt, fC, aJ, dA, aK, dB, dC, dD, dE, aL, dF, dG int32
	var dH, dI, dJ, dK, dL, aM, dM, dN, dO, dP, aj, ak, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, j, k, l, n, o, aN, dY, dZ, aO, d0, d1, al int32
	var am, an, ao, ap, aP, d2, d3, fD, Q, R, S, T, aq, ar, as, at int32
	var d4, d5, U, y, V, W, X, d6, d7, d8, d9, ea, eb, aQ, ec, ed int32
	var aR, ee, ef, au, av int32
	var fE int64
	_, _, _ = ep, et, ew
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bu = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eh
	fE = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	if l3 == 0 {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto m
	}
	if aS == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 12690
	et = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto am
	}
	bI = Y + 7868
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto ao
	}
	bJ = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto aq
	}
	bK = Y + 29282
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, Y+107279, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	bN = m.G1
	Fn2591(m, bN+12668, 925, bN+2886)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 96
	return av
h:
	if U == 0 {
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto o
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if X == 0 {
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d8 {
		goto p
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	if d9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if aQ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if aR == 0 {
		au = y
		av = V
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		au = y
		av = V
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef
	if ef != 0 {
		au = y
		av = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	au = y
	av = V
	goto g
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = aq
	y = b
	V = ar
	W = as
	X = at
	goto h
d:
	if z == 0 {
		U = Q
		y = b
		V = R
		W = S
		X = T
		goto h
	}
	aq = Q
	ar = R
	as = S
	at = T
	goto s
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	fD = m.G1
	Fn2591(m, fD+12668, ap, al)
	a = m.M
	Q = am
	R = 0
	S = an
	T = ao
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	bP = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	d = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ez = m.G1
	bS = ez + 2886
	if d != 0 {
		goto au
	}
	a0 = 0
	j = bS
	k = a0
	l = a0
	n = a0
	o = 933
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	al = j
	am = k
	an = l
	ao = n
	ap = o
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[4])))
	z = Fn2583(m, es, b+76, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto as
	}
	bH = 0
	al = bG + 2886
	am = bH
	an = aZ
	ao = bH
	ap = 932
	goto e
T:
	switch l2 + -1 {
	case 0:
		aX = 0
		goto X
	case 1:
		goto av
	default:
		goto al
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
U:
	aV = 0
	ei = m.G1
	ej = Fn2694(m, l3, l1+l2<<2, b+72, aV, b+64, l2, aS, ei+12690, aV)
	a = m.M
	if ej < aV {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx != 0 {
		aW = bx
		goto aw
	}
	ek = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < by {
		goto ax
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	aW = bz
aw:
	if l2 != 0 {
		p = aW
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if em != 0 {
		p = aW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 12690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 107899
	en = m.G16
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, aw+107279, b+32)
	a = m.M
	goto m
V:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto U
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bv + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if aX != 0 {
		p = aX
		goto i
	}
	eq = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto aB
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
aB:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	p = bF
	goto i
av:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	aX = ay
	goto X
am:
	bI = Y + 8549
	goto an
ao:
	bJ = 1
	goto ap
aq:
	bK = Y + 107899
	goto ar
au:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if d != z {
		goto aD
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if bV <= 1073741823 {
		goto aE
	}
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+87)))
	if eB&4 != 0 {
		goto aF
	}
	a1 = 0
	f = a1
	g = a1
	B = bT
	C = a1
	c = d
c:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bk = fh
aG:
	L = *(*int32)(unsafe.Add(a, uint32(bk)))
	if L == 0 {
		goto aH
	}
	fi = m.G5
	if L != fi {
		goto aI
	}
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if c6 != 0 {
		bk = c6
		goto aG
	}
	bl = 0
	N = bl
	r = bl
	s = bl
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		aa = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = fk
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	da = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[6])))
	db = 0
	O = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if aa == db {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	fn = m.G1
	if O == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	if r == dg {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		ab = c
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = fo
aM:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[7])))
	bo = m.Env.PyObject_VectorcallMethod(m, fq, b+72, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	if ab == bn {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fr = m.G1
	if bo != 0 {
		goto aN
	}
	j = fr + 2886
	k = c
	l = f
	n = g
	o = 953
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(p))) = bV + 1
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
Z:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	j = dS
	k = dT
	l = dU
	n = dV
	o = dW
	goto b
aF:
	a2 = 0
	e = Fn2708(m, d, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	eC = m.G1
	bW = 938
	if e == 0 {
		j = eC + 2886
		k = d
		l = a2
		n = 0
		o = bW
		goto b
	}
	eD = m.G26
	if e == eD {
		goto aa
	}
	eE = m.G14
	if e == eE {
		goto aa
	}
	eF = m.G5
	if e != eF {
		goto aO
	}
aa:
	eG = m.G26
	bZ = base.B2i32(e == eG)
aP:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ != 0 {
		goto aQ
	}
	if 1073741823 < F {
		goto ab
	}
	b0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eI = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[5])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		a4 = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[5])))
	a4 = eK
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	h = a4
j:
	if d != 0 {
		goto aS
	}
	ac = 933
aT:
	if d != 0 {
		goto aU
	}
	ad = bS
aV:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	a5 = eL
aW:
	G = *(*int32)(unsafe.Add(a, uint32(a5)))
	if G == 0 {
		goto aX
	}
	eM = m.G5
	if G != eM {
		goto aY
	}
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if b2 != 0 {
		a5 = b2
		goto aW
	}
	a6 = 0
	H = a6
	t = a6
	q = a6
aZ:
	b5 = 0
	w = Fn2708(m, d, 2, b5)
	a = m.M
	if w != 0 {
		goto a0
	}
	x = 0
	A = 943
ac:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if cp == aA {
		i = b5
		goto a1
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	i = e0
a1:
	e1 = m.G52
	J = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = m.G56
	if i == J {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	if i == v {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+84))
	if -1 < e4 {
		goto ad
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e5&64 == 0 {
		goto ad
	}
	if J == 0 {
		goto a2
	}
	af = 1
	if i == J {
		u = af
		goto a
	}
	if i == v {
		u = af
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ba != 0 {
		goto a3
	}
	bb = i
a4:
	if bb == 0 {
		goto a5
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cq != J {
		bb = cq
		goto a4
	}
	u = af
a:
	aB = u
B:
	cz = aB
a6:
	if cz == 0 {
		ah = A
		goto a7
	}
A:
	cA = m.G1
	Fn2591(m, cA+12668, A, cA+2886)
	a = m.M
	Fn2705(m, ae, b+92, b+84, b+88)
	a = m.M
	ag = Fn2708(m, d, 2, 0)
	a = m.M
	if ag != 0 {
		goto a8
	}
	ah = 946
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = H
	if aC == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	fb = m.G1
	if t != 0 {
		goto a9
	}
	j = fb + 2886
	k = d
	l = x
	n = h
	o = ah
	goto b
aO:
	eH = m.G1
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aP
	}
	j = eH + 2886
	k = d
	l = bX
	n = 0
	o = bW
	goto b
aQ:
	if !(F < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if F == 1073741823 {
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		h = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = e
	goto j
aS:
	ac = 0
	goto aT
aU:
	ad = 0
	goto aV
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b3 + 1
ba:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
bb:
	eN = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	t = eN
	q = a7
	goto aZ
ae:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = c2
	g = h
	B = c3
	C = c4
	c = c5
	goto c
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 + 1
bc:
	b7 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	I = m.Env.PyObject_VectorcallMethod(m, eP, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b8 < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
E:
	if I != 0 {
		goto be
	}
	x = 0
	A = 943
	goto ac
bd:
	a8 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = a8
bg:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto E
bf:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9
	goto bg
be:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = b + 76
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[9])))
	eS = m.G33
	a9 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eR != a9 {
		goto bh
	}
	ce = 24
bi:
	eV = m.G33
	cf = *(*int32)(unsafe.Add(a, uint32(eV+ce)))
	if cf == 0 {
		goto af
	}
	eW = m.G33
	eX = m.T0[cf].(func(*base.Module, int32, int32, int32, int32) int32)(m, eW, cd, -2147483646, 0)
	a = m.M
	Z = eX
bj:
	if Z != 0 {
		goto bk
	}
	x = I
	A = 944
	goto ac
af:
	eY = m.G33
	eZ = m.Env.PyObject_VectorcallDict(m, eY, cd, int32(-2147483646), int32(0))
	a = m.M
	Z = eZ
	goto bj
bh:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+85)))
	if eT&8 == 0 {
		goto af
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ce = eU
	goto bi
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if q == ci {
		goto F
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if H == 0 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if t == 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	c2 = I
	c3 = ac
	c4 = ad
	c5 = Z
	goto ae
a9:
	ff = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if cZ <= 1073741823 {
		goto bl
	}
	j = ff + 2886
	k = d
	l = x
	n = h
	o = ah
	goto b
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = H
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	if aG == cR {
		goto K
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if q == 0 {
		goto L
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	fc = m.G1
	if t != 0 {
		goto bm
	}
	f = x
	g = h
	B = A
	C = fc + 2886
	c = ag
	goto c
ad:
	e9 = m.Env.PyErr_GivenExceptionMatches(m, i, J)
	a = m.M
	if e9 != 0 {
		goto A
	}
	fa = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	cz = fa
	goto a6
a2:
	cu = 1
	if i == v {
		u = cu
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bg == 0 {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= cv {
		goto bo
	}
	aB = 0
	goto B
a5:
	e6 = m.G23
	if J == e6 {
		u = af
		goto a
	}
	bf = i
bp:
	if bf == 0 {
		goto bq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if ct != v {
		bf = ct
		goto bp
	}
	u = af
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= cr) {
		aB = 0
		goto B
	}
	bc = ba + 16
	bd = cr + -1
br:
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(cs == J) | base.B2i32(cs == v)
	if be != 0 {
		u = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto br
	}
	u = be
	goto a
bq:
	e7 = m.G23
	aB = base.B2i32(v == e7)
	goto B
bn:
	bj = i
bs:
	if bj == 0 {
		goto bt
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cy != v {
		bj = cy
		goto bs
	}
	u = cu
	goto a
bo:
	bh = bg + 16
	bi = cv + -1
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	cx = base.B2i32(cw == v)
	if cw == v {
		u = cx
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bu
	}
	u = cx
	goto a
bt:
	e8 = m.G23
	u = base.B2i32(v == e8)
	goto a
bm:
	fd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(cW <= 1073741823) {
		f = x
		g = h
		B = A
		C = fd + 2886
		c = ag
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	fe = m.G1
	cY = fe + 2886
	if cX == 0 {
		c2 = x
		c3 = A
		c4 = cY
		c5 = ag
		goto ae
	}
	f = x
	g = h
	B = A
	C = cY
	c = ag
	goto c
bl:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	fg = m.G1
	c1 = fg + 2886
	if c0 != 0 {
		j = c1
		k = d
		l = x
		n = h
		o = ah
		goto b
	}
	dS = c1
	dT = d
	dU = x
	dV = h
	dW = ah
	dX = t
	goto Z
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 + 1
bv:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bw:
	fj = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	r = bm
	s = fj
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Q = c
	R = bo
	S = f
	T = g
	goto d
aL:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto M
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	ai = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fs = m.G56
	if ai == bp {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fs)))
	if P != D {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 0
	aK = ai
by:
	dB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dD + 1
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = N
	if aL == 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG
	if dG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if r == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if s != 0 {
		goto bA
	}
	Q = c
	R = p
	S = f
	T = g
	goto d
k:
	dL = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = N
	if aM == 0 {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	if r == 0 {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if O != 0 {
		goto bB
	}
	aj = 949
bC:
	if O != 0 {
		goto bD
	}
	ak = fn + 2886
bE:
	if s != 0 {
		goto bF
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if dv&67108864 == 0 {
		goto bG
	}
	fu = Fn2704(m, P, D)
	a = m.M
	bt = fu
ai:
	if bt == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aJ = fC
aj:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = dA
	if aJ == dA {
		goto O
	}
	aK = aJ
	goto by
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto l
	}
	if -1 < dv {
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if fx&1073741824 == 0 {
		goto l
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fy&64 == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bq == 0 {
		goto bH
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if dw < 1 {
		goto k
	}
	br = bq + 16
	dx = dw
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(br)))
	if fz == D {
		aJ = ai
		goto aj
	}
	dy = dx + -1
	if dy == 0 {
		goto k
	}
	br = br + 4
	dx = dy
	goto bI
l:
	fB = m.Env.PyErr_GivenExceptionMatches(m, P, D)
	a = m.M
	bt = fB
	goto ai
bH:
	bs = P
bJ:
	if bs == 0 {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dz != D {
		bs = dz
		goto bJ
	}
	aJ = ai
	goto aj
bK:
	fA = m.G23
	bt = base.B2i32(D == fA)
	goto ai
bA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dJ <= 1073741823) {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Q = c
	R = p
	S = f
	T = g
	goto d
bB:
	aj = B
	goto bC
bD:
	ak = C
	goto bE
bF:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dQ <= 1073741823) {
		j = ak
		k = c
		l = f
		n = g
		o = aj
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR == 0 {
		dS = ak
		dT = c
		dU = f
		dV = g
		dW = aj
		dX = s
		goto Z
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cj, b, ck, j, D, E, at, F, au, G, cl, cm, cn, H, av int32
	var co, cp, aw, cq, cr, cs, ct, ax, cu, cv, cw, cx, ay, cy, cz, cA int32
	var cB, az, cC, cD, cE, cF, aA, cG, cH, cI, cJ, I, aB, cK, cL, aC int32
	var cM, cN, cO, cP, aD, cQ, cR, cS, cT, aE, cU, cV, cW, cX, aF, cY int32
	var cZ, c0, c1, aG, c2, c3, c4, c5, aH, c6, c7, c8, c9, aI, da, db int32
	var dc, dd, aJ, de, df, dg, dh, aK, di, dj, dk, dl, aL, dm, dn, do int32
	var dp, aM, dq, dr, ds, J, aN, dt, du, aO, dv, dw, dx, dy, aP, dz int32
	var dA, aQ, r, aR, s, aS, dB, aT, dC, aU, t, aV, dD, aW, dE, aX int32
	var u, dF, K, dG, L, aY, N, aZ, dH, O, a0, dI, dJ, a1, dK, dL int32
	var dM, dN, a2, dO, dP, dQ, dR, a3, dS, dT, dU, dV, a4, dW, dX, dY int32
	var dZ, a5, d0, d1, d2, d3, P, a6, d4, d5, a7, d6, d7, d8, d9, a8 int32
	var ea, eb, ec, ed, a9, ee, ef, eg, eh, ba, ei, ej, ek, el, bb, em int32
	var en, eo, ep, bc, eq, er, es, et, bd, eu, ev, ew, ex, be, ey, ez int32
	var eA, eB, bf, eC, eD, eE, eF, bg, eG, eH, eI, eJ, bh, eK, eL, eM int32
	var Q, bi, eN, eO, bj, eP, eQ, eR, eS, bk, eT, eU, bl, v, bm, R int32
	var bn, eV, bo, eW, bp, S, bq, eX, br, eY, bs, w, eZ, e0, e1, f int32
	var g, h, bt, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, x, bu, e2, bv, bw, y int32
	var e3, e4, bx, by, bz, bA, bB, c, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, z, d, b2, e5, e6, e7, b3, e8, e9, fa, n, b4, fb, fc int32
	var fd, fe, e, o, p, b5, b6, k, l, b7, q, i, b8, b9, aq, A int32
	var ca, cb, cc, cd, B, ff, fg, fh, ar, C, ce, cf, cg, ch, ci int32
	_, _, _ = e1, e3, fh
	as = 0
	cj = m.G0
	b = cj - 288
	m.G0 = b
	base.MemoryFill(m, b+176, as, int32(104))
	ck = m.G1
	base.MemoryCopy(m, b+64, ck+766800, int32(108))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 62903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29282
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, w+107279, b)
	a = m.M
d:
	ar = 0
q:
	C = *(*int32)(unsafe.Add(a, uint32(b+176+ar)))
	if C == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	cg = ar + 4
	if cg != 104 {
		ar = cg
		goto q
	}
	ch = m.G1
	Fn3811(m, ch+62874, 1427, ch+1634)
	a = m.M
	ci = 0
r:
	m.G0 = b + 288
	return ci
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 62903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, B+107279, b+32)
	a = m.M
	goto d
b:
	bt = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+264))
	U = *(*int32)(unsafe.Add(a, uint32(b)+260))
	V = *(*int32)(unsafe.Add(a, uint32(b)+256))
	W = *(*int32)(unsafe.Add(a, uint32(b)+252))
	X = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+220))
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+196))
	al = *(*int32)(unsafe.Add(a, uint32(b)+192))
	am = *(*int32)(unsafe.Add(a, uint32(b)+188))
	an = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+176))
	x = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[11])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	if bu < 1 {
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if e2 != 112 {
		goto m
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12]))) = bw
	y = *(*int32)(unsafe.Add(a, uint32(bv+943860+bw<<2)+2528))
	base.MemoryFill(m, y, int32(0), int32(112))
	e3 = m.Env.PyObject_Init(m, y, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	c = y
s:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ap
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bD {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bE + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = am
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bF + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bG {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bG + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aj
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bI {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bI + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bK {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bK + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ag
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bL + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bM {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bM + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bN + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ac
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bP + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bQ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aa
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Z
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = X
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bU + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bV + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bY + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
S:
	z = 1480
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = c
		l = z
		goto a
	}
	b2 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[13])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[14])))
	e7 = m.Env.PyDict_SetItem(m, d, e5, e6)
	a = m.M
	if e7 < 0 {
		goto f
	}
	b3 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[15])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[14])))
	fa = m.Env.PyDict_SetItem(m, d, e8, e9)
	a = m.M
	if fa < 0 {
		goto f
	}
	n = m.G1
	b4 = 0
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	fe = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	e = Fn3795(m, n+766908, b4, fb, c, fc, fd, fe)
	a = m.M
	if e == b4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		q = e
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = e
	i = c
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aq = 0
T:
	A = *(*int32)(unsafe.Add(a, uint32(b+176+aq)))
	if A == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	cc = aq + 4
	if cc != 104 {
		aq = cc
		goto T
	}
	ci = q
	goto r
i:
	if l2 != 2 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aY {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aY + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	dH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dH != 0 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a0 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
W:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dI != 0 {
		goto Y
	}
	dJ = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < a1 {
		goto Z
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = a1 + 1
Z:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dL
Y:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dM != 0 {
		goto aa
	}
	dN = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < a2 {
		goto ab
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = a2 + 1
ab:
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
aa:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dQ != 0 {
		goto ac
	}
	dR = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < a3 {
		goto ad
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = a3 + 1
ad:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dT
ac:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dU != 0 {
		goto ae
	}
	dV = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < a4 {
		goto af
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = a4 + 1
af:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dX
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dY != 0 {
		goto ag
	}
	dZ = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < a5 {
		goto ah
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = a5 + 1
ah:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d1
ag:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d2 != 0 {
		goto ai
	}
	d3 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = P
ai:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d4 != 0 {
		goto ak
	}
	d5 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < a7 {
		goto al
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = a7 + 1
al:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
ak:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d8 != 0 {
		goto am
	}
	d9 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < a8 {
		goto an
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = a8 + 1
an:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
am:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ec != 0 {
		goto ao
	}
	ed = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a9 {
		goto ap
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a9 + 1
ap:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
ao:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eg != 0 {
		goto aq
	}
	eh = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ba {
		goto ar
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = ba + 1
ar:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
aq:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ek != 0 {
		goto as
	}
	el = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bb {
		goto at
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bb + 1
at:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = en
as:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eo != 0 {
		goto au
	}
	ep = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bc {
		goto av
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bc + 1
av:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
au:
	es = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if es != 0 {
		goto aw
	}
	et = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bd {
		goto ax
	}
	eu = m.G26
	*(*int32)(unsafe.Add(a, uint32(eu))) = bd + 1
ax:
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ev
aw:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ew != 0 {
		goto ay
	}
	ex = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < be {
		goto az
	}
	ey = m.G14
	*(*int32)(unsafe.Add(a, uint32(ey))) = be + 1
az:
	ez = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ez
ay:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eA != 0 {
		goto aA
	}
	eB = m.G14
	bf = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bf {
		goto aB
	}
	eC = m.G14
	*(*int32)(unsafe.Add(a, uint32(eC))) = bf + 1
aB:
	eD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eD
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eE != 0 {
		goto aC
	}
	eF = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bg {
		goto aD
	}
	eG = m.G14
	*(*int32)(unsafe.Add(a, uint32(eG))) = bg + 1
aD:
	eH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eH
aC:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eI != 0 {
		goto aE
	}
	eJ = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bh {
		goto aF
	}
	eK = m.G26
	*(*int32)(unsafe.Add(a, uint32(eK))) = bh + 1
aF:
	eL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eL
aE:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eM != 0 {
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
aG:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eN != 0 {
		goto aI
	}
	eO = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < bj {
		goto aJ
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = bj + 1
aJ:
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eQ
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eR != 0 {
		goto aK
	}
	eS = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < bk {
		goto aL
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = bk + 1
aL:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eU
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bl != 0 {
		R = bl
		goto aM
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = v
	R = v
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bn != 0 {
		S = bn
		goto aO
	}
	eV = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bo {
		goto aP
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bo + 1
aP:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bp
	S = bp
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bq != 0 {
		f = bq
		g = S
		h = R
		goto b
	}
	eX = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < br {
		goto aQ
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = br + 1
aQ:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	f = bs
	g = S
	h = R
	goto b
j:
	G = 0
	cl = m.G1
	cm = Fn3972(m, l3, l1+l2<<2, b+64, G, b+176, l2, D, cl+62903, G)
	a = m.M
	if cm < G {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cn != 0 {
		goto aR
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
aR:
	co = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if co != 0 {
		goto aT
	}
	cp = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aw {
		goto aU
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aw + 1
aU:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cr
aT:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cs != 0 {
		goto aV
	}
	ct = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ax {
		goto aW
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax + 1
aW:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cv
aV:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cw != 0 {
		goto aX
	}
	cx = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ay {
		goto aY
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = ay + 1
aY:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cz
aX:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cA != 0 {
		goto aZ
	}
	cB = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < az {
		goto a0
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = az + 1
a0:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cE != 0 {
		goto a1
	}
	cF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aA {
		goto a2
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA + 1
a2:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cH
a1:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cI != 0 {
		goto a3
	}
	cJ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[10])))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = I
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cK != 0 {
		goto a5
	}
	cL = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aC {
		goto a6
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aC + 1
a6:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
a5:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cO != 0 {
		goto a7
	}
	cP = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aD {
		goto a8
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aD + 1
a8:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cR
a7:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cS != 0 {
		goto a9
	}
	cT = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aE {
		goto ba
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aE + 1
ba:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cV
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cW != 0 {
		goto bb
	}
	cX = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aF {
		goto bc
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aF + 1
bc:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cZ
bb:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c0 != 0 {
		goto bd
	}
	c1 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aG {
		goto be
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aG + 1
be:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c4 != 0 {
		goto bf
	}
	c5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aH {
		goto bg
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aH + 1
bg:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c7
bf:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c8 != 0 {
		goto bh
	}
	c9 = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aI {
		goto bi
	}
	da = m.G26
	*(*int32)(unsafe.Add(a, uint32(da))) = aI + 1
bi:
	db = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = db
bh:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dc != 0 {
		goto bj
	}
	dd = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aJ {
		goto bk
	}
	de = m.G14
	*(*int32)(unsafe.Add(a, uint32(de))) = aJ + 1
bk:
	df = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = df
bj:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dg != 0 {
		goto bl
	}
	dh = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aK {
		goto bm
	}
	di = m.G14
	*(*int32)(unsafe.Add(a, uint32(di))) = aK + 1
bm:
	dj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dk != 0 {
		goto bn
	}
	dl = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aL {
		goto bo
	}
	dm = m.G14
	*(*int32)(unsafe.Add(a, uint32(dm))) = aL + 1
bo:
	dn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dn
bn:
	do = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if do != 0 {
		goto bp
	}
	dp = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aM {
		goto bq
	}
	dq = m.G26
	*(*int32)(unsafe.Add(a, uint32(dq))) = aM + 1
bq:
	dr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dr
bp:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ds != 0 {
		goto br
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
br:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dt != 0 {
		goto bt
	}
	du = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aO {
		goto bu
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = aO + 1
bu:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
bt:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dx != 0 {
		goto bv
	}
	dy = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aP {
		goto bw
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = aP + 1
bw:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dA
bv:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aQ != 0 {
		s = aQ
		goto bx
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = r
	s = r
bx:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aS != 0 {
		t = aS
		goto bz
	}
	dB = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aT {
		goto bA
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aT + 1
bA:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	t = aU
bz:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aV != 0 {
		u = aV
		goto bB
	}
	dD = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aW {
		goto bC
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aW + 1
bC:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aX
	u = aX
bB:
	if 1 < uint32(l2) {
		f = u
		g = t
		h = s
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if dF == 0 {
		cd = l2
		goto l
	}
	K = l2 + 1
	if K == 2 {
		f = u
		g = t
		h = s
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b+176+K<<2)))
	if dG == 0 {
		cd = K
		goto l
	}
	f = u
	g = t
	h = s
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	goto j
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	goto k
a:
	b7 = m.G1
	Fn3811(m, b7+62874, l, b7+1634)
	a = m.M
	q = 0
	i = k
	goto c
m:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	bx = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if bx != 0 {
		c = bx
		goto s
	}
	by = 1427
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		k = bz
		l = by
		goto a
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	k = bB
	l = by
	goto a
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		k = c
		l = z
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		k = c
		l = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	l = z
	goto a
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, ci, b, cj, c, v, w, ay, ck, cl, cm, x, az, cn, y, aA int32
	var co, cp, aB, cq, cr, cs, ct, z, aC, cu, A, aD, cv, B, aE, cw int32
	var C, aF, cx, D, aG, cy, E, aH, cz, F, aI, cA, cB, aJ, cC, cD int32
	var cE, cF, aK, cG, cH, cI, cJ, aL, cK, cL, cM, cN, aM, cO, cP, cQ int32
	var cR, aN, cS, cT, cU, cV, aO, cW, cX, cY, cZ, aP, c0, c1, c2, c3 int32
	var aQ, c4, c5, c6, G, aR, c7, H, aS, c8, I, aT, c9, J, aU, da int32
	var K, aV, db, L, aW, dc, N, aX, dd, O, aY, de, P, aZ, df, Q int32
	var a0, dg, R, a1, dh, di, a2, dj, dk, dl, S, a3, dm, dn, a4, do int32
	var dp, a5, o, a6, T, a7, U, a8, V, a9, W, dq, X, ba, dr, ds int32
	var bb, dt, du, dv, dw, Y, bc, dx, Z, bd, dy, aa, be, dz, ab, bf int32
	var dA, ac, bg, dB, ad, bh, dC, ae, bi, dD, dE, bj, dF, dG, dH, dI int32
	var bk, dJ, dK, dL, dM, bl, dN, dO, dP, dQ, bm, dR, dS, dT, dU, bn int32
	var dV, dW, dX, dY, bo, dZ, d0, d1, d2, bp, d3, d4, d5, d6, bq, d7 int32
	var d8, d9, af, br, ea, ag, bs, eb, ah, bt, ec, ai, bu, ed, aj, bv int32
	var ee, ak, bw, ef, al, bx, eg, am, by, eh, an, bz, ei, ao, bA, ej int32
	var ap, bB, ek, el, bC, em, en, eo, aq, bD, ep, eq, bE, er, es, bF int32
	var p, bG, i, et, bH, bI, eu, ev, ew, ar, q, bJ, bK, bL, bM, j int32
	var as, bN, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, at, e4, k, bO, bP, e5, e6, e7, bQ, e, e8, bR, e9 int32
	var bS, fa, fb, g, r, bT, fc, fd, l, n, bU, bV, au, av, bW, bX int32
	var f, d, s, t, fe, h, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, aw, u, ce, cf, cg, ch int32
	_ = ew
	ax = 0
	ci = m.G0
	b = ci - 320
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(132))
	cj = m.G1
	base.MemoryCopy(m, b+176, cj+799536, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 4455
	et = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	if -1 < l2 {
		goto u
	}
	bH = i + 8549
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if -1 < l2 {
		goto w
	}
	bI = i + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, i+107279, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bL = ar + 4
	if bL != 132 {
		ar = bL
		goto y
	}
	bM = m.G1
	Fn5882(m, bM+4431, 1386, bM+1538)
	a = m.M
	ch = 0
z:
	m.G0 = b + 320
	return ch
d:
	bN = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[21])))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[22])))
	e4 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, e3, at, e4)
	a = m.M
	if k == 0 {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	e = k
m:
	e8 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[23])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if bS == 0 {
		goto B
	}
	fa = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, e, bR)
	a = m.M
	g = fa
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bT = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fd = m.G32
	if fc == fd {
		goto E
	}
	f = g
	d = 0
	s = b + 176 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	fe = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[24])))
	if h == 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bY + 1
G:
	bZ = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bZ == 0 {
		goto a
	}
	cd = bZ
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	cg = aw + 4
	if cg != 132 {
		aw = cg
		goto I
	}
	ch = cd
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ck = m.G1
	cl = Fn5937(m, l3, l1+l2<<2, b+176, b+32, l2, v, ck+4455)
	a = m.M
	if cl < 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cm != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cn != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if co != 0 {
		goto P
	}
	cp = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aB {
		goto Q
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aB + 1
Q:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
P:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cs != 0 {
		goto R
	}
	ct = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[20])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
R:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cu != 0 {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
T:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv != 0 {
		goto V
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
V:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cw != 0 {
		goto X
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
X:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cx != 0 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
Z:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cy != 0 {
		goto ab
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cz != 0 {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cA != 0 {
		goto af
	}
	cB = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aJ {
		goto ag
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aJ + 1
ag:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
af:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cE != 0 {
		goto ah
	}
	cF = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aK {
		goto ai
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aK + 1
ai:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cI != 0 {
		goto aj
	}
	cJ = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aL {
		goto ak
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aL + 1
ak:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cM != 0 {
		goto al
	}
	cN = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aM {
		goto am
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aM + 1
am:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cQ != 0 {
		goto an
	}
	cR = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aN {
		goto ao
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aN + 1
ao:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
an:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU != 0 {
		goto ap
	}
	cV = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aO {
		goto aq
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aO + 1
aq:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
ap:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cY != 0 {
		goto ar
	}
	cZ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aP {
		goto as
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aP + 1
as:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 != 0 {
		goto at
	}
	c3 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aQ {
		goto au
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ + 1
au:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c6 != 0 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c7 != 0 {
		goto ax
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
ax:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c8 != 0 {
		goto az
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c9 != 0 {
		goto aB
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
aB:
	da = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if da != 0 {
		goto aD
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
aD:
	db = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if db != 0 {
		goto aF
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dc != 0 {
		goto aH
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dd != 0 {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if de != 0 {
		goto aL
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
aL:
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if df != 0 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
aN:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dg != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a1 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dh != 0 {
		goto aR
	}
	di = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < a2 {
		goto aS
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = a2 + 1
aS:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
aR:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dl != 0 {
		goto aT
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a3 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
aT:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dm != 0 {
		goto aV
	}
	dn = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < a4 {
		goto aW
	}
	do = m.G26
	*(*int32)(unsafe.Add(a, uint32(do))) = a4 + 1
aW:
	dp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dp
aV:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a5 != 0 {
		as = a5
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dq != 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr != 0 {
		goto a0
	}
	ds = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bb {
		goto a1
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = bb + 1
a1:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
a0:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dv != 0 {
		goto a2
	}
	dw = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[20])))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
a2:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dx != 0 {
		goto a4
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a4:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dy != 0 {
		goto a6
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a6:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dz != 0 {
		goto a8
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a8:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dA != 0 {
		goto ba
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
ba:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dB != 0 {
		goto bc
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bh {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bh + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
bc:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dC != 0 {
		goto be
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
be:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dD != 0 {
		goto bg
	}
	dE = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bj {
		goto bh
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = bj + 1
bh:
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
bg:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dH != 0 {
		goto bi
	}
	dI = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < bk {
		goto bj
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bk + 1
bj:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dL != 0 {
		goto bk
	}
	dM = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bl {
		goto bl
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bl + 1
bl:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
bk:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dP != 0 {
		goto bm
	}
	dQ = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bm {
		goto bn
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bm + 1
bn:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dT != 0 {
		goto bo
	}
	dU = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bn {
		goto bp
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = bn + 1
bp:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
bo:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dX != 0 {
		goto bq
	}
	dY = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bo {
		goto br
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo + 1
br:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d0
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d1 != 0 {
		goto bs
	}
	d2 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bp {
		goto bt
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bp + 1
bt:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d5 != 0 {
		goto bu
	}
	d6 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bq {
		goto bv
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bq + 1
bv:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d8
bu:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d9 != 0 {
		goto bw
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ea != 0 {
		goto by
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
by:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eb != 0 {
		goto bA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bA:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ec != 0 {
		goto bC
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
bC:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ed != 0 {
		goto bE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bE:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ee != 0 {
		goto bG
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bG:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ef != 0 {
		goto bI
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eg != 0 {
		goto bK
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bK:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eh != 0 {
		goto bM
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bM:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ei != 0 {
		goto bO
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
bO:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		goto bQ
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
bQ:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ek != 0 {
		goto bS
	}
	el = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bC {
		goto bT
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bC + 1
bT:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = en
bS:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eo != 0 {
		goto bU
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bD + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
bU:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ep != 0 {
		goto bW
	}
	eq = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto bX
	}
	er = m.G26
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
bX:
	es = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
bW:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bF != 0 {
		as = bF
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bG + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a9 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		W = U
		goto h
	}
	V = U
	a9 = a8
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a7 < 1073741824 {
		V = T
		a9 = a7
		goto q
	}
	W = T
	goto h
u:
	bH = i + 7868
	goto v
w:
	bI = i + 107899
	goto x
a:
	cc = m.G1
	Fn5882(m, cc+4431, 1694, cc+1538)
	a = m.M
	cd = 0
	goto H
A:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto bY
	}
	e5 = m.G20
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, bP, e6)
	a = m.M
	if e7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	bQ = Fn5889(m, at)
	a = m.M
	if bQ == 0 {
		goto a
	}
	e = bQ
	goto m
B:
	fb = m.Env.PyObject_GetAttr(m, e, bR)
	a = m.M
	g = fb
	goto C
r:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	ca = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto a
	}
	cb = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bU + 1
bZ:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
b0:
	au = 1
	av = b + 176
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 == 0 {
		cb = f
		goto r
	}
	goto a
	goto a
}
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, dz, b, c, dA, dB, ar, aX, dC, dD, dE, dF, dG, dH, aY, as int32
	var dI, aZ, dJ, dK, x, a0, a1, a2, a3, dL, dM, dN, dO, dP, a4, R int32
	var dQ, dR, dS, dT, a5, a6, at, au, av, aw, a7, a8, a9, ba, dU, ax int32
	var dV, S, bb, bc, dW, dX, dY, bd, ay, be, bf, dZ, az, d0, T, bg int32
	var bh, d1, d2, d3, bi, aA, bj, q, bk, d4, aB, d5, U, bl, bm, d6 int32
	var d7, d8, bn, r, d9, bo, aC, ea, bp, eb, ec, y, ed, ee, ac, ad int32
	var bq, br, bs, bt, V, K, bu, bv, ef, eg, z, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, aD, bI, bJ, ae, bK, bL, bM, bN, af int32
	var bO, bP, eh, aE, bQ, s, ei, bR, aF, ej, bS, ek, el, A, W, em int32
	var en, ag, aG, bT, bU, bV, bW, B, X, bX, bY, bZ, eo, C, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, ep, D, cc, cd, E, eq int32
	var ce, cf, er, es, cg, d, et, ch, ci, F, cj, ck, cl, ah, eu, G int32
	var cm, ev, ai, aH, cn, co, cp, cq, Y, L, cr, cs, aI, Z, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, ew, aJ, H, ex, cC, aK, cD, aL, cE int32
	var ey, k, l, n, ez, cF, aM, eA, cG, eB, eC, e, aj, eD, eE, eF int32
	var eG, eH, eI, eJ, cH, eK, eL, t, eM, cI, eN, cJ, eO, eP, aN, eQ int32
	var eR, eS, eT, aO, aa, cK, cL, cM, cN, cO, cP, cQ, cR, eU, ak, cS int32
	var cT, aP, aQ, o, N, O, cU, al, cV, cW, cX, cY, cZ, c0, c1, eV int32
	var c2, eW, c3, eX, c4, eY, eZ, e0, c5, e1, e2, e3, e4, P, c6, c7 int32
	var c8, c9, e5, e6, aR, da, db, I, u, i, v, w, aS, e7, e8, dc int32
	var e9, fa, fb, ab, p, dd, de, df, dg, fc, fd, fe, ff, fg, aT, dh int32
	var di, fh, fi, fj, fk, aU, fl, aV, fm, fn, dj, dk, fo, dl, aW, am int32
	var an, f, g, h, ao, dm, dn, do, dp, j, J, ap, dq, dr, aq, ds int32
	var dt, du, dv, fp, dw, fq, dx int32
	var dy int64
	Q = 0
	dz = m.G0
	b = dz - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dA {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		dx = Q
	}
ap:
	m.G0 = b + 32
	return dx
f:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dx = fq
	goto ap
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto f
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dt
	if dt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fp == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	dw = m.G1
	Fn6255(m, dw+48823, J, dw+2714)
	a = m.M
	goto d
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 0 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto j
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	if f == 0 {
		j = g
		J = h
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		j = g
		J = h
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		j = g
		J = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	J = h
	goto b
e:
	f = 0
	g = am
	h = an
	goto a
k:
	f = 0
	g = aW
	h = 409
	goto a
A:
	aW = 0
	goto k
l:
	dl = 0
	f = dl
	g = dl
	h = W
	goto a
c:
	Fn6160(m, I)
	a = m.M
	aS = 0
	Fn6160(m, aS)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6160(m, e7)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6160(m, e8)
	a = m.M
	dc = m.G1
	Fn6255(m, dc+48807, 410, dc+2714)
	a = m.M
	Fn6697(m, l1, b+16, b+20, b+24)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	ab = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if ab == aS {
		goto m
	}
	p = Fn6295(m, i, ab, 0)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto B
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if p == 0 {
		goto m
	}
	fc = m.G26
	if p == fc {
		goto D
	}
	fd = m.G14
	if p == fd {
		goto D
	}
	fe = m.G5
	if p != fe {
		goto aq
	}
D:
	ff = m.G26
	aT = base.B2i32(p == ff)
ar:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if aT < 0 {
		goto m
	}
	if aT != 0 {
		goto as
	}
	fh = m.Env.PyThreadState_Get(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6286(m, fh, fi, fj, fk)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
m:
	Fn6707(m, l1, v, u, w)
	a = m.M
	aW = aS
	goto k
n:
	aR = 0
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		am = aR
		an = W
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		am = aR
		an = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = 0
	g = aR
	h = W
	goto a
at:
	e5 = m.G4
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetObject(m, e6, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto n
o:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aQ
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	if al == cV {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto r
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	if o == c2 {
		goto s
	}
	eW = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[25])))
	eX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if c4 != 0 {
		goto au
	}
	eY = m.Env.PyObject_Call(m, o, c3, int32(0))
	a = m.M
	P = eY
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if P == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eV
	goto d
H:
	ei = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[26])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bS == 0 {
		goto av
	}
	ek = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, aF, bR)
	a = m.M
	A = ek
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	W = 409
	if A == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	en = m.G32
	if em == en {
		goto ax
	}
	B = 0
	X = s
	bX = b + 4
	bY = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	bZ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eo
	C = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[28])))
	if C == 0 {
		cb = B
		goto az
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aA:
	b1 = m.Env.PyObject_Vectorcall(m, X, bX, bY, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b1
	if B == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto K
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	if b1 != 0 {
		goto aB
	}
	cb = ca
az:
	f = cb
	g = 0
	h = W
	goto a
L:
	bQ = 0
	f = bQ
	g = bQ
	h = 413
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	goto d
M:
	bk = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[29])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[30])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aB, d5)
	a = m.M
	if U == 0 {
		goto aC
	}
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		r = U
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
	r = U
N:
	d9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[26])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bp == 0 {
		goto aD
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aC, bo)
	a = m.M
	y = eb
aE:
	if y != 0 {
		goto aF
	}
	f = 0
	g = r
	h = 413
	goto a
O:
	f = 0
	g = bj
	h = 412
	goto a
P:
	bj = 0
	goto O
Q:
	if a9 == 0 {
		goto aG
	}
	ba = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[29])))
	ax = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[31])))
	dV = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dU, ax, dV)
	a = m.M
	if S == 0 {
		goto aH
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	s = S
	goto H
ao:
	if l2 == 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a8 {
		aE = l2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8 + 1
	aE = l2
	goto u
an:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = dy
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dy
	if l2 != 0 {
		goto aJ
	}
	I = 0
	u = aw
	i = au
	v = at
	w = av
	goto c
am:
	dB = m.G5
	if l2 == dB {
		goto aK
	}
	ar = 0
	aX = 401
	if l2 == ar {
		am = ar
		an = aX
		goto e
	}
	dC = m.G1
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+68829)
	a = m.M
	am = ar
	an = aX
	goto e
aK:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[32])))
	if dG == 0 {
		goto R
	}
	dH = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[26])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if aZ == 0 {
		goto aL
	}
	dJ = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, as, aY)
	a = m.M
	x = dJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	a0 = 406
	if x != 0 {
		goto aN
	}
	j = 0
	J = a0
	goto b
R:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dQ = m.G26
	if R == dQ {
		goto S
	}
	dR = m.G14
	if R == dR {
		goto S
	}
	dS = m.G5
	if R != dS {
		goto aO
	}
S:
	dT = m.G26
	a9 = base.B2i32(R == dT)
	goto Q
aL:
	dK = m.Env.PyObject_GetAttr(m, as, aY)
	a = m.M
	x = dK
	goto aM
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto T
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	dL = m.G5
	if x != dL {
		goto R
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[33])))
	dO = m.G12
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a4 = 0
	Fn6291(m, dP, dN, a4, a4)
	a = m.M
	j = a3
	J = a0
	goto b
aO:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if a5 <= a6 {
		a9 = a6
		goto Q
	}
	f = 0
	g = a5
	h = 408
	goto a
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a7 {
		aP = l2
		aQ = aw
		o = au
		N = at
		O = av
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a7 + 1
	aP = l2
	aQ = aw
	o = au
	N = at
	O = av
	goto o
aG:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	bf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	az = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	d0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, az, d0)
	a = m.M
	if T == be {
		goto aP
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	q = T
	goto M
aH:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto U
	}
	dW = m.G20
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bc, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	aW = bd
	goto k
U:
	ay = Fn6258(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ay != 0 {
		s = ay
		goto H
	}
	goto A
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aP:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto V
	}
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bh, d2)
	a = m.M
	if d3 != 0 {
		goto aS
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = bi
	goto O
V:
	aA = Fn6258(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	if aA != 0 {
		q = aA
		goto M
	}
	goto P
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aC:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aT
	}
	d6 = m.G20
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bm, d7)
	a = m.M
	if d8 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bn = Fn6258(m, aB)
	a = m.M
	if bn == 0 {
		goto L
	}
	r = bn
	goto N
aD:
	ec = m.Env.PyObject_GetAttr(m, aC, bo)
	a = m.M
	y = ec
	goto aE
aF:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ee = m.G32
	if ed == ee {
		goto aU
	}
	V = q
	K = 0
	bu = b | 4
	bv = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ef
	eg = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[35])))
	if z == 0 {
		bI = y
		bJ = r
		goto aW
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bw + 1
aX:
	bx = m.Env.PyObject_Vectorcall(m, V, bu, bv, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	if K == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto Y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto Z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if bx != 0 {
		goto aY
	}
	bI = aD
	bJ = aD
aW:
	f = bI
	g = bJ
	h = 412
	goto a
aU:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq + 1
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < br {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = br + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto aa
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	V = ad
	K = ac
	bu = b
	bv = 2
	goto aV
aY:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bK = Fn6701(m, l0, ae, b+28)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto ab
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bN
	if bK == 1 {
		goto a1
	}
	if bK != 0 {
		j = bN
		J = 412
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = eh
	goto u
a1:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
av:
	el = m.Env.PyObject_GetAttr(m, aF, bR)
	a = m.M
	A = el
	goto aw
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bT + 1
a2:
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	B = aG
	X = ag
	bX = b
	bY = 1
	goto ay
aB:
	ep = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[36])))
	E = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if E == 0 {
		goto a4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eq)+136))
	if ce != 0 {
		goto a5
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		d = E
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cf + 1
	d = E
ad:
	et = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[37])))
	F = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if F == 0 {
		goto at
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+136))
	if ck != 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cl + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = F
	cm = cj
a8:
	ev = m.G32
	if cm == ev {
		goto a9
	}
	Y = G
	L = 0
	cr = b + 4
	cs = -2147483648
ba:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Z = Fn6235(m, Y, cr, cs, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if L == aI {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto ae
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	if Z == cx {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ag:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = ew
bb:
	H = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if H == 0 {
		goto bc
	}
	ex = m.G5
	if H != ex {
		goto bd
	}
bc:
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if cC != 0 {
		aJ = cC
		goto bb
	}
	aK = 0
	k = aK
	l = aK
	n = aK
be:
	ez = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[26])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cG == 0 {
		goto bf
	}
	eB = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, aM, cF)
	a = m.M
	e = eB
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto bh
	}
	I = 0
	u = k
	i = d
	v = l
	w = n
	goto c
a5:
	cg = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, E, D, cc)
	a = m.M
	if cg == 0 {
		goto l
	}
	d = cg
	goto ad
a4:
	er = m.G4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	m.Env.PyErr_SetObject(m, es, cd)
	a = m.M
	goto l
a6:
	ah = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, F, D, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if ah == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	G = ah
	cm = eu
	goto a8
a9:
	ai = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cn + 1
bi:
	co = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < co {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = co + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	Y = ai
	L = aH
	cr = b
	cs = 1
	goto ba
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cD + 1
bk:
	aL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cE + 1
bl:
	ey = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	k = H
	l = aL
	n = ey
	goto be
bf:
	eC = m.Env.PyObject_GetAttr(m, aM, cF)
	a = m.M
	e = eC
	goto bg
bh:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eD = m.G5
	if aj == eD {
		eE = m.G1
		eF = m.G16
		eG = *(*int32)(unsafe.Add(a, uint32(eF)))
		m.Env.PyErr_SetString(m, eG, eE+67955)
		a = m.M
		I = e
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eI = m.G9
	if eH != eI {
		goto bm
	}
	eJ = m.Env.PyDict_Copy(m, aj)
	a = m.M
	t = eJ
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		I = e
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	eM = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[38])))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(eN)+64))
	if cJ == 0 {
		goto bo
	}
	eO = m.G1
	eP = m.Env.Py_EnterRecursiveCall(m, eO+14230)
	a = m.M
	if eP != 0 {
		goto y
	}
	aN = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, e, cI, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aN == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	aa = aN
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cO = Fn6701(m, l0, aa, b+28)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	if cO == 1 {
		goto br
	}
	if cO != 0 {
		I = cR
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = eU
	aQ = k
	o = d
	N = l
	O = n
	goto o
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	eK = m.G9
	eL = Fn6235(m, eK, b+4, -2147483647, cH)
	a = m.M
	t = eL
	goto bn
bo:
	aO = m.Env.PyObject_Call(m, e, cI, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	if aO == 0 {
		I = e
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	aa = aO
	goto bq
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	I = e
	u = k
	i = d
	v = l
	w = n
	goto c
bp:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto y
	}
	eR = m.G1
	eS = m.G24
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+53532)
	a = m.M
	goto y
br:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cS {
		goto z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT
	if cT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
au:
	eZ = m.G1
	e0 = m.Env.Py_EnterRecursiveCall(m, eZ+14230)
	a = m.M
	if e0 != 0 {
		goto al
	}
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, o, c3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c5 != 0 {
		P = c5
		goto F
	}
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 != 0 {
		goto al
	}
	e2 = m.G1
	e3 = m.G24
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, e2+53532)
	a = m.M
al:
	P = 0
	goto F
as:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6160(m, fl)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	fm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6160(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	fn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6160(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	Fn6707(m, l1, v, u, w)
	a = m.M
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		goto d
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = dk + 1
	goto d
aq:
	fg = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aT = fg
	goto ar
}
func Fn6769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var eC, b, bn, eD, eE, aK, eF, Q, bo, bp, eG, eH, eI, bq, q, br int32
	var bs, bt, eJ, bu, eK, bv, eL, eM, B, bw, bx, eN, eO, ay, eP, by int32
	var eQ, eR, aL, eS, bz, eT, eU, C, bA, bB, eV, eW, bC, eX, bD, eY int32
	var eZ, r, e0, e1, bE, bF, bG, e2, bH, e3, bI, e4, e5, g, bJ, bK int32
	var bL, e6, e7, bM, bN, aM, bO, bP, bQ, bR, e8, aN, e9, R, bS, bT int32
	var fa, fb, fc, bU, bV, bW, bX, bY, fd, aO, fe, S, bZ, b0, ff, fg int32
	var fh, b1, e, b2, b3, fi, fj, fk, b4, h, b5, b6, fl, fm, b7, D int32
	var b8, aP, b9, ca, cb, fn, fo, aQ, aR, cc, cd, ce, cf, s, cg, ch int32
	var E, fp, t, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aS, cs, ct int32
	var cu, T, n, fq, cv, fr, cw, fs, ft, i, aT, cx, cy, cz, fu, aU int32
	var fv, U, cA, cB, fw, fx, fy, cC, j, cD, fz, aV, fA, V, cE, cF int32
	var fB, fC, fD, cG, k, fE, cH, fF, cI, fG, fH, F, cJ, fI, fJ, aW int32
	var aX, cK, cL, cM, cN, G, W, cO, cP, cQ, X, cR, cS, cT, cU, cV int32
	var cW, fK, fL, aY, aZ, cX, cY, cZ, c0, H, c1, Y, c2, c3, Z, c4 int32
	var c5, c6, c7, c8, c9, fM, fN, a0, a1, da, db, dc, dd, I, de, df int32
	var aa, dg, dh, di, dj, dk, dl, dm, dn, f, do, fO, a2, fP, ab, dp int32
	var dq, fQ, fR, fS, dr, d, fT, ds, fU, dt, fV, fW, l, az, fX, du int32
	var fY, dv, fZ, f0, o, a3, a4, a5, a6, a7, dw, f1, dx, f2, dy, f3 int32
	var f4, p, f5, dz, f6, dA, f7, f8, u, dB, f9, ga, a8, a9, dC, dD int32
	var dE, dF, J, v, dG, dH, gb, w, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, K, dY, dZ, d0, d1, d2, d3, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ac, ad, ae, af, ag, ah, ai, aj, ak, ed, ee, al, am, an, ao int32
	var ap, aq, ar, x, ef, eg, bj, bk, bl, eh, ei, ej, ek, el, aA, aB int32
	var aC, aD, aE, aF, aG, em, en, y, as, z, at, au, A, eo, ep, eq int32
	var er, es, et, L, N, O, eu, ev, av, aH, ew, bm, aw, ax, ex, ey int32
	var aI, aJ, ez, eA, c, eB, P int32
	_ = fk
	eC = m.G0
	b = eC - 48
	m.G0 = b
	bn = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[29])))
	aK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[39])))
	eF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aK, eF)
	a = m.M
	if Q == 0 {
		goto al
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		q = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
	q = Q
y:
	br = m.Env.PyObject_IsInstance(m, l1, q)
	a = m.M
	if br != -1 {
		goto am
	}
	aI = q
	aJ = 606
an:
	ez = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ez {
		c = aJ
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eA
	if eA != 0 {
		c = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	c = aJ
a:
	eB = m.G1
	Fn6255(m, eB+52048, c, eB+2714)
	a = m.M
	P = 0
b:
	m.G0 = b + 48
	return P
al:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto z
	}
	eG = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, bp, eH)
	a = m.M
	if eI != 0 {
		goto ao
	}
	c = 606
	goto a
z:
	bq = Fn6258(m, aK)
	a = m.M
	if bq != 0 {
		q = bq
		goto y
	}
	c = 606
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
am:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if br == 0 {
		goto ap
	}
	eJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[43])))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bv == 0 {
		goto aq
	}
	eL = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l1, bu)
	a = m.M
	B = eL
ar:
	if B != 0 {
		goto as
	}
	c = 611
	goto a
h:
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		P = ax
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		P = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	P = ax
	goto b
d:
	ew = m.G1
	Fn6255(m, ew+52048, aH, ew+2714)
	a = m.M
	bm = 0
	if av == bm {
		P = bm
		goto b
	}
	aw = av
	ax = bm
	goto h
e:
	eu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eu {
		av = L
		aH = O
		goto d
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ev
	if ev != 0 {
		av = L
		aH = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	av = L
	aH = O
	goto d
f:
	if y == 0 {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eq {
		goto j
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto k
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if at == 0 {
		av = as
		aH = au
		goto d
	}
	L = as
	N = at
	O = au
	goto e
B:
	em = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < em {
		y = aA
		as = aB
		z = aC
		at = aE
		au = aF
		A = aG
		goto f
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = en
	if en != 0 {
		y = aA
		as = aB
		z = aC
		at = aE
		au = aF
		A = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	y = aA
	as = aB
	z = aC
	at = aE
	au = aF
	A = aG
	goto f
C:
	el = 0
	aA = el
	aB = el
	aC = eh
	aD = i
	aE = ei
	aF = ej
	aG = ek
	goto B
l:
	bl = 0
	eh = bl
	ei = bl
	ej = 618
	ek = bl
	goto C
m:
	eh = j
	ei = bj
	ej = bk
	ek = 0
	goto C
D:
	bj = 0
	bk = 619
	goto m
g:
	if x == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if ao == 0 {
		y = al
		as = am
		z = an
		at = ap
		au = aq
		A = ar
		goto f
	}
	aA = al
	aB = am
	aC = an
	aD = ao
	aE = ap
	aF = aq
	aG = ar
	goto B
o:
	ed = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ed {
		al = ad
		am = ae
		an = af
		ao = ag
		ap = ah
		aq = ai
		ar = aj
		x = ak
		goto g
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ee
	if ee != 0 {
		al = ad
		am = ae
		an = af
		ao = ag
		ap = ah
		aq = ai
		ar = aj
		x = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	al = ad
	am = ae
	an = af
	ao = ag
	ap = ah
	aq = ai
	ar = aj
	x = ak
	goto g
E:
	ec = 0
	ac = d5
	ad = d6
	ae = d7
	af = d8
	ag = d9
	ah = ec
	ai = ea
	aj = ec
	ak = eb
	goto o
F:
	d4 = m.G1
	Fn6255(m, d4+52048, 624, d4+2714)
	a = m.M
	aw = f
	ax = 0
	goto h
G:
	if ba == 0 {
		al = bb
		am = bc
		an = bd
		ao = be
		ap = bf
		aq = bg
		ar = bh
		x = bi
		goto g
	}
	ac = ba
	ad = bb
	ae = bc
	af = bd
	ag = be
	ah = bf
	ai = bg
	aj = bh
	ak = bi
	goto o
at:
	f1 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[44])))
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dy == 0 {
		goto au
	}
	f3 = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, l1, dx)
	a = m.M
	p = f3
av:
	if p != 0 {
		goto aw
	}
	d5 = d
	d6 = 0
	d7 = f
	d8 = o
	d9 = az
	ea = 628
	eb = l
	goto E
p:
	dw = 0
	d5 = a3
	d6 = dw
	d7 = a4
	d8 = dw
	d9 = a5
	ea = a6
	eb = a7
	goto E
c:
	do = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[29])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[40])))
	fP = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fO, a2, fP)
	a = m.M
	if ab == 0 {
		goto ax
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		d = ab
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp + 1
	d = ab
H:
	fT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[45])))
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if dt == 0 {
		goto ay
	}
	fV = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, l1, ds)
	a = m.M
	l = fV
az:
	az = 0
	if l != 0 {
		goto aA
	}
	a3 = d
	a4 = f
	a5 = az
	a6 = 626
	a7 = 0
	goto p
q:
	fq = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[46])))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cw == 0 {
		goto aB
	}
	fs = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, n, cv)
	a = m.M
	i = fs
aC:
	if i != 0 {
		goto aD
	}
	aT = 0
	a3 = n
	a4 = aT
	a5 = aT
	a6 = 617
	a7 = aT
	goto p
ap:
	bY = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[29])))
	aO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[40])))
	fe = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aO, fe)
	a = m.M
	if S == 0 {
		goto aE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		e = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ + 1
	e = S
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(eD)+20))
	if b2 != 0 {
		goto aF
	}
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b3 + 81523
	fi = m.G17
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, b3+68239, b)
	a = m.M
	L = 0
	N = e
	O = 635
	goto e
aq:
	eM = m.Env.PyObject_GetAttr(m, l1, bu)
	a = m.M
	B = eM
	goto ar
as:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if B == eN {
		goto aG
	}
	eP = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[43])))
	if ay == 0 {
		goto aH
	}
	eQ = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l1, by)
	a = m.M
	aL = eQ
aI:
	if aL != 0 {
		f = aL
		goto c
	}
	c = 612
	goto a
aG:
	eS = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[47])))
	if ay == 0 {
		goto aJ
	}
	eT = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l1, bz)
	a = m.M
	C = eT
aK:
	if C != 0 {
		goto aL
	}
	c = 613
	goto a
aH:
	eR = m.Env.PyObject_GetAttr(m, l1, by)
	a = m.M
	aL = eR
	goto aI
aJ:
	eU = m.Env.PyObject_GetAttr(m, l1, bz)
	a = m.M
	C = eU
	goto aK
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	eV = m.G5
	if C == eV {
		goto aM
	}
	eW = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[47])))
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bD == 0 {
		goto aN
	}
	eY = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, l1, bC)
	a = m.M
	r = eY
aO:
	if r != 0 {
		goto aP
	}
	c = 614
	goto a
aM:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		f = bV
		goto c
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	f = bX
	goto c
aN:
	eZ = m.Env.PyObject_GetAttr(m, l1, bC)
	a = m.M
	r = eZ
	goto aO
aP:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[48])))
	bE = m.Env.PyObject_HasAttrWithError(m, r, e1)
	a = m.M
	if bE == -1 {
		aI = r
		aJ = 614
		goto an
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if bE == 0 {
		goto aQ
	}
	e2 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[47])))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bI == 0 {
		goto aR
	}
	e4 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l1, bH)
	a = m.M
	g = e4
aS:
	bJ = 615
	if g == 0 {
		c = bJ
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aT:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bM = m.Env.PyObject_VectorcallMethod(m, e7, b+16, int32(-2147483647), bL)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto r
	}
	aM = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		bP = aM
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO
aU:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if bM != 0 {
		f = bM
		goto c
	}
	c = bJ
	goto a
aQ:
	bR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[29])))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[49])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aN, e9)
	a = m.M
	if R == 0 {
		goto aV
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		n = R
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bS + 1
	n = R
	goto q
aR:
	e5 = m.Env.PyObject_GetAttr(m, l1, bH)
	a = m.M
	g = e5
	goto aS
aV:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto M
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bT, fb)
	a = m.M
	if fc != 0 {
		goto aW
	}
	c = 617
	goto a
M:
	bU = Fn6258(m, aN)
	a = m.M
	if bU != 0 {
		n = bU
		goto q
	}
	c = 617
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aE:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto N
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, b0, fg)
	a = m.M
	if fh != 0 {
		goto aX
	}
	c = 634
	goto a
N:
	b1 = Fn6258(m, aO)
	a = m.M
	if b1 != 0 {
		e = b1
		goto I
	}
	c = 634
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aF:
	b4 = 635
	h = Fn6767(m, b2, l1)
	a = m.M
	if h == 0 {
		L = 0
		N = e
		O = b4
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b5 + 1
aY:
	b6 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	b7 = 0
	D = m.Env.PyObject_VectorcallMethod(m, fm, b+16, int32(-2147483646), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto s
	}
	aP = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		ca = aP
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9
aZ:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if D == 0 {
		L = b7
		N = e
		O = b4
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = m.G32
	if fn == fo {
		goto a0
	}
	s = 0
	cg = -2147483648
	ch = b + 20
	E = e
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	fp = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[50])))
	if t == 0 {
		cs = s
		ct = D
		cu = E
		goto a2
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ci + 1
a3:
	cj = m.Env.PyObject_Vectorcall(m, E, ch, cg, t)
	a = m.M
	if s == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto Q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if cj != 0 {
		P = cj
		goto b
	}
	aS = 0
	cs = aS
	ct = aS
	cu = aS
a2:
	T = 0
	ba = cs
	bb = ct
	bc = T
	bd = T
	be = T
	bf = cu
	bg = 634
	bh = T
	bi = T
	goto G
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cc {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cc + 1
a4:
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cd + 1
a5:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	s = aR
	cg = 1
	ch = b + 16
	E = aQ
	goto a1
aB:
	ft = m.Env.PyObject_GetAttr(m, n, cv)
	a = m.M
	i = ft
	goto aC
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	cz = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[29])))
	aU = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[51])))
	fv = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aU, fv)
	a = m.M
	if U == 0 {
		goto a6
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		j = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	j = U
T:
	cD = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[29])))
	aV = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[52])))
	fA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fz, aV, fA)
	a = m.M
	if V == 0 {
		goto a7
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		k = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cE + 1
	k = V
U:
	fE = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[47])))
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cI == 0 {
		goto a8
	}
	fG = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, l1, cH)
	a = m.M
	F = fG
a9:
	cJ = 619
	if F == 0 {
		bj = k
		bk = cJ
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fJ = m.G32
	if fI == fJ {
		goto ba
	}
	G = 0
	W = k
	cO = b + 20
	cP = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	cQ = 0
	X = Fn6235(m, W, cO, cP, cQ)
	a = m.M
	if G == cQ {
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto u
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cS
	if cS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto V
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	if X != 0 {
		goto bc
	}
	bj = 0
	bk = cJ
	goto m
a6:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bd
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cB, fx)
	a = m.M
	if fy == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cC = Fn6258(m, aU)
	a = m.M
	if cC == 0 {
		goto l
	}
	j = cC
	goto T
a7:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto be
	}
	fB = m.G20
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cF, fC)
	a = m.M
	if fD == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cG = Fn6258(m, aV)
	a = m.M
	if cG == 0 {
		goto D
	}
	k = cG
	goto U
a8:
	fH = m.Env.PyObject_GetAttr(m, l1, cH)
	a = m.M
	F = fH
	goto a9
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
bf:
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cL + 1
bg:
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	G = aX
	W = aW
	cO = b + 16
	cP = 2
	goto bb
bc:
	fK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fL = m.G32
	if fK == fL {
		goto bh
	}
	H = 0
	c1 = b + 20
	Y = j
	c2 = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	c3 = 0
	Z = Fn6235(m, Y, c1, c2, c3)
	a = m.M
	if H == c3 {
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c4 {
		goto v
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c5
	if c5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		goto Y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c7
	if c7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		goto Z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c9
	if c9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	if Z == 0 {
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fN = m.G32
	if fM == fN {
		goto bj
	}
	I = 0
	de = b + 20
	df = -2147483647
	aa = i
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	dg = 0
	dh = Fn6235(m, aa, de, df, dg)
	a = m.M
	if I == dg {
		goto w
	}
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto ab
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn
	if dn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	if dh != 0 {
		f = dh
		goto c
	}
	c = 617
	goto a
bh:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cX {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cX + 1
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cY {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cY + 1
bm:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	H = aZ
	c1 = b + 16
	Y = aY
	c2 = 2
	goto bi
bj:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = da + 1
bn:
	db = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < db {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = db + 1
bo:
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	I = a1
	de = b + 16
	df = 2
	aa = a0
	goto bk
ax:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bp
	}
	fQ = m.G20
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, dq, fR)
	a = m.M
	if fS == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	dr = Fn6258(m, a2)
	a = m.M
	if dr == 0 {
		goto F
	}
	d = dr
	goto H
ay:
	fW = m.Env.PyObject_GetAttr(m, l1, ds)
	a = m.M
	l = fW
	goto az
aA:
	fX = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[53])))
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dv == 0 {
		goto bq
	}
	fZ = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, l1, du)
	a = m.M
	o = fZ
br:
	if o != 0 {
		goto at
	}
	a3 = d
	a4 = f
	a5 = az
	a6 = 627
	a7 = l
	goto p
bq:
	f0 = m.Env.PyObject_GetAttr(m, l1, du)
	a = m.M
	o = f0
	goto br
au:
	f4 = m.Env.PyObject_GetAttr(m, l1, dx)
	a = m.M
	p = f4
	goto av
aw:
	f5 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[54])))
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dA == 0 {
		goto bs
	}
	f7 = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, l1, dz)
	a = m.M
	u = f7
bt:
	if u != 0 {
		goto bu
	}
	dB = 0
	ac = d
	ad = dB
	ae = f
	af = o
	ag = az
	ah = dB
	ai = 629
	aj = p
	ak = l
	goto o
bs:
	f8 = m.Env.PyObject_GetAttr(m, l1, dz)
	a = m.M
	u = f8
	goto bt
bu:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G32
	if f9 == ga {
		goto bv
	}
	J = d
	v = 0
	dG = b + 16 | 4
	dH = -2147483648
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	gb = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[55])))
	if w == 0 {
		dY = J
		dZ = u
		d0 = o
		d1 = v
		d2 = p
		d3 = l
		goto bx
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dI + 1
by:
	dJ = m.Env.PyObject_Vectorcall(m, J, dG, dH, w)
	a = m.M
	if v == 0 {
		goto x
	}
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto x
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto ae
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dN
	if dN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto ah
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	dU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dU {
		goto ai
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dV
	if dV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	if dJ != 0 {
		aw = f
		ax = dJ
		goto h
	}
	K = 0
	dY = K
	dZ = K
	d0 = K
	d1 = K
	d2 = K
	d3 = K
bx:
	ba = dY
	bb = dZ
	bc = f
	bd = d0
	be = d1
	bf = 0
	bg = 624
	bh = d2
	bi = d3
	goto G
bv:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dC + 1
bz:
	dD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dD + 1
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	J = a8
	v = a9
	dG = b + 16
	dH = 1
	goto bw
}
func Fn6812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, dy, b, d, dz, dA, aY, dB, dC, dD, aZ, dE, ak, dF, J, a0 int32
	var a1, dG, dH, dI, a2, f, dJ, dK, al, am, a3, a4, a5, a6, w, K int32
	var a7, a8, dL, a9, x, ba, bb, bc, bd, dM, dN, be, dO, bf, dP, dQ int32
	var y, dR, bg, bh, dS, bi, an, dT, bj, dU, dV, ao, dW, bk, ap, dX int32
	var bl, dY, dZ, ab, d0, d1, d2, d3, d4, aq, d5, bm, ar, d6, bn, d7 int32
	var d8, as, d9, bo, at, ea, bp, eb, ec, au, L, ed, ee, ef, eg, bq int32
	var br, av, bs, eh, ei, bt, ej, ek, el, n, aw, em, bu, bv, bw, ax int32
	var bx, en, eo, by, ep, eq, er, e, bz, es, N, et, eu, ay, ev, ew int32
	var ex, g, ey, ez, eA, eB, eC, az, bA, bB, bC, eD, O, bD, bE, eE int32
	var eF, eG, bF, bG, eH, aA, eI, P, bH, bI, eJ, eK, eL, bJ, eM, eN int32
	var eO, bK, eP, bL, eQ, eR, bM, Q, eS, eT, eU, bN, bO, eV, eW, aB int32
	var eX, eY, eZ, aC, aD, bP, bQ, ac, bR, e0, e1, e2, e3, e4, e5, e6 int32
	var bS, R, e7, e8, j, e9, fa, aE, aF, bT, bU, bV, bW, bX, S, o int32
	var bY, fb, bZ, fc, p, b0, T, b1, b2, b3, b4, aG, b5, b6, b7, fd int32
	var aH, fe, U, b8, b9, ff, fg, fh, ca, cb, aI, h, fi, fj, aJ, aK int32
	var cc, cd, ce, cf, z, q, cg, ch, fk, aL, fl, fm, r, ci, V, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, fn, k, fo, fp, aM, aN, ct int32
	var cu, cv, cw, aO, W, cx, cy, fq, fr, fs, X, cz, cA, cB, cC, cD int32
	var cE, aP, cF, cG, cH, cI, ft, i, fu, fv, aQ, aR, cJ, cK, cL, cM int32
	var Y, cN, A, cO, fw, cP, s, cQ, cR, cS, cT, cU, fx, fy, B, cV int32
	var cW, fz, fA, cX, cY, cZ, c0, aS, c1, fB, l, fC, fD, aT, aU, c2 int32
	var c3, c4, c5, C, Z, c6, c7, fE, fF, fG, c8, aa, c9, da, db, dc int32
	var dd, de, df, dg, aV, dh, di, dj, dk, fH, ad, dl, dm, dn, D, t int32
	var E, F, do, dp, ae, af, ag, aW, dq, dr, G, H, I, ah, ai, aj int32
	var ds, dt, u, v, du, dv, c, fI, dw, fJ, dx int32
	aX = 0
	dy = m.G0
	b = dy - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dz {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		dx = aX
	}
ae:
	m.G0 = b + 32
	return dx
l:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dx = fJ
	goto ae
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto l
a:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fI == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	dw = m.G1
	Fn6255(m, dw+71766, c, dw+2714)
	a = m.M
	goto b
g:
	if u == 0 {
		c = v
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		c = v
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = v
	goto a
v:
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		u = ah
		v = ai
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		u = ah
		v = ai
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	u = ah
	v = ai
	goto g
c:
	if I == 0 {
		u = G
		v = H
		goto g
	}
	ah = G
	ai = H
	aj = I
	goto v
af:
	G = 0
	H = E
	I = F
	goto c
w:
	aW = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		G = aW
		H = af
		I = ag
		goto c
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		G = aW
		H = af
		I = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	G = aW
	H = af
	I = ag
	goto c
d:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if D == 0 {
		goto af
	}
	ae = D
	af = E
	ag = F
	goto w
y:
	D = dn
	t = e
	E = 1409
	F = 0
	goto d
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto l
h:
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		goto b
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = dk + 1
	goto b
e:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		l = aS
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c1 + 1
	fB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = fB
ah:
	fC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fD = m.G32
	if fC == fD {
		goto ai
	}
	C = 0
	Z = l
	c6 = b | 4
	c7 = -2147483645
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	fE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fG
	c8 = 0
	aa = Fn6235(m, Z, c6, c7, c8)
	a = m.M
	if C == c8 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	db = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < db {
		goto z
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	dd = 1423
	if aa == 0 {
		c = dd
		goto a
	}
	de = Fn6701(m, l0, aa, b+28)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	if de == 1 {
		goto ag
	}
	if de != 0 {
		c = dd
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dh {
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = di
	if di != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto h
o:
	fu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fv = m.G32
	if fu == fv {
		goto ak
	}
	Y = i
	cN = b + 4
	A = 0
	cO = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	fw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fw
	cP = 0
	s = Fn6235(m, Y, cN, cO, cP)
	a = m.M
	if A == cP {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if s != 0 {
		goto am
	}
	c = 1410
	goto a
an:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
i:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		goto b
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = cI + 1
	goto b
q:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G32
	if dJ == dK {
		goto ao
	}
	w = 0
	K = f
	a7 = b + 4
	a8 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	dL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL
	a9 = 0
	x = Fn6235(m, K, a7, a8, a9)
	a = m.M
	if w == a9 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	if x != 0 {
		goto aq
	}
	c = 1400
	goto a
ad:
	if l2 != 0 {
		goto h
	}
	c = 1423
	goto a
ac:
	if l2 != 0 {
		goto i
	}
	c = 1421
	goto a
ab:
	dA = m.G5
	if l2 == dA {
		goto ar
	}
	aY = 1399
	if l2 == 0 {
		c = aY
		goto a
	}
	dB = m.G1
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+68829)
	a = m.M
	c = aY
	goto a
ar:
	aZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[29])))
	ak = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[56])))
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dE, ak, dF)
	a = m.M
	if J == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		f = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a0 + 1
	f = J
	goto q
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto D
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a1, dH)
	a = m.M
	if dI != 0 {
		goto at
	}
	c = 1400
	goto a
D:
	a2 = Fn6258(m, ak)
	a = m.M
	if a2 != 0 {
		f = a2
		goto q
	}
	c = 1400
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ao:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	w = am
	K = al
	a7 = b
	a8 = 2
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	dM = m.G5
	if x == dM {
		goto F
	}
	dN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[59])))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bf == 0 {
		goto aw
	}
	dP = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, x, be)
	a = m.M
	y = dP
ax:
	if y != 0 {
		goto ay
	}
	c = 1401
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ed = m.G26
	if L == ed {
		goto G
	}
	ee = m.G14
	if L == ee {
		goto G
	}
	ef = m.G5
	if L != ef {
		goto az
	}
G:
	eg = m.G26
	br = base.B2i32(L == eg)
aA:
	if br == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eh = m.G9
	ei = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[60])))
	if bs == eh {
		goto aB
	}
	ej = m.G10
	if bs != ej {
		goto aC
	}
aB:
	ek = Fn6799(m, av, bt)
	a = m.M
	n = ek
aD:
	if n != 0 {
		goto aE
	}
	c = 1408
	goto a
F:
	d5 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[57])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bn == 0 {
		goto aF
	}
	d7 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, ar, bm)
	a = m.M
	as = d7
aG:
	if as != 0 {
		goto aH
	}
	c = 1406
	goto a
aw:
	dQ = m.Env.PyObject_GetAttr(m, x, be)
	a = m.M
	y = dQ
	goto ax
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if y != dR {
		goto F
	}
	dS = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[57])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bj == 0 {
		goto aI
	}
	dU = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, an, bi)
	a = m.M
	ao = dU
aJ:
	if ao != 0 {
		goto aK
	}
	c = 1402
	goto a
aI:
	dV = m.Env.PyObject_GetAttr(m, an, bi)
	a = m.M
	ao = dV
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	dW = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[58])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bl == 0 {
		goto aL
	}
	dY = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ap, bk)
	a = m.M
	ab = dY
aM:
	if ab != 0 {
		goto aN
	}
	c = 1403
	goto a
aL:
	dZ = m.Env.PyObject_GetAttr(m, ap, bk)
	a = m.M
	ab = dZ
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[32])))
	if d1 == 0 {
		goto s
	}
	d2 = m.G5
	if ab != d2 {
		goto s
	}
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aq = 0
	Fn6291(m, d4, aq, aq, aq)
	a = m.M
	c = 1404
	goto a
aF:
	d8 = m.Env.PyObject_GetAttr(m, ar, bm)
	a = m.M
	as = d8
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	d9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[58])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bp == 0 {
		goto aO
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, at, bo)
	a = m.M
	au = eb
aP:
	if au != 0 {
		goto aQ
	}
	c = 1407
	goto a
aO:
	ec = m.Env.PyObject_GetAttr(m, at, bo)
	a = m.M
	au = ec
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = au
	goto s
az:
	bq = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aA
	}
	c = 1408
	goto a
aC:
	el = m.Env.PyObject_GetItem(m, av, bt)
	a = m.M
	n = el
	goto aD
aE:
	aw = 0
	em = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = m.Env.PySequence_Contains(m, em, n)
	a = m.M
	if !(aw <= bu) {
		D = aw
		t = n
		E = 1408
		F = 0
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if bu != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	en = m.G9
	eo = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[60])))
	if bx == en {
		goto aR
	}
	ep = m.G10
	if bx != ep {
		goto aS
	}
aR:
	eq = Fn6799(m, ax, by)
	a = m.M
	e = eq
aT:
	bz = 1409
	if e == 0 {
		c = bz
		goto a
	}
	es = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[61])))
	et = m.G5
	if N != et {
		goto aU
	}
	eu = m.G5
	if e != eu {
		goto j
	}
	O = 1
k:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if O == 0 {
		goto K
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[62])))
	bF = m.Env.PySequence_Contains(m, eF, eG)
	a = m.M
	if bF < 0 {
		c = bz
		goto a
	}
	if bF != 1 {
		goto K
	}
	bG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[29])))
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[63])))
	eI = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aA, eI)
	a = m.M
	if P == 0 {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		i = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
	i = P
	goto o
aS:
	er = m.Env.PyObject_GetItem(m, ax, by)
	a = m.M
	e = er
	goto aT
aW:
	eD = m.Env.PyUnicode_Equal(m, e, N)
	a = m.M
	O = base.B2i32(eD != 0)
	goto k
j:
	g = m.Env.PyObject_RichCompare(m, e, N, int32(2))
	a = m.M
	if g == 0 {
		dn = aw
		goto y
	}
	ey = m.G26
	if g == ey {
		goto L
	}
	ez = m.G14
	if g == ez {
		goto L
	}
	eA = m.G5
	if g != eA {
		goto aX
	}
L:
	eB = m.G26
	az = base.B2i32(g == eB)
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bC = 0
	if az < bC {
		dn = bC
		goto y
	}
	O = az
	goto k
aU:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ev = m.G25
	if ay == ev {
		goto j
	}
	ew = m.G27
	if ay != ew {
		goto aZ
	}
	if e != N {
		goto j
	}
	O = 1
	goto k
aZ:
	ex = m.G33
	if ay != ex {
		goto j
	}
	if e != N {
		goto aW
	}
	O = 1
	goto k
aX:
	eC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	az = eC
	goto aY
K:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[64])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bK = m.Env.PyUnicode_Join(m, eN, eO)
	a = m.M
	if bK != 0 {
		goto a0
	}
	c = 1412
	goto a
aV:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto N
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bI, eK)
	a = m.M
	if eL != 0 {
		goto a1
	}
	c = 1410
	goto a
N:
	bJ = Fn6258(m, aA)
	a = m.M
	if bJ != 0 {
		i = bJ
		goto o
	}
	c = 1410
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK
	eP = m.G1
	bL = 1413
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[62])))
	bM = m.Env.PySequence_Contains(m, eQ, eR)
	a = m.M
	if bM < 0 {
		c = bL
		goto a
	}
	Q = d + 8
	if bM != 1 {
		goto f
	}
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[61])))
	bN = m.Env.PySequence_Contains(m, eT, eU)
	a = m.M
	if bN < 0 {
		c = bL
		goto a
	}
	if bN != 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	eV = m.G5
	eW = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[65])))
	if bO == eV {
		goto a2
	}
	eX = m.G5
	if aB != eX {
		goto a3
	}
a2:
	eY = m.Env.PyNumber_InPlaceAdd(m, bO, aB)
	a = m.M
	aC = eY
a4:
	if aC != 0 {
		goto a5
	}
	c = 1414
	goto a
f:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto a6
	}
	c = 1415
	goto a
a3:
	eZ = Fn6813(m, Q, aB)
	a = m.M
	aC = eZ
	goto a4
a5:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
a6:
	bR = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[66])))
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e3 = m.Env.PyDict_SetItem(m, ac, e1, e2)
	a = m.M
	if !(bR <= e3) {
		ae = ac
		af = 1415
		ag = bR
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[58])))
	bS = m.Env.PySequence_Contains(m, e5, e6)
	a = m.M
	if !(0 <= bS) {
		c = 1416
		goto a
	}
	if bS != 1 {
		goto a7
	}
	R = 1417
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[67])))
	j = Fn6228(m, e8)
	a = m.M
	if j == 0 {
		c = R
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fa = m.G32
	if e9 == fa {
		goto a8
	}
	bX = b + 4
	S = 0
	o = j
	bY = -2147483648
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	fb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	bZ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	p = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[69])))
	if p == 0 {
		goto ba
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b0 + 1
bb:
	T = m.Env.PyObject_Vectorcall(m, o, bX, bY, p)
	a = m.M
	Fn6160(m, S)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if T == 0 {
		c = R
		goto a
	}
	aG = 0
	Fn6291(m, T, aG, aG, aG)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		c = R
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = R
	goto a
t:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fj = m.G32
	if fi == fj {
		goto bc
	}
	z = h
	q = 0
	cg = b | 4
	ch = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	fk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fk
	aL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fm
	r = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[69])))
	if r == 0 {
		cq = z
		cr = q
		goto be
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ci + 1
bf:
	V = m.Env.PyObject_Vectorcall(m, z, cg, ch, r)
	a = m.M
	if q == 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto Q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto R
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if V != 0 {
		goto bg
	}
	cp = 0
	cq = cp
	cr = cp
be:
	G = cq
	H = 1418
	I = cr
	goto c
ba:
	cb = 1417
	aI = 0
	if S == aI {
		ah = aI
		ai = cb
		aj = o
		goto v
	}
	D = aI
	t = S
	E = cb
	F = o
	goto d
a7:
	b7 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[29])))
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[71])))
	fe = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aH, fe)
	a = m.M
	if U == 0 {
		goto bh
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		h = U
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b8 + 1
	h = U
	goto t
a8:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bT + 1
bi:
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU + 1
bj:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bX = b
	S = aF
	o = aE
	bY = 1
	goto a9
bh:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto T
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, b9, fg)
	a = m.M
	if fh != 0 {
		goto bk
	}
	c = 1418
	goto a
T:
	ca = Fn6258(m, aH)
	a = m.M
	if ca != 0 {
		h = ca
		goto t
	}
	c = 1418
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bc:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cc {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cc + 1
bl:
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cd + 1
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	z = aJ
	q = aK
	cg = b
	ch = 2
	goto bd
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		k = V
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cs + 1
	fn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = fn
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = m.G32
	if fo == fp {
		goto bo
	}
	aO = 0
	W = k
	cx = b | 4
	cy = -2147483645
bp:
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	fq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs
	X = Fn6235(m, W, cx, cy, 0)
	a = m.M
	Fn6160(m, aO)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	cB = 1421
	if X == 0 {
		c = cB
		goto a
	}
	cC = Fn6701(m, l0, X, b+28)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cD {
		goto W
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	if cE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if cC == 1 {
		goto an
	}
	if cC != 0 {
		c = cB
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto i
bo:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ct {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ct + 1
bq:
	cu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu + 1
br:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	aO = aN
	W = aM
	cx = b
	cy = 4
	goto bp
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ + 1
bs:
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	Y = aQ
	cN = b
	A = aR
	cO = 2
	goto al
am:
	cU = 1410
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[72])))
	B = Fn6228(m, fy)
	a = m.M
	if B == 0 {
		cV = 0
		D = cV
		t = s
		E = cU
		F = cV
		goto d
	}
	cW = 0
	fz = m.G26
	fA = m.Env.PyObject_SetItem(m, s, B, fz)
	a = m.M
	if fA < cW {
		D = B
		t = s
		E = cU
		F = cW
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c2 + 1
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c3 + 1
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	C = aU
	Z = aT
	c6 = b
	c7 = 4
	goto aj
}
func Fn7431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, dS, b, T, au, av, a2, aw, a3, ax, a4, ay, a5, az, a6, aA int32
	var a7, aB, a8, dT, dU, a9, dV, ba, dW, bb, U, bc, dX, bd, dY, be int32
	var V, bf, dZ, bg, d0, bh, W, bi, d1, bj, d2, bk, X, bl, d3, bm int32
	var d4, bn, Y, d5, aC, d6, aD, bo, aE, bp, aF, bq, aG, br, aH, bs int32
	var aI, bt, aJ, bu, bv, d7, bw, d8, bx, aK, by, d9, bz, ea, bA, aL int32
	var bB, eb, bC, ec, bD, aM, bE, ed, bF, ee, bG, aN, bH, ef, bI, eg int32
	var bJ, z, eh, bK, bL, ei, ej, ek, c, A, B, C, D, el, em, bM int32
	var en, eo, ep, eq, bN, bO, Z, bP, bQ, t, bR, er, aO, es, E, bS int32
	var bT, et, eu, ev, bU, d, bV, ew, aP, ex, F, bW, bX, ey, ez, eA int32
	var bY, e, bZ, eB, aQ, eC, G, b0, b1, eD, eE, eF, b2, h, aa, g int32
	var b3, eG, eH, eI, b4, eJ, eK, eL, b5, eM, eN, eO, eP, eQ, aR, aS int32
	var b6, b7, b8, b9, H, ca, u, cb, i, cc, cd, ce, cf, cg, ch, ci int32
	var cj, aT, eR, eS, I, o, ck, cl, cm, cn, eT, co, aU, eU, cp, cq int32
	var cr, cs, p, J, ct, cu, K, cv, v, cw, cx, cy, cz, cA, cB, cC int32
	var cD, q, eV, eW, eX, cE, cF, cG, ab, aV, eY, eZ, e0, cH, cI, e1 int32
	var e2, f, cJ, cK, cL, e3, r, cM, e4, e5, ac, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aW, cY, cZ, c0, c1, L, N, O, P, c2 int32
	var c3, c4, c5, c6, c7, j, k, s, l, n, w, Q, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, aX, x, y, dj, dk, ad, aY, aZ, dl int32
	var ae, R, dm, dn, af, do, dp, ag, dq, dr, ah, ds, dt, ai, du, dv int32
	var aj, dw, dx, ak, dy, dz, al, dA, dB, dC, am, e6, e7, e8, an, dD int32
	var dE, ao, dF, dG, ap, dH, dI, aq, dJ, dK, ar, dL, dM, as, dN, dO int32
	var at, dP, dQ, dR, S int32
	var a0, e9, fa, fb, fc int64
	_, _, _ = eh, ek, e8
	a1 = 0
	dS = m.G0
	b = dS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	T = m.G1
	e9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == a1 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto f
	}
	if au == 0 {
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
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29282
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto as
	}
	bK = z + 7868
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	if l2 < 2 {
		goto au
	}
	bL = 7
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, z+107279, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dH {
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI
	if dI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dJ {
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dK
	if dK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	if dM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	dR = m.G1
	Fn7312(m, dR+85183, 442, dR+3488)
	a = m.M
	S = 0
d:
	m.G0 = b + 128
	return S
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 29282
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, am+107279, b+32)
	a = m.M
	goto f
a:
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aw:
	en = m.G26
	if c == en {
		goto M
	}
	eo = m.G14
	if c == eo {
		goto M
	}
	ep = m.G5
	if c != ep {
		goto ax
	}
M:
	eq = m.G26
	bO = base.B2i32(c == eq)
ay:
	if bO == 0 {
		goto az
	}
	t = c
m:
	bR = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[77])))
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[78])))
	es = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, er, aO, es)
	a = m.M
	if E == 0 {
		goto aA
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		d = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bS + 1
	d = E
N:
	bV = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[77])))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[79])))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aP, ex)
	a = m.M
	if F == 0 {
		goto aB
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		e = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
	e = F
O:
	bZ = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[77])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[80])))
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aQ, eC)
	a = m.M
	if G == 0 {
		goto aC
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b0 {
		h = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b0 + 1
	h = G
P:
	aa = 523
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto aD
	}
	c2 = h
	c3 = d
	c4 = e
	c5 = 0
	c6 = aa
aE:
	c7 = 0
	j = c7
	k = c2
	s = c3
	l = c4
	n = c5
	w = c7
	Q = c6
e:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto Q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if n == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto o
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto p
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	di = m.G1
	Fn7312(m, di+85183, Q, di+3488)
	a = m.M
	aX = 0
	if w == aX {
		ad = aX
		goto r
	}
	x = aX
	y = w
s:
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		ad = x
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		ad = x
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ad = x
r:
	ae = t
	R = ad
aF:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af == 0 {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto t
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto v
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto w
	}
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto w
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto x
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto x
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		S = R
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dA {
		S = R
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dB
	if dB != 0 {
		S = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	S = R
	goto d
D:
	switch l2 + -2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto aG
	default:
		goto ar
	}
E:
	dT = m.G1
	dU = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, au, dT+87756)
	a = m.M
	if dU < 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 != 0 {
		U = a9
		goto aH
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aI
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aI:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	U = bb
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		V = bc
		goto aJ
	}
	dX = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bd {
		goto aK
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bd + 1
aK:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	V = be
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf != 0 {
		W = bf
		goto aL
	}
	dZ = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bg {
		goto aM
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bg + 1
aM:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	W = bh
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		X = bi
		goto aN
	}
	d1 = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bj {
		goto aO
	}
	d2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d2))) = bj + 1
aO:
	bk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	X = bk
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl != 0 {
		Y = bl
		goto aP
	}
	d3 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bm {
		goto aQ
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
aQ:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	Y = bn
aP:
	if 1 < uint32(l2) {
		c = V
		A = Y
		B = U
		C = W
		D = X
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d5 == 0 {
		dC = l2
		goto L
	}
	aC = l2 + 1
	if aC == 2 {
		c = V
		A = Y
		B = U
		C = W
		D = X
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if d6 == 0 {
		dC = aC
		goto L
	}
	c = V
	A = Y
	B = U
	C = W
	D = X
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a8 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	goto E
G:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto F
H:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto G
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	goto I
K:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	goto J
aq:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	goto K
S:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv != 0 {
		aK = bv
		goto a0
	}
	d7 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bw {
		goto a1
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bw + 1
a1:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	aK = bx
a0:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if by != 0 {
		aL = by
		goto a2
	}
	d9 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bz {
		goto a3
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bz + 1
a3:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	aL = bA
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bB != 0 {
		aM = bB
		goto a4
	}
	eb = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bC {
		goto a5
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bC + 1
a5:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	aM = bD
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bE != 0 {
		aN = bE
		goto a6
	}
	ed = m.G26
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto a7
	}
	ee = m.G26
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
a7:
	bG = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	aN = bG
a6:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bH != 0 {
		c = aL
		A = bH
		B = aK
		C = aM
		D = aN
		goto a
	}
	ef = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bI {
		goto a8
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bI + 1
a8:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	c = aL
	A = bJ
	B = aK
	C = aM
	D = aN
	goto a
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	goto S
U:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < br {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = br + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto T
V:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	goto U
W:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bp + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto V
aG:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bo {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	goto W
as:
	bK = z + 8549
	goto at
au:
	bL = 2
	goto av
z:
	dl = m.G1
	Fn7312(m, dl+85183, aZ, dl+3488)
	a = m.M
	ae = aY
	R = 0
	goto aF
ax:
	bN = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto ay
	}
	aY = c
	aZ = 517
	goto z
az:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		aY = c
		aZ = 518
		goto z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		t = Z
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		t = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = Z
	goto m
A:
	aY = t
	aZ = 519
	goto z
aA:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto be
	}
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bT, eu)
	a = m.M
	if ev == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bU = Fn7319(m, aO)
	a = m.M
	if bU == 0 {
		goto A
	}
	d = bU
	goto N
b:
	c2 = 0
	c3 = L
	c4 = N
	c5 = O
	c6 = P
	goto aE
X:
	c1 = 0
	L = d
	N = c1
	O = c1
	P = 520
	goto b
aB:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto bf
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	bY = Fn7319(m, aP)
	a = m.M
	if bY == 0 {
		goto X
	}
	e = bY
	goto O
Y:
	L = d
	N = cZ
	O = 0
	P = c0
	goto b
Z:
	cZ = e
	c0 = 521
	goto Y
aC:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto bg
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b1, eE)
	a = m.M
	if eF == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	b2 = Fn7319(m, aQ)
	a = m.M
	if b2 == 0 {
		goto Z
	}
	h = b2
	goto P
aD:
	b3 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[81])))
	eI = m.Env.PyDict_SetItem(m, g, eH, el)
	a = m.M
	if !(b3 <= eI) {
		j = g
		k = h
		s = d
		l = e
		n = b3
		w = 0
		Q = aa
		goto e
	}
	b4 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[82])))
	eL = m.Env.PyDict_SetItem(m, g, eK, A)
	a = m.M
	if !(b4 <= eL) {
		j = g
		k = h
		s = d
		l = e
		n = b4
		w = 0
		Q = aa
		goto e
	}
	b5 = 0
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[83])))
	eO = m.Env.PyDict_SetItem(m, g, eN, t)
	a = m.M
	if !(b5 <= eO) {
		j = g
		k = h
		s = d
		l = e
		n = 0
		w = b5
		Q = aa
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = m.G32
	if eP == eQ {
		goto bh
	}
	H = e
	ca = b + 68
	u = 0
	cb = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	i = Fn7310(m, H, ca, cb)
	a = m.M
	if u == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto B
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	aT = 0
	if i != 0 {
		goto bj
	}
	cZ = aT
	c0 = 520
	goto Y
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + 1
bk:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
bl:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	H = aR
	ca = b + 64
	u = aS
	cb = 3
	goto bi
bj:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G32
	if eR != eS {
		goto bm
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ck + 1
bn:
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cl + 1
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	eT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[84])))
	if co == 0 {
		goto bp
	}
	p = co
	J = I
	ct = b + 64
	cu = 1
	K = o
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cv + 1
br:
	v = m.Env.PyObject_Vectorcall(m, J, ct, cu, p)
	a = m.M
	if K == 0 {
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	if v == 0 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto bs
	}
	eV = m.G1
	eW = m.G6
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+53379)
	a = m.M
ai:
	cY = m.G1
	Fn7312(m, cY+85183, 529, cY+3488)
	a = m.M
	x = 0
	y = v
	goto s
bp:
	cq = 519
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	L = I
	N = aT
	O = i
	P = cq
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	eU = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[84])))
	if cp != aU {
		p = cp
		J = d
		ct = b + 68
		cu = -2147483648
		K = aU
		goto bq
	}
	L = d
	N = 0
	O = i
	P = 519
	goto b
aj:
	L = I
	N = aT
	O = i
	P = cq
	goto b
bs:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cE + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cF = b + 68
	cG = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[85])))
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[86])))
	if aV != eY {
		goto bu
	}
	cH = 24
bv:
	cI = *(*int32)(unsafe.Add(a, uint32(ab+cH)))
	if cI == 0 {
		goto ak
	}
	e1 = m.T0[cI].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, cF, -2147483646, 0)
	a = m.M
	f = e1
bw:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	if f == 0 {
		goto ai
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	e3 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[87])))
	if r == 0 {
		goto by
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cM + 1
bz:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[88])))
	ac = m.Env.PyObject_VectorcallMethod(m, e5, b+64, int32(-2147483647), r)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto am
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto an
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if ac == 0 {
		goto ai
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	cV = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < cW {
		x = cV
		y = v
		goto s
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW + 1
	x = cX
	y = v
	goto s
ak:
	e2 = m.Env.PyObject_VectorcallDict(m, ab, cF, int32(-2147483646), int32(0))
	a = m.M
	f = e2
	goto bw
bu:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+85)))
	if eZ&8 == 0 {
		goto ak
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	cH = e0
	goto bv
by:
	aW = 0
	j = aW
	k = aW
	s = f
	l = f
	n = aW
	w = v
	Q = 529
	goto e
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dB, b, dC, f, dD, aT, dE, dF, dG, ar, aU, dH, dI, aV, dJ, dK int32
	var dL, h, dM, R, dN, dO, as, dP, dQ, dR, aW, v, dS, dT, dU, dV int32
	var dW, at, aX, aY, dX, S, aZ, a0, dY, a1, dZ, au, d0, T, a2, a3 int32
	var d1, d2, d3, a4, av, a5, d4, d5, a6, d6, d7, d8, i, d9, U, ea int32
	var eb, aw, ec, ed, ee, a7, w, ef, eg, eh, ei, ej, ax, a8, a9, ek int32
	var V, ba, bb, el, bc, ay, em, bd, en, eo, k, ep, be, eq, bf, az int32
	var er, es, bg, et, eu, ev, ew, bh, j, bi, bj, bk, ex, ey, ez, eA int32
	var bl, bm, bn, bo, bp, bq, eB, aA, eC, W, br, bs, eD, eE, eF, bt int32
	var s, eG, eH, bu, eI, eJ, eK, eL, eM, aB, aC, bv, bw, bx, by, bz int32
	var N, bA, X, eN, eO, eP, eQ, eR, eS, bB, ad, bC, bD, bE, bF, bG int32
	var bH, eT, bI, aD, eU, bJ, eV, eW, l, eX, bK, eY, bL, aE, eZ, e0 int32
	var aF, bM, e1, e2, e3, e4, bN, bO, t, bP, bQ, e5, e6, e7, e8, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, e9, b1, fa, fb, x, fc, fd int32
	var b2, fe, ff, fg, fh, fi, aG, aH, b3, b4, b5, b6, b7, Y, aI, b8 int32
	var fj, fk, fl, fm, ae, b9, ca, cb, cc, fn, af, cd, fo, fp, fq, fr int32
	var ce, fs, cf, ft, fu, p, cg, ch, ci, fv, fw, ag, cj, aJ, ck, cl int32
	var cm, cn, co, q, r, cp, cq, d, fx, fy, cr, fz, fA, fB, n, cs int32
	var e, aK, ct, fC, fD, cu, fE, fF, fG, D, cv, fH, fI, fJ, cw, cx int32
	var cy, fK, aL, fL, Z, cz, cA, fM, fN, fO, cB, g, fP, cC, aM, fQ int32
	var cD, fR, fS, o, cE, fT, cF, fU, cG, fV, fW, aN, cH, fX, fY, fZ int32
	var f0, aO, cI, aa, cJ, cK, f1, f2, aP, aQ, cL, cM, cN, cO, ab, cP int32
	var O, cQ, cR, P, cS, cT, cU, cV, cW, cX, cY, f3, f4, f5, cZ, c0 int32
	var f6, f7, aR, aS, c1, c2, c3, c4, ac, Q, c5, c6, f8, f9, ga, gb int32
	var c7, ah, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, ai, aj, ak, E, F, G, H, dn, u, y, z, A, B, C, do int32
	var dp, al, am, an, ao, ap, dq, dr, I, J, K, L, ds, dt, du, dv int32
	var dw, dx, c, gc, dy, dz, aq, dA int32
	_, _, _, _ = eK, fg, fq, fB
	dB = m.G0
	b = dB - 96
	m.G0 = b
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dC != 0 {
		dA = 0
		goto ae
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dD = m.G5
	if l2 == dD {
		goto af
	}
	aT = 170
	if l2 == 0 {
		c = aT
		goto a
	}
	dE = m.G1
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+68829)
	a = m.M
	c = aT
a:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gc != 0 {
		goto ag
	}
	aq = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	dA = aq
ae:
	m.G0 = b + 96
	return dA
af:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dH = m.G9
	dI = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[89])))
	if aU == dH {
		goto ah
	}
	dJ = m.G10
	if aU != dJ {
		goto ai
	}
ah:
	dK = Fn8438(m, ar, aV)
	a = m.M
	h = dK
aj:
	if h != 0 {
		goto ak
	}
	c = 172
	goto a
ai:
	dL = m.Env.PyObject_GetItem(m, ar, aV)
	a = m.M
	h = dL
	goto aj
ak:
	dM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[90])))
	dN = m.G5
	if R != dN {
		goto al
	}
	dO = m.G5
	if h != dO {
		goto f
	}
	S = 1
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if S == 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dY)+52)) = 1
	a1 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[91])))
	au = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[92])))
	d0 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, au, d0)
	a = m.M
	if T == 0 {
		goto an
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a2 {
		d = T
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a2 + 1
	d = T
u:
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+36))
	if fy != 0 {
		goto ao
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr + 76991
	fz = m.G17
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, cr+68239, b+48)
	a = m.M
	dg = d
	dh = 174
ap:
	di = 0
	E = dg
	F = dh
	G = di
	H = di
e:
	dn = 0
	u = E
	y = dn
	z = F
	A = G
	B = H
	C = dn
d:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if B == 0 {
		I = y
		J = z
		K = A
		L = C
		goto m
	}
	al = y
	am = z
	an = A
	ao = B
	ap = C
aq:
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		I = al
		J = am
		K = an
		L = ap
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dr
	if dr != 0 {
		I = al
		J = am
		K = an
		L = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	I = al
	J = am
	K = an
	L = ap
m:
	if K == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if I == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if L == 0 {
		c = J
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		c = J
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = J
	goto a
h:
	E = ai
	F = aj
	G = 0
	H = ak
	goto e
c:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		aq = dk
		goto l
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	aq = dm
	goto l
w:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto c
b:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		c = r
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = r
	goto a
ar:
	dX = m.Env.PyUnicode_Equal(m, h, R)
	a = m.M
	S = base.B2i32(dX != 0)
	goto g
f:
	aW = 172
	v = m.Env.PyObject_RichCompare(m, h, R, int32(2))
	a = m.M
	if v == 0 {
		q = h
		r = aW
		goto b
	}
	dS = m.G26
	if v == dS {
		goto x
	}
	dT = m.G14
	if v == dT {
		goto x
	}
	dU = m.G5
	if v != dU {
		goto as
	}
x:
	dV = m.G26
	at = base.B2i32(v == dV)
at:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if 0 <= at {
		S = at
		goto g
	}
	q = h
	r = aW
	goto b
al:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dP = m.G25
	if as == dP {
		goto f
	}
	dQ = m.G27
	if as != dQ {
		goto au
	}
	if h != R {
		goto f
	}
	S = 1
	goto g
au:
	dR = m.G33
	if as != dR {
		goto f
	}
	if h != R {
		goto ar
	}
	S = 1
	goto g
as:
	dW = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	at = dW
	goto at
am:
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	d4 = m.G9
	d5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[89])))
	if a5 == d4 {
		goto av
	}
	d6 = m.G10
	if a5 != d6 {
		goto aw
	}
av:
	d7 = Fn8438(m, av, a6)
	a = m.M
	i = d7
ax:
	if i != 0 {
		goto ay
	}
	c = 175
	goto a
an:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto z
	}
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, a3, d2)
	a = m.M
	if d3 != 0 {
		goto az
	}
	c = 174
	goto a
z:
	a4 = Fn8170(m, au)
	a = m.M
	if a4 != 0 {
		d = a4
		goto u
	}
	c = 174
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aw:
	d8 = m.Env.PyObject_GetItem(m, av, a6)
	a = m.M
	i = d8
	goto ax
ay:
	d9 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[93])))
	ea = m.G5
	if U != ea {
		goto aA
	}
	eb = m.G5
	if i != eb {
		goto i
	}
	V = 1
j:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if V == 0 {
		goto c
	}
	el = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[94])))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	em = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bd == 0 {
		goto aB
	}
	en = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ay, bc)
	a = m.M
	k = en
aC:
	if k != 0 {
		goto aD
	}
	c = 176
	goto a
aE:
	ek = m.Env.PyUnicode_Equal(m, i, U)
	a = m.M
	V = base.B2i32(ek != 0)
	goto j
i:
	a7 = 175
	w = m.Env.PyObject_RichCompare(m, i, U, int32(2))
	a = m.M
	if w == 0 {
		q = i
		r = a7
		goto b
	}
	ef = m.G26
	if w == ef {
		goto B
	}
	eg = m.G14
	if w == eg {
		goto B
	}
	eh = m.G5
	if w != eh {
		goto aF
	}
B:
	ei = m.G26
	ax = base.B2i32(w == ei)
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	if 0 <= ax {
		V = ax
		goto j
	}
	q = i
	r = a7
	goto b
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ec = m.G25
	if aw == ec {
		goto i
	}
	ed = m.G27
	if aw != ed {
		goto aH
	}
	if i != U {
		goto i
	}
	V = 1
	goto j
aH:
	ee = m.G33
	if aw != ee {
		goto i
	}
	if i != U {
		goto aE
	}
	V = 1
	goto j
aF:
	ej = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ax = ej
	goto aG
aB:
	eo = m.Env.PyObject_GetAttr(m, ay, bc)
	a = m.M
	k = eo
	goto aC
aD:
	ep = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[95])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(eq)+64))
	if bf == 0 {
		goto aI
	}
	az = 176
	er = m.G1
	es = m.Env.Py_EnterRecursiveCall(m, er+14230)
	a = m.M
	if es != 0 {
		q = k
		r = az
		goto b
	}
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, k, be, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg != 0 {
		j = bg
		goto D
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		q = k
		r = az
		goto b
	}
	eu = m.G1
	ev = m.G24
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+53532)
	a = m.M
	q = k
	r = az
	goto b
D:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ex = m.G26
	if j == ex {
		goto F
	}
	ey = m.G14
	if j == ey {
		goto F
	}
	ez = m.G5
	if j != ez {
		goto aK
	}
F:
	eA = m.G26
	bn = base.B2i32(j == eA)
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if bn == 0 {
		goto k
	}
	bq = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[91])))
	aA = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[92])))
	eC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aA, eC)
	a = m.M
	if W == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		s = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = br + 1
	s = W
H:
	eG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+36))
	if eH != 0 {
		goto aN
	}
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 76991
	eI = m.G17
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, bu+68239, b+32)
	a = m.M
	bT = 177
	bU = 0
	bV = s
aO:
	bW = 0
	al = bW
	am = bT
	an = bU
	ao = bV
	ap = bW
	goto aq
aI:
	bh = m.Env.PyObject_Call(m, k, be, int32(0))
	a = m.M
	if bh != 0 {
		j = bh
		goto D
	}
	q = k
	r = 176
	goto b
aK:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bl <= bm {
		bn = bm
		goto aL
	}
	E = j
	F = 176
	G = 0
	H = bl
	goto e
I:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if bX != 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if e9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = 1
	b1 = 180
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[92])))
	x = Fn8159(m, fb)
	a = m.M
	if x == 0 {
		c = b1
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+36))
	if fd != 0 {
		goto aP
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 76991
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, b2+68239, b)
	a = m.M
	q = x
	r = 180
	goto b
k:
	eT = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[94])))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bJ == 0 {
		goto aQ
	}
	eV = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, aD, bI)
	a = m.M
	l = eV
aR:
	if l != 0 {
		goto aS
	}
	c = 178
	goto a
aM:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto K
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bs, eE)
	a = m.M
	if eF != 0 {
		goto aT
	}
	c = 177
	goto a
K:
	bt = Fn8170(m, aA)
	a = m.M
	if bt != 0 {
		s = bt
		goto H
	}
	c = 177
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aN:
	eL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eM = m.G32
	if eL == eM {
		goto aU
	}
	bz = b + 64 | 4
	N = 0
	bA = -2147483644
	X = s
aV:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	bB = 0
	ad = Fn8160(m, X, bz, bA, bB)
	a = m.M
	if N == bB {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto p
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if ad != 0 {
		goto aW
	}
	c = 177
	goto a
aU:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv + 1
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bw + 1
aY:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bz = b + 64
	N = aC
	bA = 5
	X = aB
	goto aV
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto k
aQ:
	eW = m.Env.PyObject_GetAttr(m, aD, bI)
	a = m.M
	l = eW
	goto aR
aS:
	eX = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[97])))
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eY)+64))
	if bL == 0 {
		goto aZ
	}
	aE = 178
	eZ = m.G1
	e0 = m.Env.Py_EnterRecursiveCall(m, eZ+14230)
	a = m.M
	if e0 != 0 {
		dg = l
		dh = aE
		goto ap
	}
	aF = 0
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, l, bK, aF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		t = bM
		goto N
	}
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 != 0 {
		ai = l
		aj = aE
		ak = aF
		goto h
	}
	e2 = m.G1
	e3 = m.G24
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, e2+53532)
	a = m.M
	E = l
	F = aE
	G = 0
	H = aF
	goto e
N:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	e5 = m.G26
	if t == e5 {
		goto P
	}
	e6 = m.G14
	if t == e6 {
		goto P
	}
	e7 = m.G5
	if t != e7 {
		goto a0
	}
P:
	e8 = m.G26
	bX = base.B2i32(t == e8)
	goto I
aZ:
	bN = 0
	bO = m.Env.PyObject_Call(m, l, bK, bN)
	a = m.M
	if bO != 0 {
		t = bO
		goto N
	}
	E = l
	F = 178
	G = 0
	H = bN
	goto e
a0:
	bR = 0
	bS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bR <= bS {
		bX = bS
		goto I
	}
	bT = 178
	bU = bR
	bV = t
	goto aO
aP:
	fh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fi = m.G32
	if fh == fi {
		goto a1
	}
	b7 = b + 68
	Y = x
	aI = 0
	b8 = -2147483646
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fm
	ae = Fn8160(m, Y, b7, b8, 0)
	a = m.M
	Fn8127(m, aI)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	if ae == 0 {
		c = b1
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	fn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(fn)+32))
	if af != 0 {
		goto a3
	}
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd + 45118
	fo = m.G17
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, cd+68239, b+16)
	a = m.M
	c = 181
	goto a
a1:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3 + 1
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4 + 1
a5:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	b7 = b + 64
	Y = aG
	aI = aH
	b8 = 3
	goto a2
a3:
	fr = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[99])))
	fs = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cf == 0 {
		goto a6
	}
	ft = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, af, ce)
	a = m.M
	p = ft
a7:
	cg = 181
	if p == 0 {
		c = cg
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ch + 1
a8:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ag = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto q
	}
	aJ = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		cl = aJ
		goto a9
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto q
	}
	cl = ck
a9:
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if ag == 0 {
		c = cg
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		goto c
	}
	dj = ag
	goto w
a6:
	fu = m.Env.PyObject_GetAttr(m, af, ce)
	a = m.M
	p = fu
	goto a7
ao:
	n = 174
	cs = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		E = d
		F = n
		G = cs
		H = 0
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fC = m.G9
	fD = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[101])))
	if ct == fC {
		goto ba
	}
	fE = m.G10
	if ct != fE {
		goto bb
	}
ba:
	fF = Fn8438(m, aK, cu)
	a = m.M
	D = fF
bc:
	if D == 0 {
		E = d
		F = n
		G = cs
		H = e
		goto e
	}
	cv = 0
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[101])))
	fJ = m.Env.PyDict_SetItem(m, e, fI, D)
	a = m.M
	if cv <= fJ {
		goto bd
	}
	u = d
	y = cv
	z = n
	A = D
	B = e
	C = 0
	goto d
bb:
	fG = m.Env.PyObject_GetItem(m, aK, cu)
	a = m.M
	D = fG
	goto bc
bd:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto T
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cy = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[91])))
	aL = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[102])))
	fL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fK, aL, fL)
	a = m.M
	if Z == 0 {
		goto be
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		g = Z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz + 1
	g = Z
U:
	fP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[94])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cD == 0 {
		goto bf
	}
	fR = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, aM, cC)
	a = m.M
	o = fR
bg:
	cE = 0
	if o != 0 {
		goto bh
	}
	u = d
	y = g
	z = n
	A = cE
	B = e
	C = 0
	goto d
be:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bi
	}
	fM = m.G20
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, cA, fN)
	a = m.M
	if fO == 0 {
		ai = d
		aj = n
		ak = e
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cB = Fn8170(m, aL)
	a = m.M
	if cB == 0 {
		ai = d
		aj = n
		ak = e
		goto h
	}
	g = cB
	goto U
bf:
	fS = m.Env.PyObject_GetAttr(m, aM, cC)
	a = m.M
	o = fS
	goto bg
bh:
	fT = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[103])))
	fU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fU)+64))
	if cG == 0 {
		goto bj
	}
	fV = m.G1
	fW = m.Env.Py_EnterRecursiveCall(m, fV+14230)
	a = m.M
	if fW != 0 {
		u = d
		y = g
		z = n
		A = cE
		B = e
		C = o
		goto d
	}
	aN = 0
	cH = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, o, cF, aN)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cH != 0 {
		aa = cH
		goto V
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		u = d
		y = g
		z = n
		A = aN
		B = e
		C = o
		goto d
	}
	fY = m.G1
	fZ = m.G24
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+53532)
	a = m.M
	u = d
	y = g
	z = n
	A = aN
	B = e
	C = o
	goto d
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G32
	if f1 == f2 {
		goto bk
	}
	ab = g
	cP = b + 68
	O = 0
	cQ = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	cR = 0
	P = Fn8160(m, ab, cP, cQ, cR)
	a = m.M
	if O == cR {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	cW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	if P == 0 {
		ai = d
		aj = n
		ak = e
		goto h
	}
	cY = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[104])))
	f5 = m.Env.PyDict_SetItem(m, e, f4, P)
	a = m.M
	if cY <= f5 {
		goto bm
	}
	u = d
	y = cY
	z = n
	A = P
	B = e
	C = 0
	goto d
bj:
	aO = 0
	cI = m.Env.PyObject_Call(m, o, cF, aO)
	a = m.M
	if cI == aO {
		u = d
		y = g
		z = n
		A = aO
		B = e
		C = o
		goto d
	}
	aa = cI
	goto V
bk:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cL + 1
bn:
	cM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cM + 1
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	ab = aP
	cP = b + 64
	O = aQ
	cQ = 2
	goto bl
bm:
	cZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f7 = m.G32
	if f6 == f7 {
		goto bp
	}
	ac = d
	Q = 0
	c5 = b + 64 | 4
	c6 = -2147483645
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gb
	c7 = 0
	ah = Fn8160(m, ac, c5, c6, c7)
	a = m.M
	if Q == c7 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto ab
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dc {
		goto ac
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dd
	if dd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	if ah != 0 {
		goto br
	}
	c = 174
	goto a
bp:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c1 + 1
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
bt:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	ac = aR
	Q = aS
	c5 = b + 64
	c6 = 4
	goto bq
br:
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = df
	if df == 0 {
		dj = ah
		goto w
	}
	goto c
ag:
	dy = 0
	Fn8430(m, dy)
	a = m.M
	dz = m.G1
	Fn8167(m, dz+76128, c, dz+1010)
	a = m.M
	aq = dy
	goto l
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dR, b, dS, aF, aG, ba, aH, dT, dU, y, aj, dV, dW, dX, ak int32
	var bb, c, v, aI, bc, j, al, dY, dZ, d0, bd, be, bf, d1, bg, d2 int32
	var d3, d4, bh, d5, d6, bi, d7, bj, bk, bl, bm, z, bn, bo, d8, d9 int32
	var aJ, aK, bp, bq, ea, am, an, R, aL, aM, br, e, bs, eb, ec, bt int32
	var bu, bv, bw, ao, ed, bx, h, by, aN, w, i, ee, ef, bz, eg, aO int32
	var bA, aP, bB, aQ, bC, aR, bD, bE, eh, ei, ej, bF, bG, bH, bI, aS int32
	var aT, x, bJ, bK, bL, bM, ek, aU, el, S, bN, bO, em, en, eo, bP int32
	var n, ep, eq, ap, aV, bQ, bR, bS, bT, T, bU, bV, bW, bX, A, aq int32
	var bY, bZ, b0, b1, er, aW, es, et, b2, b3, B, C, aX, b4, b5, eu int32
	var ev, ew, b6, ex, aY, ey, U, b7, b8, ez, eA, eB, b9, o, eC, ca int32
	var eD, cb, eE, eF, p, cc, cd, ce, eG, eH, aZ, a0, cf, cg, ch, ci int32
	var cj, K, V, ck, cl, k, cm, cn, co, cp, eI, eJ, eK, eL, cq, cr int32
	var cs, ct, cu, eM, eN, cv, cw, a1, cx, eO, cy, cz, eP, eQ, D, cA int32
	var eR, eS, l, cB, cC, cD, a2, eT, eU, cE, cF, a3, cG, cH, cI, eV int32
	var cJ, cK, eW, eX, E, cL, eY, eZ, ar, cM, cN, cO, W, X, Y, q int32
	var cP, cQ, cR, L, r, s, e0, Z, cS, cT, aa, cU, cV, a4, cW, e1 int32
	var a5, e2, ab, cX, cY, e3, e4, e5, cZ, t, e6, e7, as, a6, c0, c1 int32
	var c2, c3, ac, c4, c5, c6, c7, e8, at, c8, c9, da, db, e9, dc, dd int32
	var fa, a7, fb, ad, de, df, fc, fd, fe, dg, u, ff, fg, au, a8, dh int32
	var di, dj, dk, ae, dl, dm, dn, do, N, av, dp, dq, dr, ds, aw, fh int32
	var dt, du, dv, dw, dx, dy, ax, af, ag, ah, dz, dA, ay, dB, dC, F int32
	var G, H, I, J, O, P, Q, dD, dE, az, aA, aB, dF, dG, d, g int32
	var aC, dH, dI, aD, dJ, dK, dL, dM, dN, f, aE, dO, dP, dQ, ai int32
	var fi int64
	_, _, _ = dX, d0, d4
	a9 = 0
	dR = m.G0
	b = dR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	dS = m.G1
	fi = *(*int64)(unsafe.Add(a, uint32(dS)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fi
	if l3 == a9 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto d
	}
	if aF == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 72246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 107899
	dY = m.G16
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, al+107279, b+16)
	a = m.M
d:
	dQ = m.G1
	Fn8167(m, dQ+72230, 368, dQ+1010)
	a = m.M
	ai = 0
g:
	m.G0 = b + 96
	return ai
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		ai = f
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dO {
		ai = f
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dP
	if dP != 0 {
		ai = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ai = f
	goto g
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		goto l
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dJ {
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK
	if dK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto n
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	dN = m.G1
	Fn8167(m, dN+72230, g, dN+1010)
	a = m.M
	f = 0
	goto b
D:
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dF {
		d = aA
		g = aB
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dG
	if dG != 0 {
		d = aA
		g = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	g = aB
	goto a
e:
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dD {
		goto E
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	if dE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if O == 0 {
		d = P
		g = Q
		goto a
	}
	az = O
	aA = P
	aB = Q
	goto D
c:
	J = G
	O = F
	P = H
	Q = I
	goto e
F:
	cR = b + 76
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	r = L
	s = L
o:
	e0 = Fn8440(m, q, cP, b+92, b+88, b+84, cQ)
	a = m.M
	switch e0 + 1 {
	case 0:
		af = r
		ag = s
		ah = L
		goto ak
	case 1:
		goto al
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cV
	if cV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	cW = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[91])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[107])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a5, e2)
	a = m.M
	if ab == a4 {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		t = ab
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cX + 1
	t = ab
G:
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e7 = m.G32
	if e6 == e7 {
		goto an
	}
	ac = t
	c4 = 0
	c5 = -2147483647
	c6 = cR
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	c7 = 0
	e8 = Fn8160(m, ac, c6, c5, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e8
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == c7 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e9 == 0 {
		goto s
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[91])))
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[107])))
	fb = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a7, fb)
	a = m.M
	if ad == dc {
		goto ap
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		u = ad
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = de + 1
	u = ad
I:
	ff = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fg = m.G32
	if ff == fg {
		goto aq
	}
	ae = u
	dl = 0
	dm = -2147483647
	dn = cR
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dl
	do = 0
	N = Fn8160(m, ae, dn, dm, do)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == do {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if N != 0 {
		goto as
	}
s:
	ax = 0
u:
	af = aa
	ag = Z
	ah = ax
ak:
	if ag == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	ay = 371
	if af == 0 {
		F = q
		G = j
		H = ah
		I = ay
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dB {
		F = q
		G = j
		H = ah
		I = ay
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dC
	if dC != 0 {
		F = q
		G = j
		H = ah
		I = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = q
	G = j
	H = ah
	I = ay
	goto c
K:
	q = z
	cP = 0
	cQ = bm
	goto F
f:
	J = W
	O = X
	P = 0
	Q = Y
	goto e
at:
	if bc&100663296 == 0 {
		goto au
	}
	br = 0
	e = m.Env.PyList_New(m, br)
	a = m.M
	if e != 0 {
		goto av
	}
	d = br
	g = 373
	goto a
aw:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	d1 = m.G5
	if c != d1 {
		goto ax
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 21364
	d2 = m.G4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, bg+107539, b)
	a = m.M
	W = j
	X = bf
	Y = 371
	goto f
ay:
	if y == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if bc&536870912 == v {
		goto at
	}
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto aw
	}
	d = v
	g = 371
	goto a
B:
	if l2 != 1 {
		goto aj
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	c = ak
	goto w
C:
	aH = 0
	dT = m.G1
	dU = Fn8404(m, l3, l1+l2<<2, b+72, aH, b+68, l2, aF, dT+72246, aH)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dU < aH {
		goto ay
	}
	if l2 != 0 {
		c = y
		goto w
	}
	if y != 0 {
		c = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 72246
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 107899
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aj+107279, b+48)
	a = m.M
	goto d
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	goto C
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G9
	d6 = m.G1
	if bh == d5 {
		goto aB
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[108])))
	d7 = m.G10
	if bh != d7 {
		goto aC
	}
aB:
	bj = m.Env.PyDict_Size(m, c)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		R = c
		aL = bj
		aM = 1
		goto L
	}
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + bl
	R = c
	aL = bj
	aM = bl
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	if R != 0 {
		q = R
		cP = aL
		cQ = aM
		goto F
	}
	W = j
	X = 0
	Y = 371
	goto f
aC:
	if bi == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bm = 0
	z = m.Env.PyObject_VectorcallMethod(m, bi, b+72, int32(-2147483647), bm)
	a = m.M
	if z != 0 {
		goto aE
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	W = j
	X = bn
	Y = 371
	goto f
h:
	R = am
	aL = an
	aM = 0
	goto L
aD:
	ea = m.Env.PyObject_GetIter(m, c)
	a = m.M
	am = ea
	an = 0
	goto h
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d8 = m.G13
	if bo == d8 {
		goto K
	}
	d9 = m.G11
	if bo == d9 {
		goto K
	}
	aJ = m.Env.PyObject_GetIter(m, z)
	a = m.M
	aK = 0
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		am = aJ
		an = aK
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		am = aJ
		an = aK
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	am = aJ
	an = aK
	goto h
au:
	eu = m.G25
	if aI == eu {
		goto aF
	}
	ev = m.G25
	ew = m.Env.PyType_IsSubtype(m, aI, ev)
	a = m.M
	if ew == 0 {
		goto M
	}
aF:
	b6 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[91])))
	aY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[109])))
	ey = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aY, ey)
	a = m.M
	if U == 0 {
		goto aG
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		o = U
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b7 + 1
	o = U
N:
	eC = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[110])))
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cb == 0 {
		goto aH
	}
	eE = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, o, ca)
	a = m.M
	p = eE
aI:
	cc = 374
	if p != 0 {
		goto aJ
	}
	d = o
	g = cc
	goto a
av:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = m.G11
	if bs == eb {
		goto aK
	}
	ec = m.G13
	if bs != ec {
		goto aL
	}
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		bu = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 1
	bu = 0
aM:
	h = c
	by = bu
	aN = 0
aN:
	w = by
	i = 0
O:
	if aN != 0 {
		goto aO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ef = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ee != ef {
		goto aP
	}
	if bz <= w {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(eg+w<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bA < 1073741824 {
		aQ = aO
		bC = bA
		goto P
	}
	aR = aO
Q:
	aT = w + 1
	x = aR
aQ:
	if i == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	bM = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[91])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
	el = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aU, el)
	a = m.M
	if S == bL {
		goto aR
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		n = S
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bN + 1
	n = S
R:
	ep = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eq = m.G32
	if ep == eq {
		goto aS
	}
	T = n
	bU = 0
	bV = -2147483647
	bW = b + 76
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	bX = 0
	A = Fn8160(m, T, bW, bV, bX)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq == bX {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if A != 0 {
		goto aU
	}
	B = x
	C = 0
j:
	aX = 373
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		F = h
		G = e
		H = C
		I = aX
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		F = h
		G = e
		H = C
		I = aX
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	J = e
	O = h
	P = C
	Q = aX
	goto e
aL:
	bv = 373
	bw = 0
	ao = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ao == 0 {
		J = e
		O = 0
		P = bw
		Q = bv
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	if bx == 0 {
		F = ao
		G = e
		H = bw
		I = bv
		goto c
	}
	h = ao
	by = -1
	aN = bx
	goto aN
aV:
	B = x
	C = A
	goto j
aW:
	aS = 0
	if i == aS {
		goto aX
	}
	B = i
	C = aS
	goto j
i:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto T
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if i == 0 {
		f = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		f = e
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = e
	goto b
aO:
	bD = m.T0[aN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bD != 0 {
		aT = w
		x = bD
		goto aQ
	}
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto i
	}
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Fn8202(m, bE, ei)
	a = m.M
	if ej == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bC + 1
	aR = aQ
	goto Q
aP:
	if bz <= w {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+16+w<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		aR = aP
		goto Q
	}
	aQ = aP
	bC = bB
	goto P
aX:
	J = e
	O = h
	P = aS
	Q = 373
	goto e
aR:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto U
	}
	em = m.G20
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bO, en)
	a = m.M
	if eo != 0 {
		goto aY
	}
	B = x
	C = 0
	goto j
U:
	bP = Fn8170(m, aU)
	a = m.M
	if bP != 0 {
		n = bP
		goto R
	}
	B = x
	C = 0
	goto j
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aS:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bQ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bQ + 1
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bR + 1
a0:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	T = aV
	bU = ap
	bV = 2
	bW = b + 72
	goto aT
aU:
	er = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(er <= aW) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW + 1
		es = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(es+aW<<2))) = A
		w = aT
		i = x
		goto O
	}
	et = m.Env.PyList_Append(m, e, A)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if et == 0 {
		w = aT
		i = x
		goto O
	}
	goto aV
k:
	f = c
	goto b
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if cx&268435456 == 0 {
		goto a1
	}
	eO = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[111])))
	cz = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if cz == 0 {
		goto a2
	}
	eP = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	D = eP
a3:
	if D != 0 {
		goto a4
	}
	d = v
	g = 377
	goto a
aG:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto X
	}
	ez = m.G20
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, b8, eA)
	a = m.M
	if eB != 0 {
		goto a5
	}
	d = v
	g = 374
	goto a
X:
	b9 = Fn8170(m, aY)
	a = m.M
	if b9 != 0 {
		o = b9
		goto N
	}
	d = v
	g = 374
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aH:
	eF = m.Env.PyObject_GetAttr(m, o, ca)
	a = m.M
	p = eF
	goto aI
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto Y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	eG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eH = m.G32
	if eG == eH {
		goto a6
	}
	cj = b + 76
	K = 0
	V = p
	ck = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	cl = 0
	k = Fn8160(m, V, cj, ck, cl)
	a = m.M
	if K == cl {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cm {
		goto z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cn
	if cn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	if k != 0 {
		goto a8
	}
	d = 0
	g = cc
	goto a
a6:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf + 1
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cg {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cg + 1
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	cj = b + 72
	K = a0
	V = aZ
	ck = 2
	goto a7
a8:
	eI = m.G26
	if k == eI {
		goto ab
	}
	eJ = m.G14
	if k == eJ {
		goto ab
	}
	eK = m.G5
	if k != eK {
		goto bb
	}
ab:
	eL = m.G26
	cs = base.B2i32(k == eL)
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	if cs != 0 {
		goto M
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = m.G33
	if eM != eN {
		goto bd
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
	goto k
bb:
	cq = 0
	cr = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cq <= cr {
		cs = cr
		goto bc
	}
	W = k
	X = cq
	Y = 374
	goto f
bd:
	cw = m.Env.PyObject_Str(m, c)
	a = m.M
	if cw != 0 {
		f = cw
		goto b
	}
	d = 0
	g = 375
	goto a
a1:
	if cx&134217728 == 0 {
		goto be
	}
	eV = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[112])))
	cK = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if cK == 0 {
		goto bf
	}
	eW = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	E = eW
bg:
	if E != 0 {
		goto bh
	}
	d = v
	g = 379
	goto a
a2:
	eQ = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	D = eQ
	goto a3
a4:
	cA = 0
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[113])))
	l = Fn8205(m, D, eS, cA)
	a = m.M
	if l == 0 {
		az = D
		aA = cA
		aB = 377
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		goto ad
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cC
	if cC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
bi:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	cE = m.Env.PyObject_VectorcallMethod(m, eU, b+72, int32(-2147483647), a2)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto A
	}
	a3 = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		cH = a3
		goto bj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG
bj:
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if cE != 0 {
		f = cE
		goto b
	}
	d = a2
	g = 377
	goto a
be:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
	goto k
bf:
	eX = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	E = eX
	goto bg
bh:
	cL = 0
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[113])))
	ar = Fn8205(m, E, eZ, cL)
	a = m.M
	if ar == 0 {
		W = E
		X = cL
		Y = 379
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(cM <= 1073741823) {
		f = ar
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		f = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = ar
	goto b
al:
	dx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	Fn8127(m, s)
	a = m.M
	Fn8127(m, r)
	a = m.M
	f = j
	goto b
am:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bk
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cY, e4)
	a = m.M
	if e5 == 0 {
		ax = L
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cZ = Fn8170(m, a5)
	a = m.M
	if cZ == 0 {
		ax = L
		goto u
	}
	t = cZ
	goto G
an:
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c0 + 1
bl:
	c1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c1 + 1
bm:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	ac = a6
	c4 = as
	c5 = 2
	c6 = b + 72
	goto ao
as:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fh = m.Env.PyDict_SetItem(m, j, aw, N)
	a = m.M
	if fh == 0 {
		goto bn
	}
	ax = N
	goto u
ap:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bo
	}
	fc = m.G20
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, df, fd)
	a = m.M
	if fe == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dg = Fn8170(m, a7)
	a = m.M
	if dg == 0 {
		goto s
	}
	u = dg
	goto I
aq:
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dh + 1
bp:
	di = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < di {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = di + 1
bq:
	dj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	ae = a8
	dl = au
	dm = 2
	dn = b + 72
	goto ar
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		r = aa
		s = Z
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		r = aa
		s = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	r = aa
	s = Z
	goto o
}
func Fn8621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ee, b, bq, ef, aj, br, aR, bs, aS, bt, eg, eh, aT, bu, aU, bv int32
	var ak, ei, ej, ek, el, em, bw, aV, aW, bx, en, by, bz, aX, G, H int32
	var eo, ep, eq, er, bA, z, bB, I, bC, es, aY, et, N, bD, bE, eu int32
	var ev, ew, bF, r, ex, bG, ey, bH, ez, eA, g, aZ, bI, bJ, bK, eB int32
	var eC, d, bL, a0, bM, bN, bO, bP, bQ, bR, eD, a1, eE, O, bS, bT int32
	var eF, eG, eH, bU, s, eI, eJ, a2, a3, bV, bW, bX, bY, J, bZ, P int32
	var b0, c, b1, b2, b3, b4, b5, eK, a4, eL, Q, b6, b7, eM, eN, eO int32
	var b8, t, eP, b9, eQ, ca, eR, eS, u, cb, cc, cd, eT, a5, eU, R int32
	var ce, cf, eV, eW, eX, cg, K, ch, ci, cj, ck, cl, eY, a6, eZ, S int32
	var cm, cn, e0, e1, e2, co, v, e3, cp, e4, cq, e5, e6, w, a7, cr int32
	var cs, e7, e8, a8, a9, ct, cu, cv, cw, T, cx, L, cy, f, cz, cA int32
	var cB, cC, e9, fa, fb, cD, cE, cF, fc, ba, al, bb, cG, cH, e, cI int32
	var fd, fe, cJ, cK, am, ff, cL, cM, h, bc, x, k, fg, fh, cN, fi int32
	var bd, cO, be, cP, cQ, bf, bg, cR, cS, fj, fk, fl, cT, cU, cV, i int32
	var an, cW, cX, cY, cZ, fm, bh, fn, U, c0, c1, fo, fp, fq, c2, y int32
	var fr, c3, fs, c4, ft, fu, j, bi, c5, c6, c7, fv, fw, V, c8, bj int32
	var c9, da, db, fx, fy, W, X, dc, dd, bk, bl, de, df, ao, A, B int32
	var ap, Y, dg, dh, di, dj, dk, dl, dm, dn, do, fz, dp, aq, dq, fA int32
	var fB, dr, ds, dt, du, dv, dw, dx, bm, bn, dy, dz, dA, dB, dC, dD int32
	var dE, ar, as, Z, at, au, av, aw, ax, dF, dG, ay, az, aA, aB, aC int32
	var aD, aE, dH, dI, C, aa, ab, ac, aF, ad, dJ, dK, dL, dM, aG, aH int32
	var dN, dO, dP, dQ, ae, dR, dS, bo, bp, dT, dU, dV, l, n, o, p int32
	var q, dW, dX, D, E, af, ag, dY, dZ, d0, d1, aI, aJ, d2, aK, aL int32
	var d3, d4, F, aM, d5, d6, aN, d7, d8, ah, aO, fC, fD, fE, aP, d9 int32
	var ea, aQ, eb, ec, ed, ai int32
	var fF int64
	_, _ = ek, fE
	ee = m.G0
	b = ee - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	fF = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	if l3 == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto D
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto E
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 66368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 29282
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, ak+107279, b)
	a = m.M
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	ed = m.G1
	Fn8538(m, ed+66360, 70, ed+2696)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == 0 {
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	if ea != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 66368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO + 29282
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aO+107279, b+32)
	a = m.M
	goto d
aw:
	ah = G + 2
	goto b
ax:
	ah = G + 3
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
ay:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[116])))
	aY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[117])))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aY, et)
	a = m.M
	if N == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		r = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	r = N
F:
	ex = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[118])))
	ey = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bH == 0 {
		goto aA
	}
	ez = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, r, bG)
	a = m.M
	g = ez
aB:
	if g != 0 {
		goto aC
	}
	aZ = 0
	dy = aZ
	dz = r
	dA = aZ
	dB = aZ
	dC = 72
	dD = z
aD:
	dE = 0
	ar = dE
	as = dy
	Z = dz
	at = dA
	au = dB
	av = dC
	aw = dD
	ax = dE
G:
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dG
	if dG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if ax == 0 {
		C = ar
		aa = as
		ab = at
		ac = au
		aF = av
		ad = aw
		goto k
	}
	ay = ar
	az = as
	aA = at
	aB = au
	aC = av
	aD = aw
	aE = ax
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	C = ay
	aa = az
	ab = aA
	ac = aB
	aF = aC
	ad = aD
k:
	if C == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	dL = m.G1
	Fn8538(m, dL+66360, aF, dL+2696)
	a = m.M
	dM = 0
	if aa != 0 {
		l = aa
		n = ab
		o = ac
		p = ad
		q = dM
		goto a
	}
	D = ab
	E = ac
	af = ad
	ag = dM
m:
	if D == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto n
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if af == 0 {
		F = ag
		goto p
	}
	aK = af
	aL = ag
aF:
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		F = aL
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		F = aL
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	F = aL
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		ai = F
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		ai = F
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d8
	if d8 != 0 {
		ai = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = F
	goto f
I:
	bw = (2 - l2) & 3
	if bw == 0 {
		aX = l2
		goto aG
	}
	aV = l2
	aW = b + 56 + l2<<2
	bx = bw
aH:
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if en == 0 {
		ah = aV
		goto b
	}
	by = aV + 1
	bz = bx + -1
	if bz != 0 {
		aV = by
		aW = aW + 4
		bx = bz
		goto aH
	}
	aX = by
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aX
	H = b + 56 + aX<<2
aI:
	eo = *(*int32)(unsafe.Add(a, uint32(H)))
	if eo == 0 {
		ah = G
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ep != 0 {
		goto aJ
	}
	ah = G + 1
	goto b
at:
	el = m.G1
	em = Fn8614(m, l3, br, b+64, b+56, l2, aj, el+66368)
	a = m.M
	if em < 0 {
		goto d
	}
	goto I
D:
	if l2 != 2 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto g
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	eg = m.G1
	eh = Fn8614(m, l3, br, b+64, b+56, l2, aj, eg+66368)
	a = m.M
	if eh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto I
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto E
aJ:
	eq = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eq == 0 {
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if er == 0 {
		goto ax
	}
	bA = G + 4
	if bA != 2 {
		G = bA
		H = H + 16
		goto aI
	}
	goto g
h:
	d2 = m.G1
	Fn8538(m, d2+66360, aI, d2+2696)
	a = m.M
	aK = aJ
	aL = 0
	goto aF
r:
	aI = 72
	aJ = z
	goto h
az:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aO
	}
	eu = m.G20
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bE, ev)
	a = m.M
	if ew == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bF = Fn8544(m, aY)
	a = m.M
	if bF == 0 {
		goto r
	}
	r = bF
	goto F
aA:
	eA = m.Env.PyObject_GetAttr(m, r, bG)
	a = m.M
	g = eA
	goto aB
a:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = n
	E = o
	af = p
	ag = q
	goto m
J:
	dV = 0
	l = c
	n = dU
	o = dV
	p = d
	q = dV
	goto a
s:
	dT = m.G1
	Fn8538(m, dT+66360, bo, dT+2696)
	a = m.M
	dU = bp
	goto J
K:
	bo = dS
	bp = 0
	goto s
L:
	dS = 74
	goto K
c:
	dR = m.G1
	Fn8538(m, dR+66360, ae, dR+2696)
	a = m.M
	dU = 0
	goto J
M:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ae = dQ
	goto c
N:
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		ae = aH
		goto c
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		ae = aH
		goto c
	}
	dP = aG
	dQ = aH
	goto M
t:
	dS = 76
	goto K
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto u
	}
	a0 = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		bN = a0
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM
aQ:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if d == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bR = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[116])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[120])))
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, a1, eE)
	a = m.M
	if O == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		s = O
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	s = O
Q:
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eJ = m.G32
	if eI == eJ {
		goto aS
	}
	J = 0
	bZ = -2147483647
	P = s
	b0 = b + 68
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn8537(m, P, b0, bZ)
	a = m.M
	if J == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if c != 0 {
		goto aU
	}
	aI = 73
	aJ = d
	goto h
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto S
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bT, eG)
	a = m.M
	if eH != 0 {
		goto aV
	}
	aI = 73
	aJ = d
	goto h
S:
	bU = Fn8544(m, a1)
	a = m.M
	if bU != 0 {
		s = bU
		goto Q
	}
	aI = 73
	aJ = d
	goto h
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW + 1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	J = a3
	bZ = 2
	P = a2
	b0 = b + 64
	goto aT
aU:
	b5 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[116])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[117])))
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a4, eL)
	a = m.M
	if Q == 0 {
		goto aY
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b6 {
		t = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6 + 1
	t = Q
U:
	eP = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[118])))
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if ca == 0 {
		goto aZ
	}
	eR = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, t, b9)
	a = m.M
	u = eR
a0:
	if u != 0 {
		goto a1
	}
	aG = t
	aH = 74
	goto N
aY:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a2
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b7, eN)
	a = m.M
	if eO == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	b8 = Fn8544(m, a4)
	a = m.M
	if b8 == 0 {
		goto L
	}
	t = b8
	goto U
aZ:
	eS = m.Env.PyObject_GetAttr(m, t, b9)
	a = m.M
	u = eS
	goto a0
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cd = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[116])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[121])))
	eU = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eT, a5, eU)
	a = m.M
	if R == 0 {
		goto a3
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		K = R
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ce + 1
	K = R
W:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto Y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	if u != K {
		goto a4
	}
	cl = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[116])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[122])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a6, eZ)
	a = m.M
	if S == 0 {
		goto a5
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		v = S
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cm + 1
	v = S
Z:
	e3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[123])))
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cq == 0 {
		goto a6
	}
	e5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, v, cp)
	a = m.M
	w = e5
a7:
	if w != 0 {
		goto a8
	}
	a7 = 0
	ay = a7
	az = c
	aA = a7
	aB = a7
	aC = 76
	aD = d
	aE = v
	goto aE
a9:
	dy = c
	dz = am
	dA = e
	dB = 0
	dC = 79
	dD = d
	goto aD
w:
	ar = bm
	as = c
	Z = h
	at = e
	au = i
	av = bn
	aw = d
	ax = c
	goto G
aa:
	bm = 0
	bn = 80
	goto w
ab:
	ar = 0
	as = c
	Z = h
	at = e
	au = dv
	av = dw
	aw = d
	ax = dx
	goto G
ac:
	dv = i
	dw = du
	dx = dm
	goto ab
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		ae = 74
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	dt = 74
	if ds != 0 {
		ae = dt
		goto c
	}
	dP = u
	dQ = dt
	goto M
a3:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ba
	}
	eV = m.G20
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cf, eW)
	a = m.M
	if eX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cg = Fn8544(m, a5)
	a = m.M
	if cg == 0 {
		goto ad
	}
	K = cg
	goto W
a4:
	cH = 0
	e = m.Env.PyList_New(m, cH)
	a = m.M
	if e != 0 {
		goto bb
	}
	bo = 78
	bp = cH
	goto s
a5:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bc
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cn, e1)
	a = m.M
	if e2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	co = Fn8544(m, a6)
	a = m.M
	if co == 0 {
		goto t
	}
	v = co
	goto Z
a6:
	e6 = m.Env.PyObject_GetAttr(m, v, cp)
	a = m.M
	w = e6
	goto a7
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e8 = m.G32
	if e7 == e8 {
		goto bd
	}
	T = w
	cx = b + 68
	L = 0
	cy = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	f = Fn8537(m, T, cx, cy)
	a = m.M
	if L == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if f == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G11
	if e9 != fa {
		goto ag
	}
	fb = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if fb == 0 {
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD <= 1073741823 {
		goto bf
	}
	l = c
	n = 0
	o = 0
	p = d
	q = f
	goto a
bd:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ct {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ct + 1
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cu + 1
bh:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto ah
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	T = a8
	cx = b + 64
	L = a9
	cy = 3
	goto be
ai:
	bb = 0
	if ba <= 1073741823 {
		goto bi
	}
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
ag:
	cF = m.Env.PySequence_List(m, f)
	a = m.M
	if cF != 0 {
		goto bj
	}
	aG = f
	aH = 76
	goto N
bf:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	ba = cE
	al = f
	goto ai
bj:
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = fc
	al = cF
	goto ai
bi:
	cG = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		l = c
		n = bb
		o = 0
		p = d
		q = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G11
	if cI == fd {
		goto bk
	}
	fe = m.G13
	if cI != fe {
		goto bl
	}
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		cK = 0
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ + 1
	cK = 0
bm:
	cM = 0
	h = I
	bc = cK
bn:
	x = cM
	k = 0
y:
	if bc != 0 {
		goto bo
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg != fh {
		goto bp
	}
	if cN <= x {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fi+x<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cO < 1073741824 {
		cQ = cO
		bf = bd
		goto aj
	}
	bg = bd
ak:
	i = bg
	an = x + 1
bq:
	if k == 0 {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
br:
	cZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[116])))
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[117])))
	fn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bh, fn)
	a = m.M
	if U == 0 {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		y = U
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c0 + 1
	y = U
al:
	fr = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[118])))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if c4 == 0 {
		goto bt
	}
	ft = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, y, c3)
	a = m.M
	j = ft
bu:
	bi = 80
	if j == 0 {
		bm = y
		bn = bi
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c7 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	V = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483646), int32(0))
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto A
	}
	bj = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		da = bj
		goto bw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9
bw:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if V != 0 {
		goto bx
	}
	bm = 0
	bn = bi
	goto w
bl:
	am = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if am == 0 {
		bo = 79
		bp = e
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cL == 0 {
		goto a9
	}
	cM = -1
	h = am
	bc = cL
	goto bn
an:
	du = 81
	goto ac
i:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if cV <= 1073741823 {
		goto by
	}
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bo:
	cR = m.T0[bc].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cR != 0 {
		i = cR
		an = x
		goto bq
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto i
	}
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn8559(m, cS, fk)
	a = m.M
	if fl != 0 {
		goto bz
	}
	dv = k
	dw = 79
	dx = 0
	goto ab
aj:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cQ + 1
	bg = bf
	goto ak
bp:
	if cN <= x {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+16+x<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cP {
		bg = be
		goto ak
	}
	cQ = cP
	bf = be
	goto aj
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
by:
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bs:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bA
	}
	fo = m.G20
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c1, fp)
	a = m.M
	if fq == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	c2 = Fn8544(m, bh)
	a = m.M
	if c2 == 0 {
		goto aa
	}
	y = c2
	goto al
bt:
	fu = m.Env.PyObject_GetAttr(m, y, c3)
	a = m.M
	j = fu
	goto bu
bx:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = m.G32
	if fx == fy {
		goto bB
	}
	ao = -2147483647
	A = 0
	B = c
	ap = b + 68
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	Y = Fn8537(m, B, ap, ao)
	a = m.M
	if A == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	dm = 0
	if Y == dm {
		du = bi
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	fz = m.G5
	if Y != fz {
		x = an
		k = i
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp <= aq {
		goto as
	}
	if aq <= dp>>1 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq + 1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+aq<<2))) = i
	x = an
	k = i
	goto y
bB:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dc + 1
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dd + 1
bE:
	bk = 2
	bl = b + 64
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = bk
	A = X
	B = W
	ap = bl
	goto B
as:
	fB = m.Env.PyList_Append(m, e, i)
	a = m.M
	if fB != -1 {
		x = an
		k = i
		goto y
	}
	goto an
	goto an
}
func Fn9196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dS, b, bk, aX, aY, bl, aZ, bm, a0, bn, a1, dT, dU, bo, dV int32
	var bp, dW, bq, aB, dX, a2, dY, aC, br, a3, a4, bs, a5, bt, dZ, bu int32
	var d0, bv, ao, d1, bw, bx, d2, d3, d4, Z, d5, by, bz, f, d6, bA int32
	var d7, d8, E, bB, d9, ea, eb, ec, bC, ed, ee, bD, aa, c, bE, bF int32
	var ef, bG, eg, eh, bH, ei, ej, ap, aq, bI, bJ, a6, a7, bK, bL, F int32
	var A, aD, aE, d, bM, bN, bO, bP, ek, el, bQ, em, bR, en, eo, ab int32
	var ep, bS, bT, bU, eq, a8, er, ar, bV, bW, es, et, eu, ev, ew, bX int32
	var e, ex, a9, bY, x, bZ, ey, b0, ez, b1, eA, eB, k, eC, eD, eE int32
	var b2, b3, eF, b4, eG, ba, aF, b5, B, eH, i, b6, b7, b8, b9, eI int32
	var ca, eJ, cb, eK, eL, g, eM, G, cc, eN, cd, eO, eP, eQ, eR, eS int32
	var aG, ce, cf, eT, aH, eU, cg, ch, ci, h, eV, cj, eW, eX, eY, ck int32
	var eZ, e0, cl, e1, e2, e3, cm, H, cn, co, cp, cq, cr, cs, e4, ct int32
	var e5, cu, e6, I, e7, bb, J, e8, cv, bc, cw, bd, cx, e9, K, l int32
	var j, fa, cy, fb, cz, fc, fd, y, fe, cA, ff, cB, fg, fh, cC, aI int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, as, fi, L, C, fj, cL, fk, fl int32
	var fm, fn, fo, be, cM, bf, cN, fp, cO, bg, cP, fq, fr, bh, fs, aJ int32
	var cQ, aK, cR, cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, aM, c1, c2 int32
	var c3, c4, c5, c6, ft, N, c7, c8, fu, fv, p, c9, da, fw, db, dc int32
	var fx, fy, aN, dd, bi, de, df, dg, fz, fA, dh, fB, di, fC, at, au int32
	var z, av, dj, O, P, Q, R, S, dk, dl, dm, dn, do, fD, fE, q int32
	var n, r, s, t, u, v, w, dp, dq, ac, ad, ae, af, ag, ah, ai int32
	var dr, ds, aw, ax, ay, aO, T, U, dt, du, dv, dw, dx, bj, aj, ak int32
	var al, am, an, dy, dz, V, W, X, Y, dA, dB, dC, dD, o, D, aP int32
	var dE, dF, aQ, dG, dH, aR, dI, dJ, dK, aS, fF, fG, fH, aT, dL, dM int32
	var aU, dN, dO, aV, dP, dQ, dR, az, aA int32
	var fI, fJ int64
	_, _, _ = d1, d4, fH
	aW = 0
	dS = m.G0
	b = dS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bk = m.G1
	fI = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	if l3 == aW {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto n
	}
	if aX == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 88073
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 29282
	d1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bw = ao + 7868
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 2 {
		goto ap
	}
	bx = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ao+107279, b)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dN {
		goto o
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO
	if dO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dQ
	if dQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	dR = m.G1
	Fn8953(m, dR+87974, 472, dR+1770)
	a = m.M
	az = b
	aA = 0
g:
	m.G0 = az + 96
	return aA
n:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 88073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 29282
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aS+107279, b+32)
	a = m.M
	goto n
d:
	d5 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[126])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto ar
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	E = d7
as:
	if E != 0 {
		goto at
	}
	bB = m.G1
	Fn8953(m, bB+87974, 473, bB+1770)
	a = m.M
	o = b
	D = 0
h:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+80))
	if aP == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if aQ == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aR == 0 {
		az = o
		aA = D
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		az = o
		aA = D
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		az = o
		aA = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = o
	aA = D
	goto g
K:
	switch l2 + -2 {
	case 0:
		a3 = aW
		goto P
	case 1:
		goto au
	default:
		goto am
	}
L:
	a1 = 0
	dT = m.G1
	dU = Fn9114(m, l3, l1+l2<<2, b+64, a1, b+80, l2, aX, dT+88073, a1)
	a = m.M
	if dU < a1 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo != 0 {
		aB = bo
		goto av
	}
	dV = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bp {
		goto aw
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bp + 1
aw:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	aB = bq
av:
	if 1 < uint32(l2) {
		Z = aB
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dX == 0 {
		dK = l2
		goto O
	}
	a2 = l2 + 1
	if a2 == 2 {
		Z = aB
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+80+a2<<2)))
	if dY == 0 {
		dK = a2
		goto O
	}
	Z = aB
	goto d
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	goto L
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	goto M
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	goto N
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bs + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	if a3 != 0 {
		Z = a3
		goto d
	}
	dZ = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bu {
		goto aC
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bu + 1
aC:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	Z = bv
	goto d
au:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	a3 = aC
	goto P
an:
	bw = ao + 8549
	goto ao
ap:
	bx = 2
	goto aq
ar:
	d8 = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	E = d8
	goto as
at:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[127])))
	eb = m.Env.PyObject_GetOptionalAttr(m, E, ea, b+64)
	a = m.M
	if eb != 0 {
		goto aE
	}
	ec = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bC {
		goto aF
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bC + 1
aF:
	ee = m.G5
	c = ee
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	ef = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bG {
		goto aH
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bG + 1
aH:
	eh = m.G5
	if c != eh {
		goto aI
	}
	N = 0
R:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c7 + 1
aJ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	fw = m.G5
	db = 488
	if p == 0 {
		O = fw
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = m.Env.PyObject_VectorcallMethod(m, fy, b+64, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto s
	}
	bi = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		df = bi
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto s
	}
	df = de
aL:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	fz = m.G5
	if aN == 0 {
		O = fz
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	fA = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < dh {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fB = m.G5
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = di
	if di != 0 {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fC = m.G5
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	at = b
	au = c
	z = aN
	av = N
t:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if dj <= 1073741823 {
		goto aM
	}
	aj = z
	ak = at
	al = au
	am = z
	an = av
u:
	dy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dy {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dz
	if dz != 0 {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	V = aj
	W = ak
	X = am
	Y = an
v:
	if V == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if Y == 0 {
		o = W
		D = X
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		o = W
		D = X
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dD
	if dD != 0 {
		o = W
		D = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = W
	D = X
	goto h
i:
	if T == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if U == 0 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	dx = m.G1
	Fn8953(m, dx+87974, aO, dx+1770)
	a = m.M
	bj = 0
	if ax == bj {
		V = aw
		W = b
		X = bj
		Y = ay
		goto v
	}
	aj = aw
	ak = b
	al = ax
	am = bj
	an = ay
	goto u
j:
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aw = ac
	ax = ad
	ay = ae
	aO = af
	T = ag
	U = ah
	goto i
a:
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if w == 0 {
		aw = q
		ax = r
		ay = s
		aO = t
		T = u
		U = v
		goto i
	}
	ac = q
	ad = r
	ae = s
	af = t
	ag = u
	ah = v
	ai = w
	goto j
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD != 0 {
		c = bD
		goto aG
	}
	aa = 0
	q = aa
	n = E
	r = aa
	s = aa
	t = 473
	u = aa
	v = aa
	w = aa
	goto a
U:
	fD = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, fD, dl)
	a = m.M
	fE = m.G5
	q = fE
	n = i
	r = c
	s = d
	t = G
	u = dm
	v = dn
	w = e
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(z))) = dj + 1
	aj = z
	ak = at
	al = au
	am = z
	an = av
	goto u
b:
	dk = m.G1
	Fn8953(m, dk+87974, P, dk+1770)
	a = m.M
	aj = O
	ak = Q
	al = R
	am = 0
	an = S
	goto u
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aN:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G32
	if ei == ej {
		goto aO
	}
	F = c
	A = 0
	aD = b + 68
	aE = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	d = Fn8941(m, F, aD, aE)
	a = m.M
	if A == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	ek = m.G5
	if d != 0 {
		goto aP
	}
	O = ek
	P = 476
	Q = b
	R = c
	S = 0
	goto b
aO:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aR:
	a6 = 3
	a7 = b + 64
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = ap
	A = aq
	aD = a7
	aE = a6
	goto z
aP:
	el = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[126])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bR == 0 {
		goto aS
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	ab = en
aT:
	ep = m.G5
	if ab != 0 {
		goto aU
	}
	O = ep
	P = 477
	Q = b
	R = c
	S = d
	goto b
aS:
	eo = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	ab = eo
	goto aT
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	if d == ab {
		N = d
		goto R
	}
	bU = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[129])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[130])))
	er = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, eq, a8, er)
	a = m.M
	if ar == 0 {
		goto aV
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bV {
		e = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bV + 1
	e = ar
X:
	ex = m.G5
	a9 = 480
	bY = 0
	x = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if x != 0 {
		goto aW
	}
	ac = ex
	ad = c
	ae = d
	af = a9
	ag = 0
	ah = bY
	ai = e
	goto j
aV:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto Y
	}
	es = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.G5
	ev = m.Env.PyErr_GivenExceptionMatches(m, bW, et)
	a = m.M
	if ev != 0 {
		goto aX
	}
	O = eu
	P = 480
	Q = b
	R = c
	S = d
	goto b
Y:
	ew = m.G5
	bX = Fn8951(m, a8)
	a = m.M
	if bX != 0 {
		e = bX
		goto X
	}
	O = ew
	P = 480
	Q = b
	R = c
	S = d
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	ey = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[131])))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b1 == 0 {
		goto aZ
	}
	eA = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, b0)
	a = m.M
	k = eA
a0:
	eC = m.G5
	if k == 0 {
		ac = eC
		ad = c
		ae = d
		af = a9
		ag = x
		ah = bY
		ai = e
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G13
	if eD != eE {
		goto a1
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b2 <= 1073741823 {
		goto a2
	}
	B = k
B:
	eH = m.G5
	i = m.Env.PyNumber_Add(m, x, B)
	a = m.M
	if i == 0 {
		ac = eH
		ad = c
		ae = d
		af = a9
		ag = x
		ah = B
		ai = e
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	eI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[132])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if cb == 0 {
		goto a3
	}
	eK = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, f, ca)
	a = m.M
	g = eK
a4:
	eM = m.G5
	G = 480
	if g != 0 {
		goto a5
	}
	cc = 0
	q = eM
	n = i
	r = c
	s = d
	t = G
	u = cc
	v = cc
	w = e
	goto a
aZ:
	eB = m.Env.PyObject_GetAttr(m, f, b0)
	a = m.M
	k = eB
	goto a0
ab:
	if 1073741823 < ba {
		B = aF
		goto B
	}
	b5 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		B = aF
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = aF
	goto B
a1:
	eF = m.G5
	b4 = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if b4 != 0 {
		goto a6
	}
	q = eF
	n = k
	r = c
	s = d
	t = 480
	u = x
	v = 0
	w = e
	goto a
a2:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	ba = b3
	aF = k
	goto ab
a6:
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = eG
	aF = b4
	goto ab
a3:
	eL = m.Env.PyObject_GetAttr(m, f, ca)
	a = m.M
	g = eL
	goto a4
a5:
	eN = m.G1
	cd = m.G5
	eO = m.G16
	if g == cd {
		dl = eN + 67955
		dm = cd
		dn = 0
		do = eO
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = m.G9
	if eP != eQ {
		goto a7
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if eR != 1 {
		goto a8
	}
	h = g
e:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cj == 0 {
		goto a9
	}
	eW = m.G1
	eX = m.G5
	eY = m.Env.Py_EnterRecursiveCall(m, eW+14230)
	a = m.M
	if eY == 0 {
		goto ba
	}
	q = eX
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ci
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eT = m.G9
	aH = Fn8941(m, eT, b+68, -2147483647)
	a = m.M
	eU = m.G5
	if aH != 0 {
		goto bb
	}
	q = eU
	n = i
	r = c
	s = d
	t = G
	u = g
	v = 0
	w = e
	goto a
a8:
	eS = m.G5
	aG = m.Env.PyDict_Copy(m, g)
	a = m.M
	if aG == 0 {
		q = eS
		n = i
		r = c
		s = d
		t = G
		u = g
		v = 0
		w = e
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		h = aG
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf == 0 {
		ci = aG
		goto ac
	}
	h = aG
	goto e
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		h = aH
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		h = aH
		goto e
	}
	ci = aH
	goto ac
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	e4 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ct {
		goto ah
	}
	e5 = m.G5
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = cu
	if cu != 0 {
		goto ah
	}
	e6 = m.G5
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ah:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bb = e7
bc:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto bd
	}
	e8 = m.G5
	if J != e8 {
		goto be
	}
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cv != 0 {
		bb = cv
		goto bc
	}
	bc = 0
	K = bc
	l = bc
	j = bc
bf:
	fa = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[133])))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cz == 0 {
		goto bg
	}
	fc = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	y = fc
bh:
	if y == 0 {
		goto k
	}
	fe = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[133])))
	ff = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ff)+76))
	if cB == 0 {
		goto bi
	}
	fg = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, H, cA, y)
	a = m.M
	cC = fg
bj:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if cC < 0 {
		goto bk
	}
	if 1073741823 < aI {
		goto ai
	}
	cD = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	if j == 0 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if l == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto c
	}
bl:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	ft = m.G5
	if H != ft {
		at = b
		au = c
		z = H
		av = d
		goto t
	}
	N = d
	goto R
a9:
	e3 = m.G5
	cm = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if cm != 0 {
		H = cm
		goto ad
	}
	q = e3
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ba:
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		H = ck
		goto ad
	}
	eZ = m.G1
	e0 = m.G5
	cl = 0
	e1 = m.G24
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		q = e0
		n = i
		r = c
		s = d
		t = G
		u = cl
		v = h
		w = e
		goto a
	}
	dl = eZ + 53532
	dm = cl
	dn = h
	do = e1
	goto U
be:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cw + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cx + 1
bn:
	e9 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	l = e9
	j = bd
	goto bf
bg:
	fd = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	y = fd
	goto bh
k:
	as = *(*int32)(unsafe.Add(a, uint32(I)+88))
	fi = m.G4
	if as == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fi)))
	if L != C {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	aK = as
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = K
	if aL == 0 {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if l == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ == 0 {
		goto bl
	}
	goto c
bi:
	fh = m.Env.PyObject_SetAttr(m, H, cA, y)
	a = m.M
	cC = fh
	goto bj
bk:
	if 1073741823 < aI {
		goto k
	}
	cK = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto k
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = K
	if aM == 0 {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto J
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	if c6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	O = H
	P = 482
	Q = b
	R = c
	S = d
	goto b
bo:
	fj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if cL&67108864 == 0 {
		goto bq
	}
	fk = Fn8960(m, L, C)
	a = m.M
	bh = fk
aj:
	if bh == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aJ = fs
ak:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = cQ
	if aJ == cQ {
		goto E
	}
	aK = aJ
	goto bp
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+84))
	if -1 < fm {
		goto m
	}
	if -1 < cL {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fn&1073741824 == 0 {
		goto m
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fo&64 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if be == 0 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cM < 1 {
		goto l
	}
	bf = be + 16
	cN = cM
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fp == C {
		aJ = as
		goto ak
	}
	cO = cN + -1
	if cO == 0 {
		goto l
	}
	bf = bf + 4
	cN = cO
	goto bs
m:
	fr = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bh = fr
	goto aj
br:
	bg = L
bt:
	if bg == 0 {
		goto bu
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if cP != C {
		bg = cP
		goto bt
	}
	aJ = as
	goto ak
bu:
	fq = m.G23
	bh = base.B2i32(C == fq)
	goto aj
}
func Fn9270(m *base.Module) int32 {
	a := m.M
	var aW, b, V, c, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, W, J, bc, bd, be, bf, bg, X, o, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, Y, f, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, Z, g, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, aa, B, bO, bP, bQ, bR, bS, bT, ab, C, bU, bV, bW, bX int32
	var bY, bZ, ac, t, b0, b1, b2, b3, b4, b5, ad, p, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, ae, h, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, af, z, cq, cr, cs, ct, cu, cv, cw, ag, K, cx, cy, cz int32
	var cA, cB, ah, q, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ai, j, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aj, k, cW, cX, cY, cZ int32
	var c0, c1, ak, c2, c3, c4, c5, al, r, c6, c7, c8, c9, da, db, dc int32
	var dd, de, am, u, df, dg, dh, di, dj, dk, dl, dm, an, D, dn, do int32
	var dp, dq, dr, ds, ao, A, dt, du, dv, dw, dx, dy, dz, ap, E, dA int32
	var dB, dC, dD, dE, dF, aq, F, dG, dH, dI, dJ, dK, dL, ar, L, dM int32
	var dN, dO, dP, dQ, as, N, dR, dS, dT, dU, dV, at, G, dW, dX, dY int32
	var dZ, d0, d1, au, d, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, av, l, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aw, s, ev, ew, ex, ey, ez, eA, eB, eC, eD, ax int32
	var O, eE, eF, eG, eH, eI, ay, P, eJ, eK, eL, eM, eN, az, H, eO int32
	var eP, eQ, eR, eS, eT, aA, Q, eU, eV, eW, eX, eY, aB, v, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, aC, I, e7, aD, e8, e9, fa, aE, w, fb int32
	var fc, aF, fd, fe, ff, fg, aG, x, fh, fi, aH, fj, fk, fl, fm, aI int32
	var n, fn, fo, fp, fq, aJ, fr, fs, ft, fu, aK, i, fv, fw, fx, fy int32
	var fz, aL, aM, fA, fB, fC, fD, aN, y, fE, fF, fG, aO, fH, fI, fJ int32
	var fK, aP, R, fL, fM, fN, fO, fP, aQ, aR, aS, T, aT, U, aU, aV int32
	var S int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	aW = m.G0
	b = aW - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	e = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	W = Fn9298(m, b+156, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))) = W
	if W == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[152])))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	X = Fn9298(m, b+152, b+160, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[154]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	Y = Fn9298(m, b+148, b+160, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	Z = Fn9298(m, b+144, b+160, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	aa = Fn9298(m, b+140, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175]))) = aa
	if aa == 0 {
		goto a
	}
	B = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	ab = Fn9298(m, b+136, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180]))) = ab
	if ab == 0 {
		goto a
	}
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[182])))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	ac = Fn9298(m, b+132, b+160, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	fQ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	ad = Fn9298(m, b+128, b+160, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	ae = Fn9298(m, b+124, b+160, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197]))) = ae
	if ae == 0 {
		goto a
	}
	h = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	fS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fS
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	af = Fn9298(m, b+120, b+160, co, cn, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	ag = Fn9298(m, b+116, b+160, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	ah = Fn9298(m, b+112, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[212]))) = ah
	if ah == 0 {
		goto a
	}
	q = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	ai = Fn9298(m, b+108, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	aj = Fn9298(m, b+104, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221]))) = aj
	if aj == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	al = Fn9298(m, b+100, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[227])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
	am = Fn9298(m, b+96, b+160, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[229]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[231])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	an = Fn9298(m, b+92, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[235])))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	ao = Fn9298(m, b+88, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[237]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	ap = Fn9298(m, b+84, b+160, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[244])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[245])))
	aq = Fn9298(m, b+80, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[246]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[249])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[250])))
	ar = Fn9298(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[251]))) = ar
	if ar == 0 {
		goto a
	}
	L = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[253])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	as = Fn9298(m, b+72, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255]))) = as
	if as == 0 {
		goto a
	}
	N = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	dU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[257])))
	dV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[258])))
	at = Fn9298(m, b+68, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[259]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[262])))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[263])))
	au = Fn9298(m, b+64, b+160, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[264]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	fT = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fT
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	av = Fn9298(m, b+60, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	aw = Fn9298(m, b+56, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289]))) = aw
	if aw == 0 {
		goto a
	}
	s = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	ax = Fn9298(m, b+52, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[295]))) = ax
	if ax == 0 {
		goto a
	}
	O = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[146])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[297])))
	eI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[298])))
	ay = Fn9298(m, b+48, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[299]))) = ay
	if ay == 0 {
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	eM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[301])))
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[298])))
	az = Fn9298(m, b+44, b+160, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[302]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[305])))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[298])))
	aA = Fn9298(m, b+40, b+160, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[306]))) = aA
	if aA == 0 {
		goto a
	}
	Q = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[308])))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[298])))
	aB = Fn9298(m, b+36, b+160, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[309]))) = aB
	if aB == 0 {
		goto a
	}
	v = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[312])))
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	aC = Fn9298(m, b+32, b+160, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[314]))) = aC
	if aC == 0 {
		goto a
	}
	I = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e7
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e8
	fU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(fU, int64(32))
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[317])))
	aE = Fn9298(m, b+28, b+160, e9, aD, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[318]))) = aE
	if aE == 0 {
		goto a
	}
	w = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fb
	fV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fc
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[321])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[322])))
	aG = Fn9298(m, b+24, b+160, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[323]))) = aG
	if aG == 0 {
		goto a
	}
	x = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fh
	fW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fW
	fi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fi
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[325])))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[326])))
	aI = Fn9298(m, b+20, b+160, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[327]))) = aI
	if aI == 0 {
		goto a
	}
	n = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	fX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fX
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fq
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[330])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	aK = Fn9298(m, b+16, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[332]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fv
	fY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fY
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	aN = Fn9298(m, b+12, b+160, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[340])))
	aP = Fn9298(m, b+8, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[341]))) = aP
	if aP == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[308])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[343])))
	aQ = Fn9298(m, b+4, b+160, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[344]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		S = 0
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	T = 0
	if aS == T {
		aV = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aV
	goto b
a:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		S = V
		goto b
	}
	U = -1
	aU = aT + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		S = U
		goto b
	}
	aV = U
	goto c
}
