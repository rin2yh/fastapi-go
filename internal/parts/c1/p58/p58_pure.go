//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p57"
	"unsafe"
)

func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fu = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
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
	dD = Fn2072(m, l3, l1+l2<<2, b+64, b+80, aH, ah, dC+5252)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 5252
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aI+84514, b+48)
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
	Fn1806(m, dA+5225, 481, dA+2056)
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
	Fn1806(m, dp+5225, c, dp+2056)
	a = m.M
	e = 0
	goto b
k:
	aP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	al = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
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
	d1 = m.G21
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
	h = Fn1802(m, E, aX, aY, aZ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 5252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 24961
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, T+94797, b+16)
	a = m.M
	goto c
am:
	aL = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 5252
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aj+84514, b)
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
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, aN, dQ)
	a = m.M
	if dR != 0 {
		goto ao
	}
	c = 484
	goto a
u:
	aO = Fn1813(m, ak)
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
	dX = m.G15
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, aR, dY)
	a = m.M
	if dZ == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aS = Fn1813(m, al)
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
	d2 = m.G12
	if h == d2 {
		goto x
	}
	d3 = m.G11
	if h == d3 {
		goto x
	}
	d4 = m.G5
	if h != d4 {
		goto at
	}
x:
	d5 = m.G12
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
	ba = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[6])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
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
	el = m.G21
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
	j = Fn1802(m, H, bs, bt, bu)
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
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		e = bd
		goto b
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	e = bf
	goto b
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto D
	}
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bi, ed)
	a = m.M
	if ee != 0 {
		goto aE
	}
	c = 487
	goto a
D:
	bj = Fn1813(m, ao)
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
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bm, ei)
	a = m.M
	if ej == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bn = Fn1813(m, ap)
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
	em = m.G12
	if j == em {
		goto G
	}
	en = m.G11
	if j == en {
		goto G
	}
	eo = m.G5
	if j != eo {
		goto aJ
	}
G:
	ep = m.G12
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
	bF = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[8])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[5])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[9])))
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
	eF = m.G21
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
	l = Fn1802(m, K, bX, bY, bZ)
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
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		e = bI
		goto b
	}
	bK = m.G12
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	e = bK
	goto b
aP:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto M
	}
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bN, ex)
	a = m.M
	if ey != 0 {
		goto aU
	}
	c = 490
	goto a
M:
	bO = Fn1813(m, as)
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
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bR, eC)
	a = m.M
	if eD == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bS = Fn1813(m, at)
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
	eG = m.G12
	if l == eG {
		goto P
	}
	eH = m.G11
	if l == eH {
		goto P
	}
	eI = m.G5
	if l != eI {
		goto aZ
	}
P:
	eJ = m.G12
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
	ca = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[10])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[5])))
	q = Fn1801(m, eP)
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
	cd = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		e = cd
		goto b
	}
	cf = m.G12
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	e = cf
	goto b
a5:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[11])))
	L = Fn1801(m, eR)
	a = m.M
	if L == 0 {
		Y = 493
		Z = q
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = m.G21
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
	n = Fn1802(m, N, ck, cl, 0)
	a = m.M
	Fn1763(m, ay)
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
	eU = m.G12
	if n == eU {
		goto U
	}
	eV = m.G11
	if n == eV {
		goto U
	}
	eW = m.G5
	if n != eW {
		goto bb
	}
U:
	eX = m.G12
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
	cu = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[12])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[5])))
	r = Fn1801(m, e3)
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
	cx = m.G12
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		e = cx
		goto b
	}
	cz = m.G12
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	e = cz
	goto b
bh:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[13])))
	O = Fn1801(m, e5)
	a = m.M
	if O == 0 {
		W = 496
		X = r
		goto E
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e7 = m.G21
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
	o = Fn1802(m, P, cE, cF, 0)
	a = m.M
	Fn1763(m, aB)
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
	e8 = m.G12
	if o == e8 {
		goto Z
	}
	e9 = m.G11
	if o == e9 {
		goto Z
	}
	fa = m.G5
	if o != fa {
		goto bn
	}
Z:
	fb = m.G12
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
	cO = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[14])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[5])))
	s = Fn1801(m, fh)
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
	cR = m.G12
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		e = cR
		goto b
	}
	cT = m.G12
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS + 1
	e = cT
	goto b
bt:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[15])))
	Q = Fn1801(m, fj)
	a = m.M
	if Q == 0 {
		U = 499
		V = s
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fl = m.G21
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
	p = Fn1802(m, R, cY, cZ, 0)
	a = m.M
	Fn1763(m, aE)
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
	fm = m.G12
	if p == fm {
		goto ae
	}
	fn = m.G11
	if p == fn {
		goto ae
	}
	fo = m.G5
	if p != fo {
		goto bz
	}
ae:
	fp = m.G12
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
	c8 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[16])))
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
	db = m.G12
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		e = db
		goto b
	}
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	e = dd
	goto b
}
func Fn3211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+64, ch+681536, int32(140))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74495
	ez = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bH = g + 7248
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
	bJ = g + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, g+94797, b)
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
	Fn3123(m, bN+72687, 616, bN+1898)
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
	Fn3123(m, cb+72687, 666, cb+1898)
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
	o = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[18])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[19])))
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
	f = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[20])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, ey, ew+45664)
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
	cj = Fn3180(m, l3, l1+l2<<2, b+64, b+208, l2, s, ci+74495)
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
	x = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[17])))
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
	dl = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a2 {
		goto aV
	}
	dm = m.G12
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2 + 1
aV:
	dn = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, i+94797, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[17])))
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
	et = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bE {
		goto b2
	}
	eu = m.G12
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE + 1
b2:
	ev = m.G12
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
	bH = g + 7675
	goto t
u:
	bI = 1
	goto v
w:
	bJ = g + 95378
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
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+64, ch+681536, int32(140))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74495
	ez = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bH = g + 7248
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
	bJ = g + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, g+94797, b)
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
	Fn3123(m, bN+73746, 704, bN+1898)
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
	Fn3123(m, cb+73746, 754, cb+1898)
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
	o = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[18])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[19])))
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
	f = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[20])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, ey, ew+45664)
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
	cj = Fn3180(m, l3, l1+l2<<2, b+64, b+208, l2, s, ci+74495)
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
	x = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[22])))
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
	dl = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a2 {
		goto aV
	}
	dm = m.G12
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2 + 1
aV:
	dn = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, i+94797, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[22])))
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
	et = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bE {
		goto b2
	}
	eu = m.G12
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE + 1
b2:
	ev = m.G12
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
	bH = g + 7675
	goto t
u:
	bI = 1
	goto v
w:
	bJ = g + 95378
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
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
	fq = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24961
	eu = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto av
	}
	bR = K + 7248
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	if l2 < 3 {
		goto ax
	}
	bS = 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, K+94797, b)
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
	Fn3629(m, d2+71553, 553, d2+4345)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 24961
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, an+94797, b+32)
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
	eB = m.G12
	if c == eB {
		goto P
	}
	eC = m.G11
	if c == eC {
		goto P
	}
	eD = m.G5
	if c != eD {
		goto aA
	}
P:
	eE = m.G12
	bV = base.B2i32(c == eE)
aB:
	if bV == 0 {
		goto aC
	}
	y = c
o:
	bY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[28])))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[29])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28])))
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[30])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[28])))
	aW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[31])))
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
	Fn3629(m, dq+71553, B, dq+4345)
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
	d6 = Fn3734(m, l3, l1+l2<<2, b+64, b+112, l2, ax, d5+74495)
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
	ef = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bs {
		goto aT
	}
	eg = m.G12
	*(*int32)(unsafe.Add(a, uint32(eg))) = bs + 1
aT:
	bt = m.G12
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
	es = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < bP {
		goto be
	}
	et = m.G12
	*(*int32)(unsafe.Add(a, uint32(et))) = bP + 1
be:
	bQ = m.G12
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
	bR = K + 7675
	goto aw
ax:
	bS = 3
	goto ay
C:
	dt = m.G1
	Fn3629(m, dt+71553, a5, dt+4345)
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
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, b0, eI)
	a = m.M
	if eJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	b1 = Fn3636(m, aU)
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
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b4, eN)
	a = m.M
	if eO == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	b5 = Fn3636(m, aV)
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
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, b8, eS)
	a = m.M
	if eT == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	b9 = Fn3636(m, aW)
	a = m.M
	if b9 == 0 {
		goto ac
	}
	h = b9
	goto S
aG:
	ca = 0
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[32])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[33])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[34])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[35])))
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
	e7 = m.G21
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
	i = Fn3627(m, Q, ci, cj)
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
	e9 = m.G21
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
	cw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[36])))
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
	m.Env.PyErr_SetString(m, fe, fc+45664)
	a = m.M
al:
	c6 = m.G1
	Fn3629(m, c6+71553, 635, c6+4345)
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
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[36])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[37])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[38])))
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
	s = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[39])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[40])))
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
func Fn3871(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, c, aK, K, aL, aM, aN, L, N, k, l, O, P, Q, R, S int32
	var T, t, aO, aP, aQ, aR, u, U, v, V, aS, w, aT, x, aU, W int32
	var y, X, Y, z, Z, aa, A, n, B, C, ab, aV, ac, ad, o, aW int32
	var p, aX, ae, af, ag, ah, D, E, aY, aZ, a0, ai, a1, aj, i, ak int32
	var al, am, an, a2, a3, ao, a4, d, a5, a6, a7, F, a8, a9, ba, bb int32
	var G, bc, bd, ap, be, bf, e, H, aq, ar, bg, bh, f, as, bi, bj int32
	var bk, at, bl, bm, bn, q, bo, bp, bq, br, g, bs, j, au, bt, bu int32
	var bv, av, aw, h, ax, bw, bx, by, ay, az, aA, aB, r, aC, aD, b int32
	var bz, aE, bA, bB, I, aF, s, bC, aG, aH, bD, bE, bF, bG, bH, bI int32
	var aI, J int32
	_, _ = aS, bs
	aJ = m.G0
	c = aJ - 256
	m.G0 = c
	aK = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	if K == 0 {
		goto i
	}
	if K != l0 {
		goto j
	}
	J = 0
e:
	m.G0 = c + 256
	return J
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
k:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41]))) = l0
	k = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42]))) = k
	l = 0
	if k == l {
		b = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
l:
	P = m.G1
	Q = m.Env.PyImport_AddModuleRef(m, P+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43]))) = Q
	if Q == 0 {
		b = l
		goto a
	}
	R = m.G1
	S = m.Env.PyImport_AddModuleRef(m, R+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44]))) = S
	if S == 0 {
		b = l
		goto a
	}
	T = 0
	t = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	aQ = m.Env.PyObject_SetAttrString(m, aO, t+76223, aP)
	a = m.M
	if aQ < T {
		b = T
		goto a
	}
	aR = m.G7
	u = *(*int32)(unsafe.Add(a, uint32(aR)))
	if u&-65536 == 51314688 {
		goto m
	}
	U = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(u) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(u)>>(uint(U)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 18889
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v + 49329
	V = c + 48
	aS = m.Env.PyOS_snprintf(m, V, int32(200), v+66380, c+U)
	a = m.M
	w = 0
	aT = m.Env.PyErr_WarnEx(m, w, V, int32(1))
	a = m.M
	if aT < w {
		b = w
		goto a
	}
m:
	x = 0
	aU = m.G1
	W = m.Env.PyTuple_New(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[45]))) = W
	if W == x {
		b = x
		goto a
	}
	y = 0
	X = m.G1
	Y = m.Env.PyBytes_FromStringAndSize(m, X+95378, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[46]))) = Y
	if Y == y {
		b = y
		goto a
	}
	z = 0
	Z = m.G1
	aa = m.Env.PyUnicode_FromStringAndSize(m, Z+95378, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47]))) = aa
	if aa == z {
		b = z
		goto a
	}
	A = 0
	n = A
	B = A
	C = A
n:
	ab = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ab+209424+n))))
	ac = aV & 63
	ad = 0
	o = m.Env.PyUnicode_DecodeUTF8(m, ab+209552+B, ac, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	if o == ad {
		p = o
		goto f
	}
	if uint32(C) < 6 {
		p = o
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = aW
f:
	if p != 0 {
		goto o
	}
	b = 0
a:
	bz = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[41])))
	if aE == 0 {
		goto p
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[42])))
	if b^1|base.B2i32(bB == 0) != 0 {
		s = aE
		goto q
	}
	I = m.G1
	Fn3876(m, I+18884, 1, I+2023)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	if aF == 0 {
		goto b
	}
	s = aF
q:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[41]))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	if bI != 0 {
		goto r
	}
	aI = -1
s:
	J = aI
	goto e
j:
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+89904)
	a = m.M
	J = -1
	goto e
t:
	ag = m.G1
	ah = m.Env.PyBytes_FromStringAndSize(m, ag+209552+ae, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[48]))) = ah
	D = 0
	if ah == D {
		b = D
		goto a
	}
	E = 92
u:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+845092+E)))
	a0 = m.Env.PyObject_Hash(m, aZ)
	a = m.M
	if a0 == -1 {
		b = D
		goto a
	}
	ai = E + 4
	if ai != 216 {
		E = ai
		goto u
	}
	a1 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	aj = 1
	i = m.Env.PyTuple_Pack(m, aj, c)
	a = m.M
	if i == 0 {
		goto v
	}
	ak = m.G1
	al = Fn3872(m, 0, ak+692080, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		ao = al
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[49])))
	ao = a3
w:
	if ao != 0 {
		goto y
	}
v:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 != 0 {
		b = aj
		goto a
	}
y:
	d = 1
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		b = d
		goto a
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[50])))
	if a7 == 0 {
		goto z
	}
	F = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	bb = m.Env.PyObject_SetAttr(m, a8, a9, ba)
	a = m.M
	if bb < 0 {
		b = d
		goto a
	}
z:
	G = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if G == 0 {
		b = d
		goto a
	}
	bc = m.G1
	bd = m.Env.PyDict_GetItemString(m, G, bc+18889)
	a = m.M
	if bd != 0 {
		goto A
	}
	ap = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	bf = m.Env.PyDict_SetItemString(m, G, ap+18889, be)
	a = m.M
	if bf < 0 {
		b = d
		goto a
	}
A:
	e = m.G1
	H = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = e + 845300
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = e + 845280
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = e + 845268
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	ar = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = ar
	if ar == 0 {
		b = d
		goto a
	}
	bg = Fn3873(m)
	a = m.M
	if bg < 0 {
		b = d
		goto a
	}
	bh = Fn3874(m)
	a = m.M
	if bh < 0 {
		b = d
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		b = d
		goto a
	}
	as = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	bj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	bk = m.Env.PyDict_SetItem(m, f, bi, bj)
	a = m.M
	if bk < 0 {
		goto c
	}
	at = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	bm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[64])))
	bn = m.Env.PyDict_SetItem(m, f, bl, bm)
	a = m.M
	if bn < 0 {
		goto c
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	g = Fn3875(m, bo, bp, bq, br)
	a = m.M
	if g == 0 {
		goto c
	}
	bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	if j == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	au = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[65])))
	bv = m.Env.PyDict_SetItem(m, bt, bu, g)
	a = m.M
	if bv < 0 {
		r = g
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b = d
		goto a
	}
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[42])))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[68])))
	by = m.Env.PyDict_SetItem(m, bw, bx, h)
	a = m.M
	if by < 0 {
		r = h
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
o:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX+845092+n+92))) = p
	ae = B + ac
	af = C + 1
	if af != 30 {
		n = n + 4
		B = ae
		C = af
		goto n
	}
	goto t
g:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		b = d
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		b = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = d
	goto a
c:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		b = d
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		b = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = d
	goto a
p:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD != 0 {
		goto b
	}
	bE = m.G1
	bF = m.G3
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.Env.PyErr_SetString(m, bG, bE+18884)
	a = m.M
	goto b
r:
	aI = 0
	goto s
}
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fx = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 95378
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, af+94797, b)
	a = m.M
d:
	ds = m.G1
	Fn4144(m, ds+64547, 187, ds+2989)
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
	aL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[71])))
	if aK == dH {
		goto ax
	}
	dJ = m.G32
	if aK != dJ {
		goto ay
	}
ax:
	dK = Fn4286(m, c, aL)
	a = m.M
	h = dK
az:
	if h != 0 {
		goto aA
	}
	d = 191
a:
	dn = m.G1
	Fn4144(m, dn+64547, d, dn+2989)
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
	aG = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[70])))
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
	dw = Fn4275(m, l3, l1+l2<<2, b+56, b+52, l2, aj, dv+64728)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 95378
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, ad+94797, b+32)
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
	Fn4144(m, dm+64547, k, dm+2989)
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
	fw = m.G11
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
	fv = m.G12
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
	aS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[72])))
	if aR == dQ {
		goto aG
	}
	dS = m.G32
	if aR != dS {
		goto aH
	}
aG:
	dT = Fn4286(m, c, aS)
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
	Fn4144(m, aN+64547, 188, aN+2989)
	a = m.M
	y = 0
	goto h
ay:
	dL = m.Env.PyObject_GetItem(m, c, aL)
	a = m.M
	h = dL
	goto az
aA:
	dM = m.G12
	if h == dM {
		goto G
	}
	dN = m.G11
	if h == dN {
		goto G
	}
	dO = m.G5
	if h != dO {
		goto aK
	}
G:
	dP = m.G12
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
	bz = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	if by == ek {
		goto aL
	}
	em = m.G32
	if by != em {
		goto aM
	}
aL:
	en = Fn4286(m, c, bz)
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
	dW = m.G12
	if z != dV {
		p = dW
		goto c
	}
	aV = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[74])))
	al = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[75])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[74])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[77])))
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
	ec = m.G21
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
	N = Fn4143(m, L, bb, bc)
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
	ee = m.G21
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
	l = Fn4143(m, O, bm, bn)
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
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, aX, d0)
	a = m.M
	if d1 != 0 {
		goto aY
	}
	d = 194
	goto a
O:
	aY = Fn4147(m, al)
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
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, a1, d5)
	a = m.M
	if d6 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a2 = Fn4147(m, am)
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
	ef = m.G12
	if l == ef {
		goto R
	}
	eg = m.G11
	if l == eg {
		goto R
	}
	eh = m.G5
	if l != eh {
		goto a4
	}
R:
	ei = m.G12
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
	ej = m.G12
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
	ep = m.G12
	if i == ep {
		goto T
	}
	eq = m.G11
	if i == eq {
		goto T
	}
	er = m.G5
	if i != er {
		goto a6
	}
T:
	es = m.G12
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
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[78])))
	if bE == et {
		goto a8
	}
	ev = m.G32
	if bE != ev {
		goto a9
	}
a8:
	ew = Fn4286(m, c, bF)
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
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[79])))
	if cl == eX {
		goto bc
	}
	eZ = m.G32
	if cl != eZ {
		goto bd
	}
bc:
	e0 = Fn4286(m, c, cm)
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
	ez = m.G12
	if C != ey {
		p = ez
		goto c
	}
	bI = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[74])))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[75])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[74])))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[73])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[80])))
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
	eP = m.G21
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
	S = Fn4143(m, R, bY, bZ)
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
	eR = m.G21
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
	n = Fn4143(m, T, b9, ca)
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
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bK, eD)
	a = m.M
	if eE != 0 {
		goto bp
	}
	d = 201
	goto a
ad:
	bL = Fn4147(m, ar)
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
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bO, eI)
	a = m.M
	if eJ == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	bP = Fn4147(m, as)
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
	eS = m.G12
	if n == eS {
		goto ag
	}
	eT = m.G11
	if n == eT {
		goto ag
	}
	eU = m.G5
	if n != eU {
		goto bv
	}
ag:
	eV = m.G12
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
	eW = m.G12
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
	e2 = m.G12
	if j == e2 {
		goto ai
	}
	e3 = m.G11
	if j == e3 {
		goto ai
	}
	e4 = m.G5
	if j != e4 {
		goto bx
	}
ai:
	e5 = m.G12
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
	cs = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[81])))
	if cr == e6 {
		goto bz
	}
	e8 = m.G32
	if cr != e8 {
		goto bA
	}
bz:
	e9 = Fn4286(m, c, cs)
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
	fc = m.G12
	if F != fb {
		p = fc
		goto c
	}
	cv = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[74])))
	ax = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[75])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[74])))
	ay = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[82])))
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
	fo = m.G21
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
	X = Fn4143(m, W, cH, cI)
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
	fq = m.G21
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
	o = Fn4143(m, Y, cS, cT)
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
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cx, fg)
	a = m.M
	if fh != 0 {
		goto bK
	}
	d = 208
	goto a
aq:
	cy = Fn4147(m, ax)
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
	fk = m.G15
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cB, fl)
	a = m.M
	if fm == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cC = Fn4147(m, ay)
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
	fr = m.G12
	if o == fr {
		goto at
	}
	fs = m.G11
	if o == fs {
		goto at
	}
	ft = m.G5
	if o != ft {
		goto bQ
	}
at:
	fu = m.G12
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
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, a0, dM, ad, a1, ax, a2, ay, a3, dN, dO, az, a4, aA, a5 int32
	var ae, dP, dQ, dR, dS, dT, a6, aB, aC, a7, dU, a8, a9, aD, L, N int32
	var dV, dW, dX, dY, ba, f, g, af, dZ, bb, d0, d1, d2, aE, bc, d3 int32
	var d4, bd, d5, be, bf, bg, bh, E, bi, bj, d6, d7, aF, aG, bk, bl int32
	var d8, ag, ah, V, aH, aI, bm, bn, aJ, h, bo, bp, aK, i, j, d9 int32
	var ea, eb, ec, ed, aL, bq, ee, br, aM, bs, ef, bt, bu, eg, aN, eh int32
	var aO, bv, ei, aP, ej, ek, aQ, bw, aR, bx, by, el, ai, bz, bA, bB int32
	var bC, bD, bE, k, em, en, bF, aS, bG, aT, bH, bI, bJ, bK, eo, bL int32
	var e, bM, bN, bO, n, bP, bQ, O, bR, bS, bT, bU, bV, ep, eq, er int32
	var es, t, et, eu, bW, bX, bY, ev, ew, bZ, b0, ex, aU, ey, W, b1 int32
	var b2, ez, eA, eB, b3, o, b4, b5, b6, b7, eC, eD, eE, eF, F, b8 int32
	var eG, eH, aj, aV, b9, ca, cb, cc, cd, ce, X, cf, eI, ak, cg, ch int32
	var ci, cj, ck, cl, al, cm, cn, l, co, cp, cq, cr, cs, eJ, eK, eL int32
	var eM, u, eN, eO, ct, cu, cv, cw, cx, cy, cz, eP, eQ, eR, eS, v int32
	var eT, eU, cA, cB, cC, cD, cE, cF, cG, eV, eW, eX, eY, d, w, cH int32
	var cI, cJ, cK, eZ, e0, e1, e2, c, cL, e3, am, e4, e5, e6, cM, e7 int32
	var cN, cO, e8, e9, fa, fb, cP, cQ, fc, cR, cS, fd, cT, fe, cU, ff int32
	var cV, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, aW, fq, cW, fr, cX int32
	var cY, cZ, fs, c0, c1, ft, fu, c2, fv, c3, c4, fw, fx, c5, fy, c6 int32
	var c7, c8, fz, fA, c9, da, fB, db, fC, dc, fD, dd, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, p, an, fO, de, fP, ao, aX, ap, df, q int32
	var dg, dh, di, fQ, dj, dk, P, Q, R, r, s, x, y, z, A, B int32
	var dl, dm, G, H, I, J, K, aq, dn, do, Y, Z, C, aa, D, ar int32
	var dp, dq, dr, ds, dt, du, dv, S, T, U, dw, dx, dy, dz, as, dA int32
	var dB, at, dC, dD, ab, au, fR, fS, fT, av, dE, dF, aw, dG, dH, dI int32
	var ac int32
	var fU int64
	var fV, fW, dJ, aY, fX, dK, aZ, fY float64
	_, _, _, _, _ = dR, d2, fo, fM, fT
	dL = m.G0
	b = dL - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	fU = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fU
	if l3 == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
		goto L
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto M
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 53509
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 24961
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ae+94797, b+48)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	dI = m.G1
	Fn4355(m, dI+53495, 103, dI+2115)
	a = m.M
	ac = 0
i:
	m.G0 = b + 144
	return ac
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au + 53509
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au + 24961
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, au+94797, b+80)
	a = m.M
	goto g
az:
	ab = L + 2
	goto e
aA:
	ab = L + 3
	goto e
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	dZ = m.G5
	if g != dZ {
		goto aB
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 18391
	d0 = m.G4
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, bb+95018, b)
	a = m.M
	aE = 0
	G = af
	H = aE
	I = aE
	J = 104
	K = aE
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aq == 0 {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = G
	Z = H
	C = I
	aa = J
	D = K
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if D == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	dv = m.G1
	Fn4355(m, dv+53495, aa, dv+2115)
	a = m.M
	S = Y
	T = 0
	U = Z
N:
	if S == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ac = T
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		ac = T
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		ac = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = T
	goto i
O:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aD = l2
		goto aC
	}
	aB = l2
	aC = b + 104 + l2<<2
	a7 = a6
aD:
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dU == 0 {
		ab = aB
		goto e
	}
	a8 = aB + 1
	a9 = a7 + -1
	if a9 != 0 {
		aB = a8
		aC = aC + 4
		a7 = a9
		goto aD
	}
	aD = a8
aC:
	if uint32(l2+1) < 3 {
		goto j
	}
	L = aD
	N = b + 104 + aD<<2
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if dV == 0 {
		ab = L
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dW != 0 {
		goto aF
	}
	ab = L + 1
	goto e
aw:
	dS = m.G1
	dT = Fn4402(m, l3, a1, b+112, b+104, l2, ad, dS+53509)
	a = m.M
	if dT < 0 {
		goto g
	}
	goto O
L:
	if l2 != 2 {
		goto ay
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto j
M:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	dN = m.G1
	dO = Fn4402(m, l3, a1, b+112, b+104, l2, ad, dN+53509)
	a = m.M
	if dO < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto O
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto M
aF:
	dX = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dX == 0 {
		goto az
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dY == 0 {
		goto aA
	}
	ba = L + 4
	if ba != 2 {
		L = ba
		N = N + 16
		goto aE
	}
	goto j
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = m.G9
	d4 = m.G1
	if bc == d3 {
		goto aK
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[85])))
	d5 = m.G32
	if bc != d5 {
		goto aL
	}
aK:
	be = m.Env.PyDict_Size(m, g)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto aM
	}
	V = g
	aH = be
	aI = 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V != 0 {
		h = V
		bo = aH
		bp = aI
		goto Q
	}
	bm = 104
	bn = 0
aN:
	aJ = 0
	Y = aJ
	Z = aJ
	C = aJ
	aa = bm
	D = bn
	goto k
Q:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	i = aK
	j = aK
l:
	if bp == 0 {
		goto aO
	}
	d9 = m.Env.PyDict_Size(m, h)
	a = m.M
	if bo == d9 {
		goto aP
	}
	ea = m.G1
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+42663)
	a = m.M
	ai = -1
y:
	bz = 0
	switch ai + 1 {
	case 0:
		x = i
		y = j
		z = bz
		A = 104
		B = bz
		goto f
	case 1:
		goto z
	default:
	}
R:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if i == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == bO {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	bR = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if O <= bR {
		goto aQ
	}
	r = O
	s = 106
a:
	x = e
	y = n
	z = r
	A = s
	B = 0
f:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		G = x
		H = y
		I = z
		J = A
		K = B
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		G = x
		H = y
		I = z
		J = A
		K = B
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	G = x
	H = y
	I = z
	J = A
	K = B
	goto r
S:
	h = E
	bo = 0
	bp = bh
	goto Q
aL:
	if bd == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bh = 0
	E = m.Env.PyObject_VectorcallMethod(m, bd, b+112, int32(-2147483647), bh)
	a = m.M
	if E != 0 {
		goto aS
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bm = 104
	bn = bi
	goto aN
aM:
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + bg
	V = g
	aH = be
	aI = bg
	goto P
m:
	V = ag
	aH = ah
	aI = 0
	goto P
aR:
	d8 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	ag = d8
	ah = 0
	goto m
aS:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = m.G31
	if bj == d6 {
		goto S
	}
	d7 = m.G30
	if bj == d7 {
		goto S
	}
	aF = m.Env.PyObject_GetIter(m, E)
	a = m.M
	aG = 0
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		ag = aF
		ah = aG
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		ag = aF
		ah = aG
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ag = aF
	ah = aG
	goto m
T:
	r = O
	s = 110
	goto a
aT:
	x = e
	y = n
	z = P
	A = Q
	B = R
	goto f
n:
	em = *(*int32)(unsafe.Add(a, uint32(k)+4))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+87)))
	if en&4 == 0 {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bF != 2 {
		goto aV
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG + 1
aW:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bH + 1
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto U
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	goto R
z:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		S = i
		T = bC
		U = j
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	S = i
	T = bE
	U = j
	goto N
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eg = m.G31
	if bu != eg {
		goto aY
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eh <= aN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN + 1
	aO = *(*int32)(unsafe.Add(a, uint32(h+16+aN<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bv < 1073741824 {
		aR = aO
		bx = bv
		goto W
	}
	k = aO
	goto n
aP:
	ed = m.Env.PyDict_Next(m, h, b+136, b+112, b+140)
	a = m.M
	if ed == 0 {
		ai = 0
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		br = aL
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+112))
	br = ee
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		bt = aM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bt = ef
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	ai = 1
	goto y
a1:
	by = m.Env.PyIter_Next(m, h)
	a = m.M
	if by != 0 {
		k = by
		goto n
	}
	el = Fn4424(m)
	a = m.M
	ai = el
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
	k = aR
	goto n
aY:
	ei = m.G30
	if bu != ei {
		goto a1
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ej <= aP {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP + 1
	ek = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ek+aP<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= bw {
		k = aQ
		goto n
	}
	aR = aQ
	bx = bw
	goto W
aU:
	eo = Fn4426(m, k, b+132, b+128)
	a = m.M
	if eo == 0 {
		goto R
	}
	bL = 0
	x = i
	y = j
	z = bL
	A = 104
	B = bL
	goto f
aV:
	bK = 0
	if bF < bK {
		goto a2
	}
	Fn4425(m, k)
	a = m.M
a2:
	x = i
	y = j
	z = bK
	A = 104
	B = 0
	goto f
aQ:
	if bR != 1 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(bS)+56))
	if bU == 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if bV == 0 {
		goto X
	}
	ep = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	t = ep
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	if t != 0 {
		goto a3
	}
	r = O
	s = 107
	goto a
c:
	goto aT
Z:
	i = e
	j = n
	goto l
C:
	l = 0
	co = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if l <= co {
		goto a4
	}
	r = l
	s = 112
	goto a
X:
	if bT == 0 {
		goto a5
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if eq != 0 {
		er = Fn4427(m, f, e)
		a = m.M
		t = er
		goto Y
	}
a5:
	es = Fn4428(m, f, e)
	a = m.M
	t = es
	goto Y
a3:
	et = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto aa
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	if eu&536870912 == bY {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+87)))
	if ew&32 == 0 {
		goto C
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[86])))
	aU = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[87])))
	ey = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aU, ey)
	a = m.M
	if W == bZ {
		goto a6
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		o = W
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b1 + 1
	o = W
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if b6 == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto ac
	}
	eC = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	F = eC
ad:
	b8 = 110
	if F == 0 {
		P = O
		Q = b8
		R = o
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eH = m.G21
	if eG == eH {
		goto a7
	}
	cd = 0
	ce = -2147483646
	X = o
	cf = b + 116
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	eI = Fn4382(m, X, cf, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eI
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto D
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto a9
	}
	r = 0
	s = b8
	goto a
a6:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto ba
	}
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, b2, eA)
	a = m.M
	if eB == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b3 = Fn4357(m, aU)
	a = m.M
	if b3 == 0 {
		goto T
	}
	o = b3
	goto ab
ac:
	if b5 == 0 {
		goto bb
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if eD != 0 {
		eE = Fn4427(m, f, e)
		a = m.M
		F = eE
		goto ad
	}
bb:
	eF = Fn4428(m, f, e)
	a = m.M
	F = eF
	goto ad
a7:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9 + 1
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca + 1
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	cd = aj
	ce = 3
	X = aV
	cf = b + 112
	goto a8
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto Z
a4:
	if co != 1 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if cr == 0 {
		goto ai
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto ai
	}
	eJ = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	u = eJ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	if u != 0 {
		goto be
	}
	r = l
	s = 113
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	di = 0
	fQ = m.Env.PyObject_SetItem(m, f, e, q)
	a = m.M
	if di <= fQ {
		goto bf
	}
	x = e
	y = n
	z = q
	A = w
	B = di
	goto f
al:
	if 1073741823 < aX {
		q = ap
		goto d
	}
	df = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		q = ap
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = ap
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	aX = ao
	ap = d
	goto al
E:
	de = 0
	fP = m.Env.PyObject_SetItem(m, f, e, n)
	a = m.M
	if de <= fP {
		i = e
		j = n
		goto l
	}
	r = de
	s = 118
	goto a
ai:
	if cq == 0 {
		goto bg
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if eK != 0 {
		eL = Fn4427(m, f, e)
		a = m.M
		u = eL
		goto aj
	}
bg:
	eM = Fn4428(m, f, e)
	a = m.M
	u = eM
	goto aj
be:
	eN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	if eO&33554432 == cv {
		goto E
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cy == 0 {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto an
	}
	eP = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	v = eP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	if v != 0 {
		goto bh
	}
	r = l
	s = 114
	goto a
an:
	if cx == 0 {
		goto bi
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if eQ != 0 {
		eR = Fn4427(m, g, e)
		a = m.M
		v = eR
		goto ao
	}
bi:
	eS = Fn4428(m, g, e)
	a = m.M
	v = eS
	goto ao
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+84))
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto ap
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cB
	if cB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	if eU&33554432 == cC {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	if cF == 0 {
		goto aq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG == 0 {
		goto aq
	}
	eV = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	d = eV
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	w = 116
	if d == 0 {
		r = l
		s = w
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	if cJ == 0 {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK == 0 {
		goto as
	}
	eZ = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	c = eZ
at:
	if c == 0 {
		r = l
		s = w
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = m.G33
	if cL != e3 {
		goto bj
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = m.G33
	if am != e4 {
		goto bk
	}
	fV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e5 = m.Env.PyFloat_FromDouble(m, base.F64_add(fV, fW))
	a = m.M
	p = e5
b:
	if p == 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	an = p
G:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = fO
	ap = an
	goto al
aq:
	if cE == 0 {
		goto bl
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if eW != 0 {
		eX = Fn4427(m, f, e)
		a = m.M
		d = eX
		goto ar
	}
bl:
	eY = Fn4428(m, f, e)
	a = m.M
	d = eY
	goto ar
as:
	if cI == 0 {
		goto bm
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if e0 != 0 {
		e1 = Fn4427(m, g, e)
		a = m.M
		c = e1
		goto at
	}
bm:
	e2 = Fn4428(m, g, e)
	a = m.M
	c = e2
	goto at
bj:
	fp = m.G34
	if cL != fp {
		goto bn
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G34
	if aW != fq {
		goto bo
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cW) {
		goto bp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = fr * (1 - cW&3)
	if cX != 0 {
		goto bq
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY < 1073741824 {
		c8 = cY
		goto au
	}
	an = c
	goto G
bk:
	e6 = m.G34
	if am != e6 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bs
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = e7 * (1 - cM&3)
	if cN != 0 {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if cO <= 1073741823 {
		goto bu
	}
	q = d
	goto d
br:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if fa&1 == 0 {
		goto H
	}
	fb = m.G33
	cP = *(*int32)(unsafe.Add(a, uint32(fb)+48))
	if cP == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		goto H
	}
	fc = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	p = fc
	goto b
I:
	fX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e9 = m.Env.PyFloat_FromDouble(m, base.F64_add(aY, fX))
	a = m.M
	p = e9
	goto b
bt:
	aY = base.F64_convert_i32_s(cN)
	goto I
bs:
	dJ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dJ, float64(-1)) != 0 {
		aY = dJ
		goto I
	}
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 != 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	aY = float64(-1)
	goto I
bu:
	ao = cO + 1
	goto F
H:
	cR = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if cR == 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS == 0 {
		goto o
	}
	fd = m.G38
	cT = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if fd != cT {
		p = cT
		goto b
	}
	fe = m.G38
	cU = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < cU {
		goto o
	}
	ff = m.G38
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = cV
	if cV != 0 {
		goto o
	}
	fg = m.G38
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fi
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	fm = m.G10
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+95158, b+16)
	a = m.M
	P = l
	Q = w
	R = c
	goto c
bn:
	fN = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	p = fN
	goto b
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	if c9 == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == 0 {
		goto p
	}
	fB = m.G38
	db = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if fB != db {
		p = db
		goto b
	}
	fC = m.G38
	dc = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < dc {
		goto p
	}
	fD = m.G38
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = dd
	if dd != 0 {
		goto p
	}
	fE = m.G38
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fG
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+95158, b+32)
	a = m.M
	P = l
	Q = w
	R = c
	goto c
K:
	fY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fA = m.Env.PyFloat_FromDouble(m, base.F64_add(aZ, fY))
	a = m.M
	p = fA
	goto b
bv:
	aZ = base.F64_convert_i32_s(c6)
	goto K
bw:
	dK = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dK, float64(-1)) != 0 {
		aZ = dK
		goto K
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	aZ = float64(-1)
	goto K
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
	an = c
	goto G
bo:
	fx = m.G33
	if aW != fx {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c5) {
		goto bw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = fy * (1 - c5&3)
	if c6 != 0 {
		goto bv
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c7 {
		an = c
		goto G
	}
	c8 = c7
	goto au
av:
	fv = m.G34
	c3 = *(*int32)(unsafe.Add(a, uint32(fv)+48))
	if c3 == 0 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 0 {
		goto J
	}
	fw = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	p = fw
	goto b
bp:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fu&1 == 0 {
		goto av
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c2 <= 1073741823 {
		goto bx
	}
	q = d
	goto d
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cZ) {
		goto av
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = fs * (1 - cZ&3)
	if c0 != 0 {
		goto by
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1 <= 1073741823 {
		goto bz
	}
	q = d
	goto d
by:
	ft = m.Env.PyLong_FromSsize_t(m, c0+cX)
	a = m.M
	p = ft
	goto b
bz:
	ao = c1 + 1
	goto F
bx:
	ao = c2 + 1
	goto F
bf:
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		i = e
		j = n
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		i = e
		j = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto Z
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, d1, b, f, d2, d3, aZ, d4, d5, d6, a0, d7, as, d8, O, a1 int32
	var a2, d9, ea, eb, a3, a4, x, ec, a5, ed, a6, ee, ef, y, a7, a8 int32
	var eg, eh, at, au, a9, ba, bb, bc, bd, H, P, be, av, C, bf, bg int32
	var bh, bi, ei, bj, aw, ej, bk, ek, el, bl, bm, bn, bo, I, bp, bq int32
	var em, en, Q, br, bs, bt, bu, bv, bw, eo, ah, bx, by, d, bz, ep int32
	var eq, bA, bB, ai, bC, er, bD, ax, bE, bF, R, es, et, eu, ev, bG int32
	var bH, bI, ew, ex, ey, aj, bJ, ay, bK, bL, bM, az, S, T, bN, bO int32
	var g, bP, bQ, ez, aA, t, D, eA, eB, bR, bS, bT, bU, bV, U, V int32
	var bW, eC, aB, eD, W, bX, bY, eE, eF, eG, bZ, aC, b0, b1, n, E int32
	var b2, eH, eI, eJ, eK, eL, eM, aD, aE, b3, b4, b5, b6, J, b7, X int32
	var b8, b9, eN, eO, ca, ak, cb, cc, cd, ce, cf, cg, ch, ci, Y, eP int32
	var eQ, eR, eS, cj, ck, eT, cl, cm, eU, eV, cn, aF, eW, co, eX, eY int32
	var o, aG, cp, cq, eZ, e0, Z, cr, aH, cs, ct, cu, cv, cw, cx, aI int32
	var cy, cz, e1, cA, aJ, e2, cB, e3, e4, i, e5, e6, e7, cC, cD, cE int32
	var e8, aK, z, cF, aa, p, e9, cG, cH, aL, fa, aM, cI, al, cJ, cK int32
	var K, cL, cM, fb, fc, am, cN, cO, cP, cQ, cR, cS, fd, cT, cU, cV int32
	var fe, aN, ff, ab, cW, cX, fg, fh, fi, cY, A, fj, cZ, fk, c0, fl int32
	var fm, e, c1, c2, fn, c3, aO, fo, c4, fp, fq, j, c5, fr, fs, c6 int32
	var c7, c8, ft, an, aP, c9, h, k, ac, fu, fv, fw, fx, fy, da, fz int32
	var fA, db, fB, fC, fD, fE, dc, ad, dd, de, df, dg, dh, di, dj, dk int32
	var dl, ao, dm, dn, aQ, do, dp, aR, dq, fF, B, fG, fH, aS, aT, dr int32
	var ds, dt, du, ae, L, dv, dw, aU, af, dx, dy, dz, dA, dB, dC, dD int32
	var dE, aV, dF, dG, dH, dI, fI, ap, dJ, dK, dL, dM, dN, dO, fJ, dP int32
	var dQ, fK, fL, fM, aW, aX, dR, l, q, r, s, dS, dT, u, v, w int32
	var dU, dV, F, G, aq, ar, dW, dX, c, fN, dY, ag, N, fO, dZ, d0 int32
	_, _, _ = ev, ey, fM
	aY = 0
	d1 = m.G0
	b = d1 - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	default:
		dZ = b
		d0 = aY
	}
ax:
	m.G0 = dZ + 80
	return d0
e:
	fO = *(*int32)(unsafe.Add(a, uint32(N)+76))
	dZ = N
	d0 = fO
	goto ax
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	N = ag
	goto e
a:
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fN == 0 {
		ag = b
		goto f
	}
	dY = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, dY+43567, c, dY+1187)
	a = m.M
	ag = b
	goto f
v:
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		c = aq
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		c = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	c = aq
	goto a
d:
	if G == 0 {
		c = F
		goto a
	}
	aq = F
	ar = G
	goto v
c:
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dU {
		F = v
		G = w
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dV
	if dV != 0 {
		F = v
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = v
	G = w
	goto d
b:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if q == 0 {
		F = r
		G = s
		goto d
	}
	u = q
	v = r
	w = s
	goto c
j:
	dR = 0
	l = aW
	q = dR
	r = aX
	s = dR
	goto b
x:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dO = 228
	fJ = Fn4656(m)
	a = m.M
	if fJ != 0 {
		F = dO
		G = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dL
	dP = m.G1
	if t != 0 {
		goto ay
	}
	dQ = 24961
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP + dQ
	fK = m.G24
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, dP+48057, b+32)
	a = m.M
	F = dO
	G = t
	goto d
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	N = b
	goto e
g:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		ag = b
		goto f
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = dI + 1
	ag = b
	goto f
z:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dq {
		B = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq + 1
	fF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = fF
aB:
	fG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fH = m.G21
	if fG == fH {
		goto aC
	}
	ae = B
	L = 0
	dv = b + 52
	dw = -2147483648
aD:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	af = Fn4463(m, ae, dv, dw, aU)
	a = m.M
	if L == aU {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	dz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	dB = 236
	if af == 0 {
		c = dB
		goto a
	}
	dC = Fn4647(m, l0, af, b+76)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if dC == 1 {
		goto aA
	}
	if dC != 0 {
		c = dB
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dF {
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dG
	if dG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto g
C:
	if i != 0 {
		goto aE
	}
	c = 233
	goto a
aF:
	e4 = m.Env.PyObject_GetAttr(m, aJ, cA)
	a = m.M
	i = e4
	goto C
aG:
	Fn4491(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	N = b
	goto e
D:
	e1 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[88])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cB == 0 {
		goto aF
	}
	e3 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, aJ, cA)
	a = m.M
	i = e3
	goto C
m:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = m.G31
	if bz == ep {
		goto aH
	}
	eq = m.G30
	if bz != eq {
		goto aI
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA != 2 {
		R = bA
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		bD = bB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = er
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bE <= 1073741823 {
		bL = bE
		bM = ai
		az = ax
		goto F
	}
	S = ai
	T = ax
G:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		U = S
		V = T
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO == 0 {
		bT = d
		bU = S
		bV = T
		goto H
	}
	U = S
	V = T
h:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	bW = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[89])))
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[90])))
	eD = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aB, eD)
	a = m.M
	if W == 0 {
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		n = W
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
	n = W
I:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto aL
	}
	aq = 229
	ar = n
	goto v
n:
	ec = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[91])))
	ed = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if a6 == 0 {
		goto aM
	}
	ee = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, x, a5)
	a = m.M
	y = ee
aN:
	if y != 0 {
		goto aO
	}
	u = x
	v = 227
	w = 0
	goto c
aw:
	if l2 != 0 {
		goto g
	}
	c = 236
	goto a
av:
	if l2 != 0 {
		goto z
	}
	c = 235
	goto a
au:
	if l2 != 0 {
		goto D
	}
	c = 232
	goto a
at:
	if l2 != 0 {
		goto aP
	}
	c = 228
	goto a
as:
	d3 = m.G5
	if l2 == d3 {
		goto aQ
	}
	aZ = 226
	if l2 == 0 {
		c = aZ
		goto a
	}
	d4 = m.G1
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+56311)
	a = m.M
	c = aZ
	goto a
aQ:
	a0 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[89])))
	as = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d7, as, d8)
	a = m.M
	if O == 0 {
		goto aR
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		x = O
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
	x = O
	goto n
aR:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto J
	}
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, a2, ea)
	a = m.M
	if eb != 0 {
		goto aS
	}
	c = 227
	goto a
J:
	a3 = Fn4473(m, as)
	a = m.M
	if a3 != 0 {
		x = a3
		goto n
	}
	c = 227
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		d = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 1
	d = l2
	goto m
aM:
	ef = m.Env.PyObject_GetAttr(m, x, a5)
	a = m.M
	y = ef
	goto aN
aO:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	eg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eh = m.G21
	if eg == eh {
		goto aT
	}
	bd = b + 52
	H = 0
	P = y
	be = -2147483648
aU:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	C = Fn4463(m, P, bd, be, av)
	a = m.M
	if H == av {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if C != 0 {
		goto aV
	}
	c = 227
	goto a
aT:
	at = *(*int32)(unsafe.Add(a, uint32(y)+8))
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a9 + 1
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ba {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ba + 1
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bd = b + 48
	H = au
	P = at
	be = 1
	goto aU
aV:
	ei = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[93])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bk == 0 {
		goto aY
	}
	ek = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, aw, bj, C)
	a = m.M
	bl = ek
aZ:
	bm = 0
	if bm <= bl {
		goto a0
	}
	l = C
	q = bm
	r = 227
	s = 0
	goto b
aY:
	el = m.Env.PyObject_SetAttr(m, aw, bj, C)
	a = m.M
	bl = el
	goto aZ
a0:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bp + 1
a1:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	Q = m.Env.PyObject_VectorcallMethod(m, en, b+48, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	bt = 228
	if Q == 0 {
		c = bt
		goto a
	}
	bu = Fn4647(m, l0, Q, b+76)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if bu == 1 {
		goto a2
	}
	if bu != 0 {
		c = bt
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = eo
	goto m
a2:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = b
	goto e
a3:
	aC = 228
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		u = g
		v = aC
		w = t
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		u = g
		v = aC
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = g
	v = aC
	w = t
	goto c
H:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	U = bU
	V = bV
	goto h
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ez)+112))
	t = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if t != 0 {
		goto a5
	}
	dL = 0
	goto x
R:
	aW = d
	aX = 228
	goto j
aI:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a4
	}
	goto R
F:
	*(*int32)(unsafe.Add(a, uint32(az))) = bL + 1
	S = bM
	T = az
	goto G
a6:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bJ + 1
a7:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= bK {
		S = aj
		T = ay
		goto G
	}
	bL = bK
	bM = aj
	az = ay
	goto F
E:
	if R < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	es = m.G1
	et = m.G24
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+94881, b)
	a = m.M
	goto R
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bF == 2 {
		goto a6
	}
	R = bF
	goto E
a8:
	bG = 0
	if R < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bH = m.G1
	if R == 1 {
		goto ba
	}
	bI = 24961
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	ew = m.G24
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, bH+48057, b+16)
	a = m.M
a9:
	l = d
	q = bG
	r = 228
	s = 0
	goto b
ba:
	bI = 95378
	goto bb
a5:
	D = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if D == 0 {
		dL = 1
		goto x
	}
	eA = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eB = Fn4653(m, eA, 2)
	a = m.M
	if eB < 0 {
		goto a3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		U = t
		V = D
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		U = t
		V = D
		goto h
	}
	bT = g
	bU = t
	bV = D
	goto H
aK:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto S
	}
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bY, eF)
	a = m.M
	if eG != 0 {
		goto bc
	}
	c = 229
	goto a
S:
	bZ = Fn4473(m, aB)
	a = m.M
	if bZ != 0 {
		n = bZ
		goto I
	}
	c = 229
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aL:
	b2 = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[95])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eK = m.Env.PyDict_SetItem(m, E, eI, eJ)
	a = m.M
	if !(b2 <= eK) {
		u = E
		v = 229
		w = n
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eM = m.G21
	if eL == eM {
		goto bd
	}
	J = b2
	b7 = -2147483645
	X = n
	b8 = b + 48 | 4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	b9 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	ca = 0
	ak = Fn4463(m, X, b8, b7, ca)
	a = m.M
	if J == ca {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if ak != 0 {
		goto bf
	}
	c = 229
	goto a
bd:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b4 + 1
bh:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	J = aE
	b7 = 4
	X = aD
	b8 = b + 48
	goto be
bf:
	ch = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = m.G12
	if Y == eP {
		goto X
	}
	eQ = m.G11
	if Y == eQ {
		goto X
	}
	eR = m.G5
	if Y != eR {
		goto bi
	}
X:
	eS = m.G12
	ck = base.B2i32(Y == eS)
bj:
	if ck == 0 {
		goto bk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		goto bl
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = cm + 1
bl:
	Fn4440(m, eT)
	a = m.M
	ag = b
	goto f
bi:
	cj = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if 0 <= cj {
		ck = cj
		goto bj
	}
	c = 230
	goto a
bk:
	eV = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[93])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if co == 0 {
		goto bm
	}
	eX = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aF, cn)
	a = m.M
	o = eX
bn:
	aG = 232
	if o == 0 {
		c = aG
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cp + 1
bo:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	Z = m.Env.PyObject_VectorcallMethod(m, e0, b+48, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto r
	}
	aH = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		ct = aH
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs
bp:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if Z == 0 {
		c = aG
		goto a
	}
	cv = Fn4647(m, l0, Z, b+76)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if cv == 1 {
		goto aG
	}
	if cv != 0 {
		c = aG
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto D
bm:
	eY = m.Env.PyObject_GetAttr(m, aF, cn)
	a = m.M
	o = eY
	goto bn
aE:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e6 = m.G30
	if e5 != e6 {
		goto aa
	}
	e7 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if e7 == 0 {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if cC <= 1073741823 {
		goto bq
	}
	p = i
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e9 < 1 {
		goto ab
	}
	cG = 0
	cH = cG
	aL = cG
br:
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(fa+aL)))
	cI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cI + 1
bs:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aM
	if al == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cL + 1
bt:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	am = m.Env.PyObject_VectorcallMethod(m, fc, b+48, int32(-2147483647), cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	if am != 0 {
		goto bu
	}
	cP = 0
	l = p
	q = cP
	r = 234
	s = cP
	goto b
ad:
	if 1073741823 < aK {
		goto ae
	}
	cF = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		p = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	if aa == 1073741823 {
		p = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa != 0 {
		p = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = z
	goto i
aa:
	cE = m.Env.PySequence_List(m, i)
	a = m.M
	if cE != 0 {
		goto bv
	}
	aW = i
	aX = 233
	goto j
bq:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	aK = cD
	z = i
	goto ad
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = e8
	z = cE
	goto ad
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	cV = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[89])))
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[92])))
	ff = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fe, aN, ff)
	a = m.M
	if ab == 0 {
		goto bw
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cW {
		A = ab
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW + 1
	A = ab
ag:
	fj = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[100])))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if c0 == 0 {
		goto bx
	}
	fl = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, A, cZ)
	a = m.M
	e = fl
by:
	if e != 0 {
		goto bz
	}
	aW = A
	aX = 235
	goto j
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	cS = cH + 1
	fd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cS < fd {
		cH = cS
		aL = aL + 4
		goto br
	}
	goto ab
bw:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ai
	}
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cX, fh)
	a = m.M
	if fi != 0 {
		goto bA
	}
	c = 235
	goto a
ai:
	cY = Fn4473(m, aN)
	a = m.M
	if cY != 0 {
		A = cY
		goto ag
	}
	c = 235
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bx:
	fm = m.Env.PyObject_GetAttr(m, A, cZ)
	a = m.M
	e = fm
	goto by
bz:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	fn = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[88])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if c4 == 0 {
		goto bB
	}
	fp = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, aO, c3)
	a = m.M
	j = fp
bC:
	c5 = 235
	if j != 0 {
		goto bD
	}
	u = e
	v = c5
	w = 0
	goto c
bB:
	fq = m.Env.PyObject_GetAttr(m, aO, c3)
	a = m.M
	j = fq
	goto bC
bD:
	fr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fs = m.G31
	if fr != fs {
		goto bE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c6 <= 1073741823 {
		goto bF
	}
	h = j
t:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		u = e
		v = c5
		w = h
		goto c
	}
	ac = 235
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[101])))
	fw = m.G12
	fx = m.Env.PyDict_SetItem(m, k, fv, fw)
	a = m.M
	if fx < 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fy)+64))
	if da == 0 {
		goto bG
	}
	fz = m.G1
	fA = m.Env.Py_EnterRecursiveCall(m, fz+12646)
	a = m.M
	if fA != 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, e, h, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		ad = db
		goto ak
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB != 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	fC = m.G1
	fD = m.G14
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+45831)
	a = m.M
	l = k
	q = e
	r = ac
	s = h
	goto b
al:
	if 1073741823 < aP {
		h = an
		goto t
	}
	c9 = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		h = an
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = an
	goto t
bE:
	c8 = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if c8 != 0 {
		goto bH
	}
	l = j
	q = e
	r = 235
	s = 0
	goto b
bF:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	an = j
	aP = c7
	goto al
bH:
	ft = *(*int32)(unsafe.Add(a, uint32(j)))
	an = c8
	aP = ft
	goto al
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dj = Fn4647(m, l0, ad, b+76)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	if dj == 1 {
		goto bI
	}
	if dj == 0 {
		goto bJ
	}
	c = 235
	goto a
bG:
	dc = m.Env.PyObject_Call(m, e, h, k)
	a = m.M
	if dc == 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	ad = dc
	goto ak
bJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	do = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < do {
		goto aq
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dp
	if dp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto z
bI:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	N = b
	goto e
aC:
	aS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dr {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dr + 1
bK:
	ds = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ds {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ds + 1
bL:
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	ae = aS
	L = aT
	dv = b + 48
	dw = 1
	goto aD
ay:
	dQ = 95378
	goto az
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, b, aC, ei, ai, bb, aD, bc, aE, bd, aF, be, aG, bf, ej, ek int32
	var aH, bg, aI, bh, aJ, bi, aK, bj, aj, el, em, en, eo, ep, bk, bl int32
	var aL, bm, aM, eq, bn, bo, aN, B, C, er, es, et, eu, bp, bq, d int32
	var br, ak, al, e, bs, ev, ew, x, bt, bu, ex, bv, ey, bw, ez, eA int32
	var y, bx, by, bz, bA, bB, bC, bD, bE, bF, eB, eC, h, eD, bG, aO int32
	var am, eE, eF, eG, bH, D, eH, eI, P, bI, bJ, eJ, eK, aP, aQ, bK int32
	var bL, bM, bN, aR, bO, bP, Q, R, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, eL, aS, eM, S, b0, b1, eN, eO, eP, b2, l, eQ, eR, aT int32
	var aU, b3, b4, b5, b6, b7, T, E, b8, i, b9, ca, cb, cc, eS, eT int32
	var eU, eV, cd, ce, cf, cg, ch, eW, eX, j, eY, ci, an, eZ, e0, e1 int32
	var cj, F, e2, e3, U, ck, cl, cm, e4, e5, aV, aW, cn, co, cp, cq int32
	var cr, cs, aX, V, W, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, e6 int32
	var aY, e7, X, cD, cE, e8, e9, fa, cF, n, fb, fc, aZ, a0, cG, cH int32
	var cI, cJ, cK, Y, G, cL, k, cM, cN, cO, cP, fd, fe, ff, fg, cQ int32
	var cR, cS, cT, cU, a1, fh, fi, f, fj, cV, ao, fk, fl, fm, cW, g int32
	var fn, ap, fo, fp, fq, cX, o, fr, a2, aq, fs, ft, fu, cY, p, cZ int32
	var fv, c0, c1, c2, fw, fx, fy, a3, a4, a5, a6, c3, Z, c4, c5, c6 int32
	var c7, c8, c9, fz, fA, a7, a8, da, db, dc, dd, a9, de, df, aa, ab int32
	var dg, dh, di, dj, dk, dl, dm, dn, fB, do, fC, dp, fD, fE, dq, fF int32
	var dr, fG, ds, fH, fI, dt, fJ, du, fK, dv, fL, fM, dw, dx, dy, dz int32
	var ba, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, H, I, J, K int32
	var L, N, dL, dM, z, ac, ad, ae, af, dN, dO, dP, q, r, s, t int32
	var A, dQ, dR, dS, dT, u, v, w, dU, dV, dW, dX, ar, as, c, dY int32
	var O, at, dZ, d0, au, d1, d2, av, d3, d4, aw, d5, d6, ag, ax, fN int32
	var fO, fP, ay, d7, d8, az, d9, ea, aA, eb, ec, aB, ed, ee, ef, ah int32
	var eg, fQ, fR int64
	_, _ = en, fP
	eh = m.G0
	b = eh - 128
	m.G0 = b
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	aC = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	fQ = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fR
	if l3 == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto w
	}
	bb = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 11569
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 24961
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aj+94797, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	ef = m.G1
	Fn6578(m, ef+11380, 354, ef+2443)
	a = m.M
	ah = 0
e:
	m.G0 = b + 128
	return ah
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d7 {
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8
	if d8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 11569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 24961
	fN = m.G10
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ax+94797, b+32)
	a = m.M
	goto c
ao:
	ag = C + 2
	goto b
ap:
	ag = C + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	x = m.Env.PyObject_VectorcallMethod(m, ew, b+96, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if x != 0 {
		goto ar
	}
	c = 355
a:
	dY = m.G1
	Fn6578(m, dY+11380, c, dY+2443)
	a = m.M
	O = 0
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dZ {
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d0
	if d0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d1 {
		goto m
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d2
	if d2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto n
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		ah = O
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d5 {
		ah = O
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6
	if d6 != 0 {
		ah = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ah = O
	goto e
C:
	bk = 0
	bl = (bk - l2) & 3
	if bl == bk {
		aN = l2
		goto as
	}
	aL = b + 64 + l2<<2
	bm = bl
	aM = l2
at:
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eq == 0 {
		ag = aM
		goto b
	}
	bn = aM + 1
	bo = bm + -1
	if bo != 0 {
		aL = aL + 4
		bm = bo
		aM = bn
		goto at
	}
	aN = bn
as:
	if uint32(l2+-1) < 3 {
		goto f
	}
	B = b + 64 + aN<<2
	C = aN
au:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if er == 0 {
		ag = C
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if es != 0 {
		goto av
	}
	ag = C + 1
	goto b
al:
	eo = m.G1
	ep = Fn6669(m, l3, bb, b+96, b+64, l2, ai, eo+11569)
	a = m.M
	if ep < 0 {
		goto c
	}
	goto C
w:
	if l2 != 4 {
		goto an
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bh + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto f
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	ej = m.G1
	ek = Fn6669(m, l3, bb, b+96, b+64, l2, ai, ej+11569)
	a = m.M
	if ek < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto C
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	goto y
am:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto z
av:
	et = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if et == 0 {
		goto ao
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eu == 0 {
		goto ap
	}
	bp = 4
	bq = C + bp
	if bq != bp {
		B = B + 16
		C = bq
		goto au
	}
	goto f
ar:
	ex = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[106])))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bw == 0 {
		goto aE
	}
	ez = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	y = ez
aF:
	bx = 355
	by = 0
	if y != 0 {
		goto aG
	}
	bz = 0
	dG = bz
	dH = x
	dI = bx
	dJ = by
	dK = bz
aH:
	H = 0
	I = dG
	J = dH
	K = dI
	L = dJ
	N = dK
o:
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		z = H
		ac = I
		ad = K
		ae = L
		af = N
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		z = H
		ac = I
		ad = K
		ae = L
		af = N
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = H
	ac = I
	ad = K
	ae = L
	af = N
p:
	if z == 0 {
		goto q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto q
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	dP = 0
	if af == dP {
		u = ac
		v = ad
		w = ae
		goto g
	}
	q = dP
	r = ac
	s = ad
	t = ae
	A = af
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if q == 0 {
		u = r
		v = s
		w = t
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		u = r
		v = s
		w = t
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		u = r
		v = s
		w = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	u = r
	v = s
	w = t
g:
	if u == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dU {
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dV
	if dV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if w == 0 {
		c = v
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		c = v
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		c = v
		goto a
	}
	ar = v
	as = w
s:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	c = ar
	goto a
aE:
	eA = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	y = eA
	goto aF
aG:
	bA = m.Env.PySequence_Contains(m, y, x)
	a = m.M
	if !(0 <= bA) {
		bB = 0
		H = y
		I = bB
		J = x
		K = bx
		L = by
		N = bB
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bA != 1 {
		goto aI
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[107])))
	h = Fn6568(m, eC)
	a = m.M
	if h != 0 {
		goto aJ
	}
	c = 356
	goto a
G:
	dF = 0
	q = dF
	r = aO
	s = bG
	t = dF
	A = h
	goto h
aI:
	bZ = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[108])))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[109])))
	eM = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aS, eM)
	a = m.M
	if S == 0 {
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		l = S
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	l = S
H:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eR = m.G21
	if eQ == eR {
		goto aL
	}
	b7 = b + 100
	T = l
	E = 0
	b8 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	i = Fn6570(m, T, b7, b8)
	a = m.M
	if E == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto I
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if i != 0 {
		goto aN
	}
	c = 357
	goto a
aJ:
	eD = m.G1
	bG = 356
	aO = 0
	am = m.Env.PyObject_Repr(m, d)
	a = m.M
	if am == aO {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[110])))
	eF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eG = m.G20
	if eF == eG {
		D = am
		goto aO
	}
	bH = Fn6687(m, am, eE)
	a = m.M
	if bH == 0 {
		goto G
	}
	D = bH
aO:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[111])))
	P = m.Env.PyUnicode_Concat(m, eI, D)
	a = m.M
	if P == 0 {
		q = D
		r = aO
		s = bG
		t = 0
		A = h
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eK = m.G21
	if eJ == eK {
		goto aP
	}
	aR = 0
	bO = -2147483647
	bP = b + 100
	Q = h
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	R = Fn6570(m, Q, bP, bO)
	a = m.M
	Fn6552(m, aR)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	bU = 356
	if R == 0 {
		c = bU
		goto a
	}
	bV = 0
	Fn6609(m, R, bV, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		c = bU
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	bY = 356
	if bX != 0 {
		c = bY
		goto a
	}
	ar = bY
	as = R
	goto s
aP:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bK + 1
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL + 1
aS:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	aR = aQ
	bO = 2
	bP = b + 96
	Q = aP
	goto aQ
aK:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto N
	}
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, b1, eO)
	a = m.M
	if eP != 0 {
		goto aT
	}
	c = 357
	goto a
N:
	b2 = Fn6571(m, aS)
	a = m.M
	if b2 != 0 {
		l = b2
		goto H
	}
	c = 357
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b3 + 1
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b4 + 1
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	b7 = b + 96
	T = aT
	E = aU
	b8 = 2
	goto aM
aN:
	eS = m.G12
	if i == eS {
		goto P
	}
	eT = m.G11
	if i == eT {
		goto P
	}
	eU = m.G5
	if i != eU {
		goto aW
	}
P:
	eV = m.G12
	cf = base.B2i32(i == eV)
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if cf != 0 {
		goto aY
	}
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[107])))
	j = Fn6568(m, eX)
	a = m.M
	if j != 0 {
		goto aZ
	}
	c = 358
	goto a
R:
	dE = 0
	z = dB
	ac = dE
	ad = dC
	ae = dE
	af = dD
	goto p
aW:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cd <= ce {
		cf = ce
		goto aX
	}
	dB = i
	dC = 357
	dD = cd
	goto R
S:
	dA = 0
	q = ci
	r = dA
	s = 358
	t = dA
	A = j
	goto h
aY:
	cC = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[108])))
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[112])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aY, e7)
	a = m.M
	if X == 0 {
		goto a0
	}
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cD {
		n = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cD + 1
	n = X
T:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fc = m.G21
	if fb == fc {
		goto a1
	}
	cK = b + 96 | 4
	Y = n
	G = 0
	cL = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	k = Fn6570(m, Y, cK, cL)
	a = m.M
	if G == 0 {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cO {
		goto U
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	if k != 0 {
		goto a3
	}
	c = 359
	goto a
aZ:
	eY = m.G1
	ci = 0
	an = m.Env.PyObject_Repr(m, d)
	a = m.M
	if an == ci {
		goto S
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[110])))
	e0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e1 = m.G20
	if e0 == e1 {
		F = an
		goto a4
	}
	cj = Fn6687(m, an, eZ)
	a = m.M
	if cj == 0 {
		goto S
	}
	F = cj
a4:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[113])))
	U = m.Env.PyUnicode_Concat(m, e3, F)
	a = m.M
	if U == 0 {
		ck = 0
		dG = ck
		dH = F
		dI = 358
		dJ = ck
		dK = j
		goto aH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto V
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G21
	if e4 == e5 {
		goto a5
	}
	cr = -2147483647
	cs = b + 100
	aX = 0
	V = j
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	W = Fn6570(m, V, cs, cr)
	a = m.M
	Fn6552(m, aX)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	cx = 358
	if W == 0 {
		c = cx
		goto a
	}
	cy = 0
	Fn6609(m, W, cy, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		c = cx
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	cB = 358
	if cA == 0 {
		ar = cB
		as = W
		goto s
	}
	c = cB
	goto a
a5:
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cn + 1
a7:
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = co + 1
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	cr = 2
	cs = b + 96
	aX = aW
	V = aV
	goto a6
a0:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto Z
	}
	e8 = m.G15
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cE, e9)
	a = m.M
	if fa != 0 {
		goto a9
	}
	c = 359
	goto a
Z:
	cF = Fn6571(m, aY)
	a = m.M
	if cF != 0 {
		n = cF
		goto T
	}
	c = 359
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a1:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cG + 1
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cH + 1
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	cK = b + 96
	Y = aZ
	G = a0
	cL = 4
	goto a2
a3:
	fd = m.G12
	if k == fd {
		goto ab
	}
	fe = m.G11
	if k == fe {
		goto ab
	}
	ff = m.G5
	if k != ff {
		goto bc
	}
ab:
	fg = m.G12
	cS = base.B2i32(k == fg)
bd:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	if cS == 0 {
		goto be
	}
	a1 = 360
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[107])))
	f = Fn6568(m, fi)
	a = m.M
	if f == 0 {
		c = a1
		goto a
	}
	fj = m.G1
	cV = 0
	ao = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ao == cV {
		goto ad
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[110])))
	fl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fm = m.G20
	if fl == fm {
		g = ao
		goto bf
	}
	cW = Fn6687(m, ao, fk)
	a = m.M
	if cW == 0 {
		goto ad
	}
	g = cW
bf:
	fn = m.G1
	ap = m.Env.PyObject_Repr(m, al)
	a = m.M
	if ap == 0 {
		ba = g
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[110])))
	fp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fq = m.G20
	if fp == fq {
		o = ap
		goto bg
	}
	cX = Fn6687(m, ap, fo)
	a = m.M
	if cX == 0 {
		ba = g
		goto v
	}
	o = cX
bg:
	fr = m.G1
	a2 = 0
	aq = m.Env.PyObject_Repr(m, ak)
	a = m.M
	if aq == a2 {
		goto ae
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[110])))
	ft = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fu = m.G20
	if ft == fu {
		p = aq
		goto bh
	}
	cY = Fn6687(m, aq, fs)
	a = m.M
	if cY == 0 {
		goto ae
	}
	p = cY
bh:
	cZ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	fw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = 25
	a4 = 31
	a5 = 2
	a6 = 7
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Z = Fn6688(m, b+96, 6, fw+fx+fy+48, c2<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c2)>>(uint(a5)%32))&a6|(c1<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c1)>>(uint(a5)%32))&a6)|(c3<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c3)>>(uint(a5)%32))&a6))
	a = m.M
	if Z != 0 {
		goto bi
	}
	H = a2
	I = g
	J = o
	K = 361
	L = p
	N = f
	goto o
bc:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bd
	}
	dB = k
	dC = 359
	dD = cQ
	goto R
v:
	q = cV
	r = ba
	s = 361
	t = 0
	A = f
	goto h
ad:
	ba = 0
	goto v
ae:
	H = a2
	I = g
	J = o
	K = 361
	L = 0
	N = f
	goto o
be:
	fB = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[116])))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if dp == 0 {
		goto bj
	}
	fD = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, e, do, d)
	a = m.M
	dq = fD
bk:
	if 0 <= dq {
		goto bl
	}
	c = 364
	goto a
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto ag
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ah
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fA = m.G21
	if fz == fA {
		goto bm
	}
	a9 = 0
	de = -2147483647
	df = b + 92
	aa = f
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ab = Fn6570(m, aa, df, de)
	a = m.M
	Fn6552(m, a9)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	if ab == 0 {
		c = a1
		goto a
	}
	dk = 0
	Fn6609(m, ab, dk, dk)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		c = a1
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	dn = 360
	if dm != 0 {
		c = dn
		goto a
	}
	ar = dn
	as = ab
	goto s
bm:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = da + 1
bo:
	db = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < db {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = db + 1
bp:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	a9 = a8
	de = 2
	df = b + 88
	aa = a7
	goto bn
bj:
	fE = m.Env.PyObject_SetAttr(m, e, do, d)
	a = m.M
	dq = fE
	goto bk
bl:
	fF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[117])))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if ds == 0 {
		goto bq
	}
	fH = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, e, dr, al)
	a = m.M
	dt = fH
br:
	if 0 <= dt {
		goto bs
	}
	c = 365
	goto a
bq:
	fI = m.Env.PyObject_SetAttr(m, e, dr, al)
	a = m.M
	dt = fI
	goto br
bs:
	fJ = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[118])))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fK)+76))
	if dv == 0 {
		goto bt
	}
	fL = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, du, ak)
	a = m.M
	dw = fL
bu:
	if 0 <= dw {
		goto bv
	}
	c = 366
	goto a
bt:
	fM = m.Env.PyObject_SetAttr(m, e, du, ak)
	a = m.M
	dw = fM
	goto bu
bv:
	dx = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < dy {
		O = dx
		goto B
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = dy + 1
	O = dz
	goto B
}
func Fn7525(m *base.Module, l0 int32) int32 {
	a := m.M
	var da, f, db, aO, dc, dd, de, aP, aQ, R, ab, aR, aS, aT, aU, aV int32
	var aW, ac, df, dg, dh, di, ad, aX, ae, aY, dj, aZ, af, dk, a0, dl int32
	var a1, a2, a3, a4, a5, a6, a7, ag, i, E, a8, a9, ah, dm, dn, y int32
	var S, t, do, dp, ba, bb, dq, bc, bd, ai, F, dr, ds, aj, T, ak int32
	var al, U, V, am, W, an, ao, dt, du, be, bf, X, dv, Y, bg, bh int32
	var dw, bi, bj, dx, n, bk, dy, bl, dz, bm, dA, bn, dB, bo, dC, bp int32
	var dD, bq, dE, br, bs, bt, ap, dF, dG, dH, bu, dI, dJ, bv, G, bw int32
	var bx, by, bz, dK, dL, bA, dM, dN, dO, dP, aq, dQ, dR, dS, dT, ar int32
	var dU, dV, bB, dW, dX, dY, dZ, d0, d1, d2, o, d3, d4, d5, z, bC int32
	var bD, d6, d7, d8, bE, bF, d9, ea, A, bG, bH, eb, ec, ed, bI, bJ int32
	var as, ee, ef, eg, b, eh, ei, bK, bL, bM, ej, ek, bN, bO, Z, at int32
	var H, el, em, en, eo, j, ep, eq, er, bP, es, et, bQ, eu, ev, ew int32
	var ex, ey, bR, ez, eA, bS, bT, bU, bV, au, I, eB, eC, eD, eE, p int32
	var eF, eG, eH, eI, bW, eJ, eK, bX, bY, bZ, av, aw, J, eL, eM, eN int32
	var eO, B, eP, b0, eQ, eR, u, b1, b2, eS, eT, eU, b3, eV, eW, b4 int32
	var b5, b6, ax, ay, K, eX, eY, eZ, e0, C, e1, b7, e2, e3, v, b8 int32
	var b9, e4, e5, e6, ca, e7, e8, cb, cc, cd, az, aA, L, e9, fa, fb int32
	var fc, D, fd, ce, fe, ff, w, cf, cg, fg, fh, fi, ch, fj, fk, ci int32
	var cj, ck, cl, aB, N, fl, fm, fn, fo, q, fp, fq, fr, fs, cm, ft int32
	var fu, cn, co, cp, cq, aC, O, fv, fw, fx, fy, r, fz, fA, fB, fC int32
	var cr, fD, fE, cs, ct, cu, aD, aE, P, fF, fG, fH, fI, k, fJ, fK int32
	var fL, aF, fM, cv, fN, fO, fP, fQ, fR, fS, cw, fT, fU, cx, cy, cz int32
	var cA, aG, Q, fV, fW, fX, fY, s, fZ, f0, f1, f2, cB, f3, f4, cC int32
	var cD, cE, cF, cG, f5, f6, x, f7, cH, f8, f9, ga, cI, cJ, cK, cL int32
	var l, cM, aH, cN, gb, gc, gd, cO, cP, ge, gf, gg, cQ, cR, gh, gi int32
	var gj, cS, cT, c, e, d, cU, cV, cW, cX, cY, aI, aJ, cZ, c0, gk int32
	var gl, gm, aK, aL, c1, c2, c3, c4, g, h, gn, c5, gp, gq, aM, c6 int32
	var aa, gr, c7, c8, gs, gt, gu, gv, gw, gx, c9, aN int32
	_, _, _, _, _, _, _, _, _, _, _ = dj, ep, eF, eP, e1, fd, fp, fz, fJ, fZ, f7
	da = m.G0
	f = da - 256
	m.G0 = f
	db = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[119])))
	if aO == 0 {
		goto D
	}
	if aO != l0 {
		goto E
	}
	aN = 0
g:
	m.G0 = f + 256
	return aN
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP + 1
F:
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[119]))) = l0
	R = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120]))) = R
	ab = 0
	if R != 0 {
		goto G
	}
	g = ab
	h = 1
b:
	gn = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[119])))
	if c5 == 0 {
		goto H
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[120])))
	if g^1|base.B2i32(gq == 0) != 0 {
		aa = c5
		goto I
	}
	aM = m.G1
	Fn7540(m, aM+6425, h, aM+1033)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[119])))
	if c6 == 0 {
		goto d
	}
	aa = c6
I:
	gr = m.G1
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[119]))) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c7 {
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8
	if c8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
d:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[119])))
	if gx != 0 {
		goto J
	}
	c9 = -1
K:
	aN = c9
	goto g
E:
	dc = m.G1
	dd = m.G6
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetString(m, de, dc+87430)
	a = m.M
	aN = -1
	goto g
G:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
L:
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121]))) = aT
	if aT == 0 {
		g = ab
		h = 1
		goto b
	}
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[122]))) = aV
	if aV == 0 {
		g = ab
		h = 1
		goto b
	}
	aW = 0
	ac = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119])))
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[121])))
	dh = m.Env.PyObject_SetAttrString(m, df, ac+76223, dg)
	a = m.M
	if !(aW <= dh) {
		g = aW
		h = 1
		goto b
	}
	di = m.G7
	ad = *(*int32)(unsafe.Add(a, uint32(di)))
	if ad&-65536 == 51314688 {
		goto M
	}
	aX = 16
	*(*int32)(unsafe.Add(a, uint32(f+32))) = int32(uint32(ad) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = int32(uint32(ad)>>(uint(aX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 64424509443
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae + 6430
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ae + 49329
	aY = f + 48
	dj = m.Env.PyOS_snprintf(m, aY, int32(200), ae+66380, f+aX)
	a = m.M
	aZ = 1
	af = 0
	dk = m.Env.PyErr_WarnEx(m, af, aY, aZ)
	a = m.M
	if dk < af {
		g = af
		h = aZ
		goto b
	}
M:
	a0 = 0
	dl = m.G1
	a1 = m.Env.PyTuple_New(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[123]))) = a1
	if a1 == 0 {
		g = a0
		h = 1
		goto b
	}
	a2 = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+95378, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[124]))) = a4
	if a4 == 0 {
		g = a2
		h = 1
		goto b
	}
	a5 = 0
	a6 = m.G1
	a7 = m.Env.PyUnicode_FromStringAndSize(m, a6+95378, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[125]))) = a7
	if a7 == 0 {
		g = a5
		h = 1
		goto b
	}
	ag = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ag, int32(2428))
	a = m.M
	if i == ag {
		g = ag
		h = 1
		goto b
	}
	E = i + 16
	a8 = 0
	a9 = a8
	ah = a8
N:
	dm = m.G1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+404768+ah))))
	y = a9
	S = dn | 65280
	t = ah + 1
O:
	if S&1 == 0 {
		goto P
	}
	do = m.G1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+404768+t))))
	*(*uint8)(unsafe.Add(a, uint32(E+y))) = uint8(dp)
	ba = 1
	U = y + ba
	V = t + ba
Q:
	if 2428 <= uint32(U) {
		goto R
	}
	if S&512 == 0 {
		a9 = U
		ah = V
		goto N
	}
	y = U
	S = int32(uint32(S) >> 1)
	t = V
	goto O
R:
	if V != 1215 {
		goto S
	}
	am = 0
	W = am
	an = am
	ao = am
T:
	dt = m.G1
	du = int32(*(*uint16)(unsafe.Add(a, uint32(dt+404496+W))))
	be = du & 1023
	bf = 0
	X = m.Env.PyUnicode_DecodeUTF8(m, E+an, be, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = X
	if X == bf {
		Y = X
		goto h
	}
	if uint32(ao) < 11 {
		Y = X
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, f+48)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Y = dv
h:
	if Y != 0 {
		goto U
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	g = 0
	h = 1
	goto b
P:
	bb = t + 2
	dq = m.G1
	bc = dq + 404768 + t
	bd = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	ai = bd & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bc+1))))
	if bd <= -1 {
		goto V
	}
	aj = bb
	T = F
	ak = ai
i:
	al = T + 3
	if al == 0 {
		goto W
	}
	base.MemoryCopy(m, E+y, E+(y-(ak+T))+-3, al)
W:
	U = al + y
	V = aj
	goto Q
V:
	if !(base.I32_extend8_s(F) < 0) {
		aj = bb
		T = F & 31
		ak = F<<2&384 + ai
		goto i
	}
	dr = m.G1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+404768+t+2))))
	aj = t + 3
	T = ds
	ak = F<<7&16256 + ai
	goto i
j:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = c3
	h = c4
	goto b
S:
	gk = m.G1
	gl = m.G6
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	m.Env.PyErr_SetString(m, gm, gk+64509)
	a = m.M
	aK = 0
	aL = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		g = aK
		h = aL
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		g = aK
		h = aL
		goto b
	}
	c3 = aK
	c4 = aL
	goto j
X:
	dx = m.G1
	n = E + bi
	bk = m.Env.PyBytes_FromStringAndSize(m, n, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[126]))) = bk
	if bk == 0 {
		goto e
	}
	dy = m.G1
	bl = m.Env.PyBytes_FromStringAndSize(m, n+7, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[127]))) = bl
	if bl == 0 {
		goto e
	}
	dz = m.G1
	bm = m.Env.PyBytes_FromStringAndSize(m, n+20, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[128]))) = bm
	if bm == 0 {
		goto e
	}
	dA = m.G1
	bn = m.Env.PyBytes_FromStringAndSize(m, n+65, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[129]))) = bn
	if bn == 0 {
		goto e
	}
	dB = m.G1
	bo = m.Env.PyBytes_FromStringAndSize(m, n+78, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[130]))) = bo
	if bo == 0 {
		goto e
	}
	dC = m.G1
	bp = m.Env.PyBytes_FromStringAndSize(m, n+99, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[131]))) = bp
	if bp == 0 {
		goto e
	}
	dD = m.G1
	bq = m.Env.PyBytes_FromStringAndSize(m, n+131, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[132]))) = bq
	if bq == 0 {
		goto e
	}
	dE = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, n+143, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[133]))) = br
	if br == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ap = 148
Y:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF+894596+ap)))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		goto f
	}
	bu = ap + 4
	if bu != 440 {
		ap = bu
		goto Y
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI != 0 {
		goto c
	}
	dJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	bv = 1
	G = m.Env.PyTuple_Pack(m, bv, f)
	a = m.M
	if G == 0 {
		goto Z
	}
	bw = m.G1
	bx = Fn7526(m, 0, bw+748816, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[134]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		bA = bx
		goto aa
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[134])))
	bA = dL
aa:
	if bA != 0 {
		goto l
	}
Z:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto l
	}
	g = 1
	h = bv
	goto b
U:
	dw = m.G1
	*(*int32)(unsafe.Add(a, uint32(dw+894596+W+148))) = Y
	bi = an + be
	bj = ao + 1
	if bj != 65 {
		W = W + 4
		an = bi
		ao = bj
		goto T
	}
	goto X
e:
	aI = 0
	aJ = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		g = aI
		h = aJ
		goto b
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c0
	if c0 == 0 {
		c3 = aI
		c4 = aJ
		goto j
	}
	g = aI
	h = aJ
	goto b
c:
	cY = 1
	g = cY
	h = cY
	goto b
l:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN != 0 {
		goto c
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[135])))
	if dP == 0 {
		goto ac
	}
	aq = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[119])))
	dR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[137])))
	dT = m.Env.PyObject_SetAttr(m, dQ, dR, dS)
	a = m.M
	if dT < 0 {
		goto c
	}
ac:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto c
	}
	dU = m.G1
	dV = m.Env.PyDict_GetItemString(m, ar, dU+6430)
	a = m.M
	if dV != 0 {
		goto ad
	}
	bB = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[119])))
	dX = m.Env.PyDict_SetItemString(m, ar, bB+6430, dW)
	a = m.M
	if dX < 0 {
		goto c
	}
ad:
	dY = Fn7527(m)
	a = m.M
	if dY < 0 {
		goto c
	}
	dZ = Fn7528(m)
	a = m.M
	if dZ < 0 {
		goto c
	}
	d0 = Fn7529(m)
	a = m.M
	if d0 < 0 {
		goto c
	}
	d1 = Fn7530(m)
	a = m.M
	if d1 < 0 {
		goto c
	}
	d2 = Fn7531(m)
	a = m.M
	if d2 < 0 {
		goto c
	}
	o = 1
	d3 = Fn7532(m)
	a = m.M
	if !(0 <= d3) {
		g = o
		h = 1
		goto b
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[138])))
	z = Fn7533(m, d5)
	a = m.M
	if z == 0 {
		g = o
		h = 3
		goto b
	}
	bC = 0
	bD = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[120])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[138])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, z)
	a = m.M
	if bC <= d8 {
		goto ae
	}
	c = 3
	e = z
	d = bC
a:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		g = o
		h = c
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		g = o
		h = c
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	if cX != 0 {
		g = o
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = o
	h = c
	goto b
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[139])))
	A = Fn7533(m, ea)
	a = m.M
	if A == 0 {
		g = o
		h = 4
		goto b
	}
	bG = 0
	bH = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[120])))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	ed = m.Env.PyDict_SetItem(m, eb, ec, A)
	a = m.M
	if !(bG <= ed) {
		c = 4
		e = A
		d = bG
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	as = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[140])))
	ef = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[141])))
	eg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[142])))
	b = Fn7534(m, ee, ef, eg)
	a = m.M
	if b == 0 {
		g = o
		h = 8
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = m.G9
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[143])))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[144])))
	if eh != ei {
		goto af
	}
	ej = m.Env.PyDict_SetItem(m, b, bM, bL)
	a = m.M
	bN = ej
ag:
	bO = 0
	if bO <= bN {
		goto ah
	}
	c = 42
	e = b
	d = bO
	goto a
af:
	ek = m.Env.PyObject_SetItem(m, b, bM, bL)
	a = m.M
	bN = ek
	goto ag
ah:
	Z = 44
	at = 0
	H = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	em = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[141])))
	en = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	eo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	j = Fn7535(m, H+748672, el, at, em, en, eo)
	a = m.M
	if j == at {
		c = Z
		e = b
		d = at
		goto a
	}
	ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[147])))
	bP = m.Env.PyObject_CallObject(m, er, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bP
	if bP == 0 {
		c = Z
		e = b
		d = j
		goto a
	}
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = et
	bQ = m.Env.PyTuple_FromArray(m, f+48, int32(1))
	a = m.M
	if bQ == 0 {
		c = Z
		e = b
		d = j
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = bQ
	ev = m.G2
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ev + 4113
	ew = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ex = m.G9
	ey = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[148])))
	if ew != ex {
		goto ai
	}
	ez = m.Env.PyDict_SetItem(m, b, bR, j)
	a = m.M
	bS = ez
aj:
	if 0 <= bS {
		goto ak
	}
	c = Z
	e = b
	d = j
	goto a
ai:
	eA = m.Env.PyObject_SetItem(m, b, bR, j)
	a = m.M
	bS = eA
	goto aj
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	bV = 47
	au = 0
	I = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	eC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	eE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	p = Fn7535(m, I+748688, eB, au, eC, eD, eE)
	a = m.M
	if p == au {
		c = bV
		e = b
		d = au
		goto a
	}
	eF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = m.G9
	eI = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[151])))
	if eG != eH {
		goto al
	}
	eJ = m.Env.PyDict_SetItem(m, b, bW, p)
	a = m.M
	bX = eJ
am:
	if 0 <= bX {
		goto an
	}
	c = bV
	e = b
	d = p
	goto a
al:
	eK = m.Env.PyObject_SetItem(m, b, bW, p)
	a = m.M
	bX = eK
	goto am
an:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	av = 50
	aw = 0
	J = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[152])))
	eM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[141])))
	eN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	B = Fn7535(m, J+748704, eL, aw, eM, eN, eO)
	a = m.M
	if B == aw {
		c = av
		e = b
		d = aw
		goto a
	}
	eP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = B
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[154])))
	u = Fn7537(m, eR, f+52, -2147483647)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if u == 0 {
		c = av
		e = b
		d = b0
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eT = m.G9
	eU = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[155])))
	if eS != eT {
		goto ao
	}
	eV = m.Env.PyDict_SetItem(m, b, b3, u)
	a = m.M
	b4 = eV
ap:
	if 0 <= b4 {
		goto aq
	}
	c = av
	e = b
	d = u
	goto a
ao:
	eW = m.Env.PyObject_SetItem(m, b, b3, u)
	a = m.M
	b4 = eW
	goto ap
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	ax = 54
	ay = 0
	K = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[156])))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[141])))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[120])))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	C = Fn7535(m, K+748720, eX, ay, eY, eZ, e0)
	a = m.M
	if C == ay {
		c = ax
		e = b
		d = ay
		goto a
	}
	e1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b7
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[154])))
	v = Fn7537(m, e3, f+52, -2147483647)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if v == 0 {
		c = ax
		e = b
		d = b7
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e5 = m.G9
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[158])))
	if e4 != e5 {
		goto ar
	}
	e7 = m.Env.PyDict_SetItem(m, b, ca, v)
	a = m.M
	cb = e7
as:
	if 0 <= cb {
		goto at
	}
	c = ax
	e = b
	d = v
	goto a
ar:
	e8 = m.Env.PyObject_SetItem(m, b, ca, v)
	a = m.M
	cb = e8
	goto as
at:
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	az = 58
	aA = 0
	L = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	fa = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141])))
	fb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	fc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[160])))
	D = Fn7535(m, L+748736, e9, aA, fa, fb, fc)
	a = m.M
	if D == aA {
		c = az
		e = b
		d = aA
		goto a
	}
	fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = D
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ce
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[154])))
	w = Fn7537(m, ff, f+52, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if w == 0 {
		c = az
		e = b
		d = ce
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fh = m.G9
	fi = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[161])))
	if fg != fh {
		goto au
	}
	fj = m.Env.PyDict_SetItem(m, b, ch, w)
	a = m.M
	ci = fj
av:
	if 0 <= ci {
		goto aw
	}
	c = az
	e = b
	d = w
	goto a
au:
	fk = m.Env.PyObject_SetItem(m, b, ch, w)
	a = m.M
	ci = fk
	goto av
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	cl = 62
	aB = 0
	N = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[141])))
	fn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	q = Fn7535(m, N+748752, fl, aB, fm, fn, fo)
	a = m.M
	if q == aB {
		c = cl
		e = b
		d = aB
		goto a
	}
	fp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fr = m.G9
	fs = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[164])))
	if fq != fr {
		goto ax
	}
	ft = m.Env.PyDict_SetItem(m, b, cm, q)
	a = m.M
	cn = ft
ay:
	if 0 <= cn {
		goto az
	}
	c = cl
	e = b
	d = q
	goto a
ax:
	fu = m.Env.PyObject_SetItem(m, b, cm, q)
	a = m.M
	cn = fu
	goto ay
az:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cq = 69
	aC = 0
	O = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	fw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	fx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	fy = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	r = Fn7535(m, O+748768, fv, aC, fw, fx, fy)
	a = m.M
	if r == aC {
		c = cq
		e = b
		d = aC
		goto a
	}
	fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fB = m.G9
	fC = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[167])))
	if fA != fB {
		goto aA
	}
	fD = m.Env.PyDict_SetItem(m, b, cr, r)
	a = m.M
	cs = fD
aB:
	if 0 <= cs {
		goto aC
	}
	c = cq
	e = b
	d = r
	goto a
aA:
	fE = m.Env.PyObject_SetItem(m, b, cr, r)
	a = m.M
	cs = fE
	goto aB
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aD = 72
	aE = 0
	P = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[141])))
	fH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120])))
	fI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	k = Fn7535(m, P+748784, fF, aE, fG, fH, fI)
	a = m.M
	if k == aE {
		c = aD
		e = b
		d = aE
		goto a
	}
	fJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[147])))
	aF = m.Env.PyObject_CallObject(m, fL, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aF
	if aF == 0 {
		c = aD
		e = b
		d = k
		goto a
	}
	fM = m.G43
	cv = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cv {
		goto aD
	}
	fN = m.G43
	*(*int32)(unsafe.Add(a, uint32(fN))) = cv + 1
aD:
	fO = m.G43
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fO
	fP = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = fP + 4114
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fR = m.G9
	fS = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[170])))
	if fQ != fR {
		goto aE
	}
	fT = m.Env.PyDict_SetItem(m, b, cw, k)
	a = m.M
	cx = fT
aF:
	if 0 <= cx {
		goto aG
	}
	c = aD
	e = b
	d = k
	goto a
aE:
	fU = m.Env.PyObject_SetItem(m, b, cw, k)
	a = m.M
	cx = fU
	goto aF
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cA = 99
	aG = 0
	Q = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[141])))
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
	s = Fn7535(m, Q+748800, fV, aG, fW, fX, fY)
	a = m.M
	if s == aG {
		c = cA
		e = b
		d = aG
		goto a
	}
	fZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = m.G9
	f2 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[173])))
	if f0 != f1 {
		goto aH
	}
	f3 = m.Env.PyDict_SetItem(m, b, cB, s)
	a = m.M
	cC = f3
aI:
	if 0 <= cC {
		goto aJ
	}
	c = cA
	e = b
	d = s
	goto a
aH:
	f4 = m.Env.PyObject_SetItem(m, b, cB, s)
	a = m.M
	cC = f4
	goto aI
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto A
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cF = 8
	cG = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[140])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[123])))
	x = Fn7539(m, f5, f6, b)
	a = m.M
	if x == 0 {
		c = cF
		e = b
		d = 0
		goto a
	}
	f7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cH = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[120])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[140])))
	ga = m.Env.PyDict_SetItem(m, f8, f9, x)
	a = m.M
	if ga < 0 {
		c = cF
		e = b
		d = x
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto c
	}
	cM = 0
	aH = 1
	cN = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[174])))
	gc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[175])))
	gd = m.Env.PyDict_SetItem(m, l, gb, gc)
	a = m.M
	if gd < cM {
		c = aH
		e = l
		d = cM
		goto a
	}
	cO = 0
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[176])))
	gf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[177])))
	gg = m.Env.PyDict_SetItem(m, l, ge, gf)
	a = m.M
	if gg < cO {
		c = aH
		e = l
		d = cO
		goto a
	}
	cQ = 0
	cR = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[120])))
	gi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[178])))
	gj = m.Env.PyDict_SetItem(m, gh, gi, l)
	a = m.M
	if gj < cQ {
		c = aH
		e = l
		d = cQ
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
H:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs != 0 {
		goto d
	}
	gt = m.G1
	gu = m.G3
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+6425)
	a = m.M
	goto d
J:
	c9 = 0
	goto K
}
func Fn8427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dP, b, ba, dQ, aa, bb, aB, bc, aC, bd, dR, dS, aD, be, aE, bf int32
	var ab, dT, dU, dV, dW, dX, bg, aF, aG, bh, dY, bi, bj, aH, z, A int32
	var dZ, d0, d1, d2, bk, aI, c, B, d3, d4, d5, d6, bl, bm, bn, aJ int32
	var bo, d7, d8, o, d9, ea, aK, aL, bp, bq, br, bs, I, bt, bu, aM int32
	var eb, ec, C, bv, bw, ac, bx, by, bz, bA, ed, ee, bB, e, bC, bD int32
	var bE, ef, eg, g, aN, eh, aO, ei, bF, ej, ek, el, em, u, en, eo int32
	var ad, aP, bG, bH, bI, bJ, J, bK, aQ, bL, D, bM, bN, bO, bP, bQ int32
	var aR, bR, bS, K, ep, aS, v, eq, bT, aT, bU, aU, bV, er, aV, h int32
	var i, bW, bX, es, et, bY, eu, bZ, ev, ew, E, b0, b1, ae, aW, ex int32
	var ey, ez, b2, b3, eA, eB, w, b4, b5, b6, eC, eD, b7, L, b8, eE int32
	var b9, eF, ca, cb, aX, cc, af, cd, ce, cf, cg, ch, ci, eG, cj, eH int32
	var ck, eI, aY, cl, eJ, ag, x, p, eK, cm, eL, eM, eN, eO, eP, aZ int32
	var cn, a0, co, eQ, cp, a1, cq, eR, eS, a2, cr, F, cs, ct, eT, a3 int32
	var eU, N, cu, cv, eV, eW, eX, cw, d, eY, ah, ai, eZ, e0, e1, cx int32
	var f, e2, aj, e3, e4, e5, cy, q, e6, e7, cz, e8, e9, cA, cB, cC int32
	var cD, cE, O, cF, cG, cH, cI, fa, fb, a4, a5, cJ, cK, cL, cM, G int32
	var cN, P, cO, Q, cP, cQ, cR, cS, cT, cU, R, fc, cV, cW, ak, cX int32
	var j, k, l, S, al, cY, cZ, c0, c1, c2, c3, c4, n, a6, fd, c5 int32
	var c6, a7, c7, T, c8, a8, c9, U, V, da, db, dc, dd, am, de, df int32
	var dg, dh, di, dj, H, an, ao, fe, ff, ap, dk, dl, dm, dn, do, dp int32
	var a9, r, dq, aq, dr, ds, dt, du, dv, dw, y, W, X, ar, dx, dy int32
	var as, at, au, dz, dA, av, dB, dC, dD, s, t, dE, dF, aw, dG, dH int32
	var ax, dI, dJ, Y, ay, fg, fh, fi, az, dK, dL, aA, dM, dN, dO, Z int32
	var fj int64
	_, _, _ = dV, ff, fi
	dP = m.G0
	b = dP - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ba = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ
	fj = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	if l3 == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto L
	}
	bb = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 24961
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ab+94797, b)
	a = m.M
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	dO = m.G1
	Fn8063(m, dO+50218, 1179, dO+1558)
	a = m.M
	Z = 0
f:
	m.G0 = b + 112
	return Z
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 24961
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ay+94797, b+32)
	a = m.M
	goto d
ar:
	Y = z + 2
	goto b
as:
	Y = z + 3
	goto b
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	d3 = m.G12
	if c == d3 {
		goto N
	}
	d4 = m.G11
	if c == d4 {
		goto N
	}
	d5 = m.G5
	if c != d5 {
		goto at
	}
N:
	d6 = m.G12
	bn = base.B2i32(c == d6)
au:
	if bn != 0 {
		goto av
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	bo = 1194
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[181])))
	o = Fn8058(m, d8)
	a = m.M
	if o == aJ {
		W = aJ
		X = bo
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ea = m.G21
	if d9 == ea {
		goto aw
	}
	I = o
	bt = -2147483647
	bu = b + 92
	aM = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	C = Fn8056(m, I, bu, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	Fn8022(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C != 0 {
		goto ay
	}
	W = 0
	X = bo
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = W
	at = X
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	dD = m.G1
	Fn8063(m, dD+50218, at, dD+1558)
	a = m.M
	s = as
	t = 0
i:
	if s == 0 {
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		Z = t
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		Z = t
		goto f
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ != 0 {
		Z = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	Z = t
	goto f
P:
	bg = (2 - l2) & 3
	if bg == 0 {
		aH = l2
		goto az
	}
	aF = l2
	aG = b + 56 + l2<<2
	bh = bg
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dY == 0 {
		Y = aF
		goto b
	}
	bi = aF + 1
	bj = bh + -1
	if bj != 0 {
		aF = bi
		aG = aG + 4
		bh = bj
		goto aA
	}
	aH = bi
az:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = aH
	A = b + 56 + aH<<2
aB:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if dZ == 0 {
		Y = z
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if d0 != 0 {
		goto aC
	}
	Y = z + 1
	goto b
ao:
	dW = m.G1
	dX = Fn8248(m, l3, bb, b+88, b+56, l2, aa, dW+50236)
	a = m.M
	if dX < 0 {
		goto d
	}
	goto P
L:
	if l2 != 2 {
		goto aq
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto g
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	dR = m.G1
	dS = Fn8248(m, l3, bb, b+88, b+56, l2, aa, dR+50236)
	a = m.M
	if dS < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto P
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto M
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if d1 == 0 {
		goto ar
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if d2 == 0 {
		goto as
	}
	bk = z + 4
	if bk != 2 {
		z = bk
		A = A + 16
		goto aB
	}
	goto g
at:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bl <= bm {
		bn = bm
		goto au
	}
	W = bl
	X = 1193
	goto h
av:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aH:
	bA = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bB = 0
	e = m.Env.PyObject_VectorcallMethod(m, ee, b+88, int32(-2147483646), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if e != 0 {
		goto aI
	}
	W = bB
	X = 1196
	goto h
aw:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
aK:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	I = aK
	bt = 2
	bu = b + 88
	aM = aL
	goto ax
ay:
	ac = 0
	Fn8097(m, C, ac, ac, ac)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	as = ac
	at = 1194
	goto p
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bE = m.Env.PyObject_Size(m, e)
	a = m.M
	if bE == 4 {
		goto aL
	}
	if bE == -1 {
		as = e
		at = 1197
		goto p
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[181])))
	g = Fn8058(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	aN = 1198
	if g == 0 {
		y = aN
		goto a
	}
	eh = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[185])))
	ei = m.G5
	if aO == ei {
		goto aM
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	ek = m.G20
	if bF == ek {
		goto T
	}
	if ej&268435456 == 0 {
		goto T
	}
aM:
	el = m.Env.PyNumber_Remainder(m, aO, c)
	a = m.M
	u = el
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	if u == 0 {
		y = aN
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G21
	if en == eo {
		goto aO
	}
	J = g
	bK = b + 92
	aQ = 0
	bL = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	D = Fn8056(m, J, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	Fn8022(m, aQ)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	if D == bQ {
		y = aN
		goto a
	}
	aR = 0
	Fn8097(m, D, aR, aR, aR)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	as = e
	at = 1198
	goto p
a:
	W = e
	X = y
	goto h
aL:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aS = ep
aQ:
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto aR
	}
	eq = m.G5
	if v != eq {
		goto aS
	}
aR:
	bT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bT != 0 {
		aS = bT
		goto aQ
	}
	aT = 0
	aV = aT
	h = aT
	i = aT
aT:
	bW = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		goto aU
	}
	es = m.G34
	*(*int32)(unsafe.Add(a, uint32(es))) = bX + 1
aU:
	et = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[186])))
	eu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bZ == 0 {
		goto aV
	}
	ev = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, aI, bY)
	a = m.M
	E = ev
aW:
	if E == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b0 = b + 92
	b1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[187])))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[188])))
	if aW != ex {
		goto aX
	}
	b2 = 24
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(ae+b2)))
	if b3 == 0 {
		goto Y
	}
	eA = m.T0[b3].(func(*base.Module, int32, int32, int32, int32) int32)(m, ae, b0, -2147483646, 0)
	a = m.M
	w = eA
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	if w == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	b6 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[190])))
	b7 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	L = m.Env.PyObject_VectorcallMethod(m, eD, b+88, int32(-2147483645), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		goto aa
	}
	eE = m.G34
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = b9
	if b9 != 0 {
		goto aa
	}
	eF = m.G34
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	if L == aX {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aV
	if af == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if i == 0 {
		s = e
		t = L
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		s = e
		t = L
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		s = e
		t = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = e
	t = L
	goto i
T:
	em = m.Env.PyUnicode_Format(m, aO, c)
	a = m.M
	u = em
	goto aN
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bG + 1
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bH {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	J = ad
	bK = b + 88
	aQ = aP
	bL = 2
	goto aP
aS:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bU + 1
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV + 1
a3:
	er = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	aV = v
	h = aU
	i = er
	goto aT
aV:
	ew = m.Env.PyObject_GetAttr(m, aI, bY)
	a = m.M
	E = ew
	goto aW
j:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	cl = *(*int32)(unsafe.Add(a, uint32(K)+88))
	eJ = m.G24
	ag = 1201
	if cl == aY {
		r = ag
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	p = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if x == p {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	if cm&67108864 == 0 {
		goto a4
	}
	eL = Fn8260(m, x, p)
	a = m.M
	a2 = eL
ad:
	if a2 == 0 {
		r = ag
		goto k
	}
w:
	cr = m.G1
	Fn8063(m, cr+50218, 1201, cr+1558)
	a = m.M
	Fn8261(m, K, b+108, b+100, b+104)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cs {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cs + 1
a5:
	ct = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[191])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[181])))
	eU = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eT, a3, eU)
	a = m.M
	if N == 0 {
		goto a6
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		d = N
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	d = N
ae:
	eY = m.G1
	ah = 0
	ai = m.Env.PyObject_Str(m, F)
	a = m.M
	if ai != 0 {
		goto a7
	}
	j = 0
	k = d
	l = ah
c:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if k == al {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	n = *(*int32)(unsafe.Add(a, uint32(c4)))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = a6
	if n == a6 {
		goto a8
	}
	fd = m.G5
	if n != fd {
		goto a9
	}
a8:
	if n == 0 {
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto A
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	if c6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	c9 = 0
	U = c9
	V = c9
	da = a6
ba:
	Fn8261(m, S, b+84, b+80, b+76)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	dd = *(*int32)(unsafe.Add(a, uint32(S)+92))
	am = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = da
	if am == 0 {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < de {
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = df
	if df != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < di {
		goto D
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dj
	if dj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto ag
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if fe == H {
		goto ag
	}
	ff = m.Env.PyException_SetTraceback(m, ao, H)
	a = m.M
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(S)+88))
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = ao
	if ap == 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if an == 0 {
		goto F
	}
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		goto F
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if H == 0 {
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < do {
		goto G
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dp
	if dp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	r = 1203
k:
	dq = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aV
	if aq == 0 {
		goto H
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto I
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if i == 0 {
		y = r
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		y = r
		goto a
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		y = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = r
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eG = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < cj {
		goto j
	}
	eH = m.G34
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = ck
	if ck != 0 {
		goto j
	}
	eI = m.G34
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	goto j
Y:
	eB = m.Env.PyObject_VectorcallDict(m, ae, b0, int32(-2147483646), int32(0))
	a = m.M
	w = eB
	goto aZ
aX:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+85)))
	if ey&8 == 0 {
		goto Y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	b2 = ez
	goto aY
a4:
	eM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+84))
	if -1 < eN {
		goto l
	}
	if -1 < cm {
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if eO&1073741824 == 0 {
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if eP&64 == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cn < 1 {
		r = ag
		goto k
	}
	a0 = aZ + 16
	co = cn
bc:
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eQ == p {
		goto w
	}
	cp = co + -1
	if cp == 0 {
		r = ag
		goto k
	}
	a0 = a0 + 4
	co = cp
	goto bc
l:
	eS = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	a2 = eS
	goto ad
bb:
	a1 = x
bd:
	if a1 == 0 {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cq != p {
		a1 = cq
		goto bd
	}
	goto w
be:
	eR = m.G18
	a2 = base.B2i32(p == eR)
	goto ad
m:
	cX = 0
	j = ak
	k = cX
	l = cX
	goto c
J:
	ak = 0
	goto m
a6:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bf
	}
	eV = m.G15
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cv, eW)
	a = m.M
	if eX == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cw = Fn8070(m, a3)
	a = m.M
	if cw == 0 {
		goto J
	}
	d = cw
	goto ae
a7:
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[192])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e1 = m.G20
	if e0 == e1 {
		f = ai
		goto ah
	}
	cx = Fn8249(m, ai, eZ)
	a = m.M
	if cx != 0 {
		f = cx
		goto ah
	}
	j = 0
	k = d
	l = ah
	goto c
ah:
	e2 = m.G1
	aj = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aj == 0 {
		j = f
		k = d
		l = ah
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[192])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e5 = m.G20
	if e4 == e5 {
		q = aj
		goto bg
	}
	cy = Fn8249(m, aj, e3)
	a = m.M
	if cy == 0 {
		j = f
		k = d
		l = ah
		goto c
	}
	q = cy
bg:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cB = 25
	cC = 31
	cD = 2
	cE = 7
	O = Fn8292(m, b+88, 3, e8+e9+4, cA<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cA)>>(uint(cD)%32))&cE|(cz<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cz)>>(uint(cD)%32))&cE))
	a = m.M
	if O == 0 {
		j = f
		k = d
		l = q
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = m.G21
	if fa == fb {
		goto bh
	}
	G = 0
	cN = -2147483647
	P = d
	cO = b + 72
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	Q = Fn8056(m, P, cO, cN)
	a = m.M
	if G == 0 {
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto K
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	if Q == 0 {
		goto J
	}
	R = 0
	fc = m.G5
	Fn8097(m, Q, R, R, fc)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		ak = R
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		ak = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ak = R
	goto m
bh:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cJ + 1
bj:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK + 1
bk:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	G = a5
	cN = 2
	P = a4
	cO = b + 68
	goto bi
a9:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c7 + 1
bl:
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if T != 0 {
		goto bm
	}
	a8 = 0
an:
	U = a8
	V = a7
	da = n
	goto ba
bm:
	c8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c8 {
		a8 = T
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c8 + 1
	a8 = T
	goto an
}
func Fn8724(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, dM, b, dN, bh, dO, dP, dQ, bi, bj, al, y, bk, bl, bm, bn int32
	var bo, bp, aF, dR, dS, dT, dU, aG, bq, aH, br, dV, aI, dW, aJ, dX int32
	var bs, aK, bt, bu, aL, bv, bw, aM, d, ac, bx, by, aN, dY, dZ, W int32
	var am, J, d0, d1, bz, bA, d2, bB, bC, aO, ad, d3, d4, aP, an, aQ int32
	var aR, ao, ap, aS, aq, aT, aU, d5, d6, bD, bE, ar, d7, as, bF, bG int32
	var d8, bH, bI, d9, aV, bJ, ea, bK, eb, bL, bM, bN, aW, ec, ed, ee int32
	var bO, K, ef, bP, eg, bQ, eh, bR, ei, bS, ej, bT, ek, bU, X, el int32
	var em, bV, ae, bW, bX, bY, bZ, en, eo, b0, ep, eq, er, es, b1, aX int32
	var et, eu, ev, ew, b2, b3, aY, ex, ey, b4, b5, ez, eA, p, aZ, b6 int32
	var eB, b7, eC, b8, eD, a0, eE, eF, z, at, b9, ca, eG, eH, eI, cb int32
	var cc, af, cd, eJ, a1, eK, Y, ce, eL, eM, Z, cf, eN, eO, eP, a2 int32
	var cg, eQ, eR, eS, ch, ci, cj, ck, au, eT, eU, eV, av, eW, eX, eY int32
	var eZ, cl, cm, e0, e1, e2, e3, e4, e5, a3, L, e6, cn, co, cp, e7 int32
	var e8, e9, cq, cr, a4, fa, fb, q, cs, fc, ct, fd, cu, fe, ff, e int32
	var cv, cw, cx, fg, fh, r, cy, fi, cz, fj, cA, fk, fl, A, cB, cC int32
	var fm, fn, s, fo, cD, fp, cE, fq, fr, N, cF, cG, t, cH, cI, cJ int32
	var cK, cL, cM, a5, fs, ft, B, fu, cN, fv, cO, fw, fx, O, cP, cQ int32
	var ag, cR, cS, cT, cU, a6, fy, fz, aa, cV, cW, cX, cY, cZ, c0, c1 int32
	var fA, fB, fC, c2, c3, a7, ah, fD, fE, fF, fG, P, c4, fH, c5, c6 int32
	var fI, fJ, fK, c7, c8, aw, ax, fL, fM, c, fN, fO, fP, fQ, c9, da int32
	var db, dc, Q, dd, fR, fS, n, ai, a8, o, a9, de, fT, fU, fV, df int32
	var dg, ab, dh, di, fW, fX, fY, dj, dk, ba, bb, fZ, f0, f1, bc, ay int32
	var az, aA, aB, R, S, T, U, V, dl, dm, C, D, u, dn, bd, do int32
	var dp, dq, dr, ds, f2, f3, f4, be, dt, du, dv, E, f, g, v, w int32
	var x, dw, h, i, j, k, l, aC, dx, dy, aj, F, G, ak, H, aD int32
	var dz, dA, dB, dC, dD, dE, dF, dG, f5, dH, f6, f7, bf, dI, aE, f8 int32
	var dJ, dK, f9, ga, gb, gc, gd, ge, dL, bg int32
	_, _ = dV, fH
	I = 0
	dM = m.G0
	b = dM - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	dN = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[194])))
	if bh == I {
		goto W
	}
	if bh == l0 {
		bg = I
		goto r
	}
	dO = m.G1
	dP = m.G6
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	m.Env.PyErr_SetString(m, dQ, dO+91285)
	a = m.M
	bg = -1
r:
	m.G0 = b + 272
	return bg
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bi {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi + 1
X:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[194]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[195]))) = al
	y = 1
	if al == 0 {
		E = y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
Y:
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[196]))) = bm
	if bm == 0 {
		E = y
		goto c
	}
	bn = m.G1
	bo = m.Env.PyImport_AddModuleRef(m, bn+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[197]))) = bo
	if bo == 0 {
		E = y
		goto c
	}
	bp = 0
	aF = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[194])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[196])))
	dT = m.Env.PyObject_SetAttrString(m, dR, aF+76223, dS)
	a = m.M
	if dT < bp {
		f = bp
		g = y
		goto a
	}
	dU = m.G7
	aG = *(*int32)(unsafe.Add(a, uint32(dU)))
	if aG&-65536 == 51314688 {
		goto s
	}
	bq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aG)>>(uint(bq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH + 36636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH + 49329
	br = b + 64
	dV = m.Env.PyOS_snprintf(m, br, int32(200), aH+66380, b+bq)
	a = m.M
	aI = 0
	dW = m.Env.PyErr_WarnEx(m, aI, br, int32(1))
	a = m.M
	if aI <= dW {
		goto s
	}
	v = aI
	w = 0
	x = 1
d:
	dw = 0
	h = v
	i = w
	j = dw
	k = x
	l = dw
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aC == 0 {
		aj = h
		F = i
		G = j
		ak = k
		H = l
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dx {
		aj = h
		F = i
		G = j
		ak = k
		H = l
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dy
	if dy != 0 {
		aj = h
		F = i
		G = j
		ak = k
		H = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aj = h
	F = i
	G = j
	ak = k
	H = l
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	f5 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[194])))
	if dH == 0 {
		goto Z
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[195])))
	if aj^1|base.B2i32(f7 == 0) != 0 {
		aE = dH
		goto aa
	}
	bf = m.G1
	Fn8733(m, bf+36631, ak, bf+2579)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[194])))
	if dI == 0 {
		goto e
	}
	aE = dI
aa:
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[194]))) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		goto e
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
e:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[194])))
	if ge != 0 {
		goto ab
	}
	dL = -1
ac:
	bg = dL
	goto r
a:
	v = f
	w = 0
	x = g
	goto d
c:
	f = 0
	g = E
	goto a
s:
	aJ = 0
	dX = m.G1
	bs = m.Env.PyTuple_New(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[198]))) = bs
	if bs == aJ {
		f = aJ
		g = y
		goto a
	}
	aK = 0
	bt = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, bt+95378, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[199]))) = bu
	if bu == aK {
		f = aK
		g = y
		goto a
	}
	aL = 0
	bv = m.G1
	bw = m.Env.PyUnicode_FromStringAndSize(m, bv+95378, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[200]))) = bw
	if bw == aL {
		f = aL
		g = y
		goto a
	}
	aM = 0
	d = m.Env.PyBytes_FromStringAndSize(m, aM, int32(1262))
	a = m.M
	if d == aM {
		f = aM
		g = y
		goto a
	}
	ac = d + 16
	bx = 0
	by = bx
	aN = bx
ad:
	dY = m.G1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+479168+aN))))
	W = by
	am = dZ | 65280
	J = aN + 1
ae:
	if am&1 == 0 {
		goto af
	}
	d0 = m.G1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+479168+J))))
	*(*uint8)(unsafe.Add(a, uint32(ac+W))) = uint8(d1)
	bz = 1
	ao = W + bz
	ap = J + bz
ag:
	if 1262 <= uint32(ao) {
		goto ah
	}
	if am&512 == 0 {
		by = ao
		aN = ap
		goto ad
	}
	W = ao
	am = int32(uint32(am) >> 1)
	J = ap
	goto ae
ah:
	if ap != 911 {
		goto ai
	}
	aS = 0
	aq = aS
	aT = aS
	aU = aS
aj:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+478832+aq))))
	bD = d6 & 63
	bE = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, ac+aT, bD, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if ar == bE {
		as = ar
		goto t
	}
	if uint32(aU) < 14 {
		as = ar
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	as = d7
t:
	if as != 0 {
		goto ak
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	f = 0
	g = 1
	goto a
af:
	bA = J + 2
	d2 = m.G1
	bB = d2 + 479168 + J
	bC = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	aO = bC & 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bB+1))))
	if bC <= -1 {
		goto al
	}
	aP = bA
	an = ad
	aQ = aO
u:
	aR = an + 3
	if aR == 0 {
		goto am
	}
	base.MemoryCopy(m, ac+W, ac+(W-(aQ+an))+-3, aR)
am:
	ao = aR + W
	ap = aP
	goto ag
al:
	if !(base.I32_extend8_s(ad) < 0) {
		aP = bA
		an = ad & 31
		aQ = ad<<2&384 + aO
		goto u
	}
	d3 = m.G1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+479168+J+2))))
	aP = J + 3
	an = d4
	aQ = ad<<7&16256 + aO
	goto u
v:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = 0
	g = dv
	goto a
ai:
	f2 = m.G1
	f3 = m.G6
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetString(m, f4, f2+64509)
	a = m.M
	be = 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		f = 0
		g = be
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		f = 0
		g = be
		goto a
	}
	dv = be
	goto v
an:
	d9 = m.G1
	aV = ac + bH
	bJ = m.Env.PyBytes_FromStringAndSize(m, aV, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[201]))) = bJ
	if bJ == 0 {
		goto p
	}
	ea = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, aV+102, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[202]))) = bK
	if bK == 0 {
		goto p
	}
	eb = m.G1
	bL = m.Env.PyBytes_FromStringAndSize(m, aV+125, int32(438))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[203]))) = bL
	if bL == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aW = 104
ao:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec+903716+aW)))
	ee = m.Env.PyObject_Hash(m, ed)
	a = m.M
	if ee == -1 {
		goto o
	}
	bO = aW + 4
	if bO != 440 {
		aW = bO
		goto ao
	}
	K = 1
	ef = m.G1
	bP = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[204]))) = bP
	if bP == 0 {
		E = K
		goto c
	}
	eg = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[205]))) = bQ
	if bQ == 0 {
		E = K
		goto c
	}
	eh = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[206]))) = bR
	if bR == 0 {
		E = K
		goto c
	}
	ei = m.G1
	bS = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[207]))) = bS
	if bS == 0 {
		E = K
		goto c
	}
	ej = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[208]))) = bT
	if bT == 0 {
		E = K
		goto c
	}
	ek = m.G1
	bU = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[209]))) = bU
	X = 0
	if bU == X {
		dr = X
		ds = K
		goto x
	}
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el != 0 {
		u = X
		goto b
	}
	em = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	bV = 1
	ae = m.Env.PyTuple_Pack(m, bV, b)
	a = m.M
	if ae == 0 {
		goto ap
	}
	bW = m.G1
	bX = Fn8725(m, 0, bW+767216, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[210]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bY {
		b0 = bX
		goto aq
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bZ
	if bZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[210])))
	b0 = eo
aq:
	if b0 != 0 {
		goto y
	}
ap:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto y
	}
	v = bV
	w = X
	x = 1
	goto d
ak:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8+903716+aq+104))) = as
	bH = aT + bD
	bI = aU + 1
	if bI != 81 {
		aq = aq + 4
		aT = bH
		aU = bI
		goto aj
	}
	goto an
x:
	v = 0
	w = dr
	x = ds
	goto d
p:
	bd = 1
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		f = 0
		g = bd
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	dq = 0
	if dp == dq {
		dv = bd
		goto v
	}
	dr = dq
	ds = bd
	goto x
b:
	dn = 1
	v = dn
	w = u
	x = dn
	goto d
y:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		u = X
		goto b
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[211])))
	if es == 0 {
		goto as
	}
	b1 = 0
	aX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[194])))
	eu = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[212])))
	ev = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[213])))
	ew = m.Env.PyObject_SetAttr(m, et, eu, ev)
	a = m.M
	if !(b1 <= ew) {
		b2 = 1
		b3 = 0
		h = b2
		i = b3
		j = b1
		k = b2
		l = b3
		goto g
	}
as:
	aY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aY == 0 {
		u = X
		goto b
	}
	ex = m.G1
	ey = m.Env.PyDict_GetItemString(m, aY, ex+36636)
	a = m.M
	if ey != 0 {
		goto at
	}
	b4 = 0
	b5 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[194])))
	eA = m.Env.PyDict_SetItemString(m, aY, b5+36636, ez)
	a = m.M
	if eA < b4 {
		u = b4
		goto b
	}
at:
	p = m.G1
	aZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217]))) = p + 904140
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218]))) = p + 904092
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219]))) = p + 904020
	b6 = 0
	eB = Fn8726(m)
	a = m.M
	if eB < b6 {
		u = b6
		goto b
	}
	b7 = 0
	eC = Fn8727(m)
	a = m.M
	if eC < b7 {
		u = b7
		goto b
	}
	b8 = 0
	eD = Fn8728(m)
	a = m.M
	if eD < b8 {
		u = b8
		goto b
	}
	a0 = 0
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[220])))
	z = Fn8729(m, eF, a0, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	at = 1
	if z == 0 {
		v = at
		w = a0
		x = 3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	b9 = 0
	ca = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[195])))
	eH = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[220])))
	eI = m.Env.PyDict_SetItem(m, eG, eH, z)
	a = m.M
	if b9 <= eI {
		goto au
	}
	ay = b9
	az = 0
	aA = 3
	aB = z
q:
	R = ay
	S = az
	T = aA
	U = 0
	V = aB
j:
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dl {
		h = at
		i = R
		j = S
		k = T
		l = U
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dm
	if dm != 0 {
		h = at
		i = R
		j = S
		k = T
		l = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = at
	i = R
	j = S
	k = T
	l = U
	goto g
f:
	v = 1
	w = C
	x = D
	goto d
au:
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8730(m, af, b+60, b+52, b+48)
	a = m.M
	cd = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eJ
	a1 = 0
	eK = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[222])))
	Y = Fn8729(m, eK, b+64, 1)
	a = m.M
	if Y == a1 {
		a2 = a1
		goto A
	}
	ce = 0
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[221])))
	Z = Fn8731(m, Y, eM)
	a = m.M
	if Z == ce {
		a2 = ce
		goto A
	}
	cf = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[195])))
	eO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[223])))
	eP = m.Env.PyDict_SetItem(m, eN, eO, Z)
	a = m.M
	if 0 <= eP {
		goto av
	}
	a2 = Z
A:
	Fn8723(m, Y)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	Fn8723(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cg
	eQ = m.G3
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = Fn8732(m, af, eR)
	a = m.M
	if eS != 0 {
		goto aw
	}
	ba = 5
	bb = a1
ax:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8735(m, af, fZ, f0, f1)
	a = m.M
	bc = 0
	if bb == bc {
		C = bc
		D = ba
		goto f
	}
	ay = bc
	az = 0
	aA = ba
	aB = bb
	goto q
B:
	e5 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[221])))
	L = m.Env.PyList_New(m, int32(1))
	a = m.M
	if L == 0 {
		goto ay
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a3
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cn + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	co = 0
	cp = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[195])))
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[224])))
	e9 = m.Env.PyDict_SetItem(m, e7, e8, L)
	a = m.M
	if co <= e9 {
		goto aA
	}
	v = 1
	w = co
	x = 9
	goto d
aw:
	av = m.G1
	Fn8733(m, av+36636, 5, av+2579)
	a = m.M
	Fn8734(m, af, b+56, b+44, b+40)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[195])))
	eX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[223])))
	eY = m.G5
	eZ = m.Env.PyDict_SetItem(m, eW, eX, eY)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 <= eZ {
		goto aB
	}
	ba = 7
	bb = cl
	goto ax
av:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto C
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	eT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8723(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8723(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	eV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8723(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	goto B
aB:
	Fn8723(m, cl)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8723(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8723(m, e1)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8735(m, af, e2, e3, e4)
	a = m.M
	goto B
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if dc != 0 {
		goto aC
	}
	if 1073741823 < Q {
		goto F
	}
	dd = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[225])))
	n = Fn8736(m, fS)
	a = m.M
	if n == 0 {
		C = aw
		D = ax
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai < 1073741824 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = n
h:
	a9 = 0
	de = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[195])))
	fU = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[221])))
	fV = m.Env.PyDict_SetItem(m, fT, fU, o)
	a = m.M
	if fV < a9 {
		C = a9
		D = ax
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto G
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	ab = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	if ab == 0 {
		u = a9
		goto b
	}
	dh = 0
	di = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[195])))
	fX = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[226])))
	fY = m.Env.PyDict_SetItem(m, fW, fX, ab)
	a = m.M
	if fY < dh {
		u = dh
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
ay:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	v = 1
	w = db
	x = 9
	goto d
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[220])))
	q = Fn8736(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		cs = 0
		aj = 1
		F = cs
		G = cs
		ak = 11
		H = a4
		goto i
	}
	fc = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[227])))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cu == 0 {
		goto aE
	}
	fe = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, q, ct)
	a = m.M
	e = fe
aF:
	if e != 0 {
		goto aG
	}
	cv = 0
	ay = cv
	az = cv
	aA = 11
	aB = q
	goto q
aE:
	ff = m.Env.PyObject_GetAttr(m, q, ct)
	a = m.M
	e = ff
	goto aF
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[220])))
	r = Fn8736(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r == 0 {
		cy = 0
		h = 1
		i = e
		j = cy
		k = 13
		l = cy
		goto g
	}
	fi = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[228])))
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cA == 0 {
		goto aH
	}
	fk = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, r, cz)
	a = m.M
	A = fk
aI:
	if A != 0 {
		goto aJ
	}
	ay = e
	az = 0
	aA = 13
	aB = r
	goto q
aH:
	fl = m.Env.PyObject_GetAttr(m, r, cz)
	a = m.M
	A = fl
	goto aI
aJ:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto J
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[220])))
	s = Fn8736(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	if s != 0 {
		goto aK
	}
	cH = 0
aL:
	h = 1
	i = e
	j = A
	k = 13
	l = cH
	goto g
aM:
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto K
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	if cJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		goto L
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	cM = 0
	a5 = 13
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[220])))
	B = Fn8736(m, ft)
	a = m.M
	if B != 0 {
		goto aN
	}
	R = e
	S = 0
	T = a5
	U = cM
	V = t
	goto j
aK:
	fo = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[229])))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cE == 0 {
		goto aO
	}
	fq = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, s, cD)
	a = m.M
	N = fq
aP:
	if N != 0 {
		goto aQ
	}
	R = e
	S = A
	T = 13
	U = 0
	V = s
	goto j
aO:
	fr = m.Env.PyObject_GetAttr(m, s, cD)
	a = m.M
	N = fr
	goto aP
aQ:
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto M
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	t = Fn8737(m, A, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t != 0 {
		goto aM
	}
	cH = N
	goto aL
aN:
	fu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[230])))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cO == 0 {
		goto aR
	}
	fw = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, B, cN)
	a = m.M
	O = fw
aS:
	if O != 0 {
		goto aT
	}
	R = e
	S = 0
	T = a5
	U = B
	V = t
	goto j
aR:
	fx = m.Env.PyObject_GetAttr(m, B, cN)
	a = m.M
	O = fx
	goto aS
aT:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	ag = Fn8737(m, t, O)
	a = m.M
	if ag == 0 {
		R = e
		S = O
		T = a5
		U = cM
		V = t
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	if cU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aa = Fn8738(m, e, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn8723(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	cZ = 11
	if aa == 0 {
		C = 0
		D = cZ
		goto f
	}
	c0 = 0
	c1 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[195])))
	fB = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[232])))
	fC = m.Env.PyDict_SetItem(m, fA, fB, aa)
	a = m.M
	if fC < c0 {
		C = c0
		D = cZ
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	a7 = 0
	ah = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[225])))
	fE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[233])))
	fF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[195])))
	fG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[234])))
	P = Fn8739(m, ah+767200, fD, a7, fE, fF, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	c4 = 15
	if P == a7 {
		C = a7
		D = c4
		goto f
	}
	fH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	c5 = 0
	c6 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[195])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[225])))
	fK = m.Env.PyDict_SetItem(m, fI, fJ, P)
	a = m.M
	if fK < c5 {
		C = c5
		D = c4
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c7 {
		goto T
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c8
	if c8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = 74
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[223])))
	c = Fn8736(m, fM)
	a = m.M
	if c == aw {
		C = aw
		D = ax
		goto f
	}
	fN = m.G12
	if c == fN {
		goto U
	}
	fO = m.G11
	if c == fO {
		goto U
	}
	fP = m.G5
	if c != fP {
		goto aU
	}
U:
	fQ = m.G12
	dc = base.B2i32(c == fQ)
	goto E
aU:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		dc = da
		goto E
	}
	h = 1
	i = c
	j = c9
	k = ax
	l = 0
	goto g
V:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	o = a8
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if ai == 1073741823 {
		o = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		o = n
		goto h
	}
	a8 = n
	goto V
aC:
	if !(Q < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
		o = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if Q == 1073741823 {
		o = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		a8 = c
		goto V
	}
	o = c
	goto h
Z:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto e
	}
	ga = m.G1
	gb = m.G3
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+36631)
	a = m.M
	goto e
ab:
	dL = 0
	goto ac
}
