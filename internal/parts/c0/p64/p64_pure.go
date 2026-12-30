//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p63"
	"unsafe"
)

func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, dO, b, c, dP, dQ, aC, a4, dR, dS, dT, a5, dU, aD, dV, K int32
	var aE, a6, a7, dW, dX, dY, a8, af, dZ, ag, L, a9, d0, ah, d1, d2 int32
	var d3, d4, N, aF, ba, bb, bc, bd, d5, aG, d6, O, be, bf, d7, d8 int32
	var d9, bg, aH, bh, ea, eb, r, ec, bi, ed, bj, ee, ef, s, bk, bl int32
	var bm, eg, bn, bo, bp, bq, eh, ei, ai, ej, ek, el, br, em, en, eo int32
	var ep, eq, bs, er, bt, h, bu, bv, aI, es, et, bw, bx, t, P, by int32
	var bz, eu, ev, Q, bA, ew, ex, ey, aJ, E, bB, aK, ez, eA, aL, bC int32
	var bD, bE, bF, eB, aM, eC, R, bG, bH, eD, eE, eF, bI, aN, u, eG int32
	var bJ, eH, bK, eI, eJ, i, bL, bM, eK, eL, aj, aO, bN, bO, bP, bQ int32
	var S, v, bR, bS, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, n, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, eW, w, b3, aP, eX, eY, T int32
	var b4, b5, b6, b7, U, eZ, e0, e1, e2, b8, b9, ca, aQ, e3, e4, cb int32
	var e5, o, e6, e7, p, cc, cd, ce, aR, cf, cg, e8, e9, fa, fb, fc int32
	var fd, fe, x, ff, fg, ch, fh, ci, fi, fj, k, fk, fl, fm, fn, cj int32
	var ck, cl, fo, cm, aS, fp, cn, fq, fr, j, co, cp, fs, aT, ft, fu int32
	var V, cq, cr, cs, ct, cu, ak, cv, al, fv, fw, W, cw, cx, y, cy int32
	var fx, fy, fz, cz, X, cA, cB, cC, cD, Y, cE, fA, cF, aU, fB, cG int32
	var fC, fD, z, cH, fE, fF, fG, aV, aW, cI, cJ, cK, Z, cL, fH, cM int32
	var aX, fI, cN, fJ, fK, A, cO, fL, fM, aY, aZ, cP, cQ, cR, fN, cS int32
	var a0, cT, cU, fO, aa, cV, cW, cX, am, cY, cZ, c0, an, c1, c2, c3 int32
	var fP, c4, a1, fQ, c5, fR, fS, ao, q, fT, fU, fV, c6, ap, c7, c8 int32
	var fW, fX, aq, c9, da, ar, db, dc, fY, fZ, as, dd, de, at, df, dg int32
	var f0, f1, au, dh, di, f2, dj, f3, a2, f4, dk, dl, f5, f6, f7, f8 int32
	var a3, ab, f9, ga, gb, gc, gd, ge, B, dm, gf, gg, gh, dn, ac, do int32
	var dp, F, gi, gj, G, dq, dr, ds, av, dt, du, H, gk, gl, I, dv int32
	var dw, ad, gm, gn, J, dx, dy, dz, dA, aw, dB, dC, d, e, ax, dD int32
	var dE, f, g, dF, ay, az, aA, dG, dH, C, D, dI, dJ, ae, aB, dK int32
	var dL, gp, dM, gq, dN int32
	l = 0
	dO = m.G0
	b = dO - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dP {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		dN = l
	}
ah:
	m.G0 = b + 80
	return dN
n:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dN = gq
	goto ah
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto n
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto i
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
i:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto h
	}
	dM = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, dM+21264, ae, dM+1003)
	a = m.M
	goto h
e:
	if C == 0 {
		ae = D
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		ae = D
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		ae = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ae = D
	goto d
o:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		C = az
		D = aA
		goto e
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		C = az
		D = aA
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	C = az
	D = aA
	goto e
b:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dF == 0 {
		C = f
		D = g
		goto e
	}
	ay = dF
	az = f
	aA = g
	goto o
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		f = d
		g = e
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dD {
		f = d
		g = e
		goto b
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		f = d
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	f = d
	g = e
	goto b
p:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[12])))
	I = m.Env.PyUnicode_Concat(m, gl, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if I != 0 {
		goto ai
	}
	d = H
	e = 1341
	goto a
q:
	dm = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	gh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ac = Fn2311(m, b, 3, gh+42, dn<<25>>31+int32(uint32(dn)>>2)&7)
	a = m.M
	if ac != 0 {
		goto aj
	}
	d = 0
	e = 1346
	goto a
ak:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ge
	Fn1996(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto h
r:
	q = 0
	Fn1910(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	Fn1910(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	Fn1910(m, q)
	a = m.M
	Fn1910(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	fT = m.G71
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = Fn1957(m, l1, fU)
	a = m.M
	if fV != 0 {
		goto am
	}
	ab = 1376
f:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1960(m, l1, f9, ga, gb)
	a = m.M
	d = q
	e = ab
	goto a
s:
	if aa == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == cX {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == c0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	fP = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[15])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if c5 == c3 {
		goto an
	}
	fR = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, a1, c4)
	a = m.M
	ao = fR
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if ao != 0 {
		goto al
	}
	f = 0
	g = 1384
	goto b
t:
	ec = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[2])))
	ed = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bj == 0 {
		goto ap
	}
	ee = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, r, bi)
	a = m.M
	s = ee
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s != 0 {
		goto ar
	}
	d = 0
	e = 1339
	goto a
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	if l2 != 0 {
		aa = bh
		goto s
	}
	goto r
af:
	dQ = m.G5
	if l2 == dQ {
		goto as
	}
	aC = 0
	a4 = 1326
	if l2 == aC {
		d = aC
		e = a4
		goto a
	}
	dR = m.G1
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+64609)
	a = m.M
	d = aC
	e = a4
	goto a
as:
	a5 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[0])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aD, dV)
	a = m.M
	if K == 0 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		ag = aE
		L = K
		goto u
	}
	a6 = aE + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	ag = a6
	L = K
u:
	if 1073741823 < ag {
		goto v
	}
	a9 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	d0 = m.G5
	if L != d0 {
		goto au
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	d3 = m.G6
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	N = Fn1968(m, d4, b+4, -2147483647, ah)
	a = m.M
	Fn1910(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if N != 0 {
		goto av
	}
	ae = 1337
	goto d
at:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto w
	}
	dW = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, a7, dX)
	a = m.M
	if dY != 0 {
		goto aw
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	f = a8
	g = 1336
	goto b
w:
	af = Fn1978(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	if af != 0 {
		goto ax
	}
	f = 0
	g = 1336
	goto b
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ax:
	dZ = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = dZ
	L = af
	goto u
au:
	bd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	aG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aG, d6)
	a = m.M
	if O == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = be + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	r = O
	goto t
av:
	aF = 0
	Fn2007(m, N, aF, aF, aF)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	f = bc
	g = 1337
	goto b
ay:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto y
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bf, d8)
	a = m.M
	if d9 != 0 {
		goto aA
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	f = bg
	g = 1339
	goto b
y:
	aH = Fn1978(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if aH != 0 {
		r = aH
		goto t
	}
	f = 0
	g = 1339
	goto b
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ap:
	ef = m.Env.PyObject_GetAttr(m, r, bi)
	a = m.M
	s = ef
	goto aq
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	eg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bn = m.Env.PyObject_IsInstance(m, eg, s)
	a = m.M
	if bn == -1 {
		f = bm
		g = 1339
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if bn != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = m.Env.PyObject_Repr(m, ei)
	a = m.M
	if ai != 0 {
		goto aC
	}
	f = bq
	g = 1342
	goto b
aB:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[3])))
	ep = m.Env.PyObject_GetOptionalAttr(m, en, eo, b)
	a = m.M
	if ep != 0 {
		goto aD
	}
	eq = m.G30
	bs = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bs {
		goto aE
	}
	er = m.G30
	*(*int32)(unsafe.Add(a, uint32(er))) = bs + 1
aE:
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	t = bt
	P = 0
g:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if P != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Q = m.Env.PyObject_Repr(m, ev)
	a = m.M
	if Q != 0 {
		goto aG
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	f = bA
	g = 1346
	goto b
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[17])))
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	el = m.G17
	if ek == el {
		H = ai
		goto p
	}
	br = Fn2310(m, ai, ej)
	a = m.M
	if br != 0 {
		H = br
		goto p
	}
	d = 0
	e = 1342
	goto a
aD:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bu = 1344
	if h == 0 {
		d = 0
		e = bu
		goto a
	}
	bv = m.G31
	aI = base.B2i32(h == bv)
	if h == bv {
		t = h
		P = aI
		goto g
	}
	es = m.G30
	if h == es {
		t = h
		P = aI
		goto g
	}
	et = m.G5
	if h == et {
		t = h
		P = aI
		goto g
	}
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bx < bw {
		d = bw
		e = bu
		goto a
	}
	t = h
	P = bx
	goto g
aF:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bB + 1
aH:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aL = m.Env.PyObject_VectorcallMethod(m, eA, b, int32(-2147483647), aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if aL != 0 {
		goto aI
	}
	d = aK
	e = 1348
	goto a
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[17])))
	ex = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ey = m.G17
	if ex == ey {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
		B = Q
		goto q
	}
	aJ = Fn2310(m, Q, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ != 0 {
		B = aJ
		goto q
	}
	f = 0
	g = 1346
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[0])))
	aM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	eC = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aM, eC)
	a = m.M
	if R == bE {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	u = R
aL:
	eG = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[6])))
	eH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bK == 0 {
		goto aM
	}
	eI = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	i = eI
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto aO
	}
	f = 0
	g = 1349
	goto b
aJ:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto D
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bH, eE)
	a = m.M
	if eF != 0 {
		goto aP
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	d = bI
	e = 1349
	goto a
D:
	aN = Fn1978(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	if aN != 0 {
		u = aN
		goto aL
	}
	d = 0
	e = 1349
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aM:
	eJ = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	i = eJ
	goto aN
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	eK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eL = m.G43
	if eK == eL {
		goto aQ
	}
	S = i
	v = 0
	bR = b | 4
	bS = -2147483642
aR:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	eT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eU
	eV = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	if n == 0 {
		b2 = v
		goto aS
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bT + 1
aT:
	bU = m.Env.PyObject_Vectorcall(m, S, bR, bS, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	if v == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bU != 0 {
		goto aU
	}
	b2 = bZ
aS:
	d = b2
	e = 1349
	goto a
aQ:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bO {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	S = aj
	v = aO
	bR = b
	bS = 7
	goto aR
aU:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eW
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b3 + 1
aX:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	T = m.Env.PyObject_VectorcallMethod(m, eY, b, int32(-2147483647), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if T == 0 {
		f = aP
		g = 1358
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eZ = m.G31
	if U == eZ {
		goto K
	}
	e0 = m.G30
	if U == e0 {
		goto K
	}
	e1 = m.G5
	if U != e1 {
		goto aY
	}
K:
	e2 = m.G31
	ca = base.B2i32(U == e2)
aZ:
	if ca == 0 {
		goto c
	}
	aQ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19])))
	cb = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20])))
	o = Fn1955(m, e4, b, cb, e5, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if o != 0 {
		goto a0
	}
	d = 0
	e = 1362
	goto a
aY:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if b8 <= b9 {
		ca = b9
		goto aZ
	}
	d = b8
	e = 1361
	goto a
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cy + 1
a1:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	cz = 0
	X = m.Env.PyObject_VectorcallMethod(m, fz, b, int32(-2147483646), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if X != 0 {
		goto a2
	}
	d = cz
	e = 1371
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[18])))
	p = Fn1961(m, o, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	if p == 0 {
		ay = o
		az = 0
		aA = 1362
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto N
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fa = m.Env.PyObject_IsInstance(m, e8, e9)
	a = m.M
	switch fa + 1 {
	case 0:
		d = aR
		e = 1363
		goto a
	case 1:
		goto c
	default:
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[21])))
	fe = m.G5
	x = Fn2262(m, fc, fd, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	if x == 0 {
		d = aR
		e = 1364
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ff = m.G5
	if x == ff {
		goto c
	}
	fg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[22])))
	fh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if ci == 0 {
		goto a4
	}
	fi = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, x, ch)
	a = m.M
	k = fi
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if k != 0 {
		goto a6
	}
	d = 0
	e = 1366
	goto a
a4:
	fj = m.Env.PyObject_GetAttr(m, x, ch)
	a = m.M
	k = fj
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fk = m.G31
	if k == fk {
		goto O
	}
	fl = m.G30
	if k == fl {
		goto O
	}
	fm = m.G5
	if k != fm {
		goto a7
	}
O:
	fn = m.G31
	cl = base.B2i32(k == fn)
a8:
	if cl == 0 {
		goto c
	}
	fo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[23])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cn == 0 {
		goto a9
	}
	fq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aS, cm)
	a = m.M
	j = fq
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	co = 1368
	if j != 0 {
		goto bb
	}
	d = 0
	e = co
	goto a
a7:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cj <= ck {
		cl = ck
		goto a8
	}
	d = cj
	e = 1367
	goto a
a9:
	fr = m.Env.PyObject_GetAttr(m, aS, cm)
	a = m.M
	j = fr
	goto ba
bb:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cp + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	aT = 0
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[24])))
	V = m.Env.PyObject_VectorcallMethod(m, fu, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	Fn1910(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	if V == cs {
		d = aT
		e = co
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cv + 1
bd:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[25])))
	W = m.Env.PyObject_VectorcallMethod(m, fw, b, int32(-2147483647), al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	Fn1910(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	if W == 0 {
		d = al
		e = 1369
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
be:
	fA = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[10])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cG == 0 {
		goto bf
	}
	fC = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, aU, cF)
	a = m.M
	z = fC
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	cH = 1372
	if z != 0 {
		goto bh
	}
	f = 0
	g = cH
	goto b
bf:
	fD = m.Env.PyObject_GetAttr(m, aU, cF)
	a = m.M
	z = fD
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	fE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	aV = 0
	aW = m.Env.PyObject_VectorcallMethod(m, fG, b, int32(-2147483645), aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	Fn1910(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto S
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	if aW == cK {
		f = aV
		g = cH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL + 1
bi:
	fH = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[26])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cN == 0 {
		goto bj
	}
	fJ = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, aX, cM)
	a = m.M
	A = fJ
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	cO = 1373
	if A != 0 {
		goto bl
	}
	d = 0
	e = cO
	goto a
bj:
	fK = m.Env.PyObject_GetAttr(m, aX, cM)
	a = m.M
	A = fK
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	aY = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, fM, b, int32(-2147483646), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	Fn1910(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	if aZ == cR {
		d = aY
		e = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn1956(m, l1, b+60, b+56, b+52)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cS = Fn2298(m, l0, fN, b+76)
	a = m.M
	if cS == 1 {
		goto ak
	}
	if cS != 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = fO
	goto s
an:
	fS = m.Env.PyObject_GetAttr(m, a1, c4)
	a = m.M
	ao = fS
	goto ao
am:
	c6 = m.G1
	Fn1958(m, c6+21230, 1376, c6+1003)
	a = m.M
	Fn1959(m, l1, b+68, b+64, b+72)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7 + 1
bm:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[27])))
	aq = m.Env.PyObject_VectorcallMethod(m, fX, b, int32(-2147483647), c8)
	a = m.M
	Fn1910(m, ap)
	a = m.M
	if aq == 0 {
		ab = 1378
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = db + 1
bn:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[28])))
	as = m.Env.PyObject_VectorcallMethod(m, fZ, b, int32(-2147483647), dc)
	a = m.M
	Fn1910(m, ar)
	a = m.M
	if as == 0 {
		ab = 1379
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = df + 1
bo:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[28])))
	au = m.Env.PyObject_VectorcallMethod(m, f1, b, int32(-2147483647), dg)
	a = m.M
	Fn1910(m, at)
	a = m.M
	if au == 0 {
		ab = 1380
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	f2 = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dj {
		goto bp
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = dj + 1
bp:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f4
	dk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	f5 = m.Env.PyThreadState_Get(m)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2003(m, f5, f6, f7, f8)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	ab = 1382
	goto f
aj:
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto Z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	G = Fn1968(m, gj, b+48, -2147483647, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	Fn1910(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto aa
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	ds = 1345
	if G == 0 {
		d = F
		e = ds
		goto a
	}
	av = 0
	Fn2007(m, G, av, av, av)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto ab
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = av
	e = ds
	goto a
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto ac
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	J = Fn1968(m, gn, b+4, -2147483647, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	Fn1910(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ad
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dz
	dA = 1340
	if J == dz {
		d = ad
		e = dA
		goto a
	}
	aw = 0
	Fn2007(m, J, aw, aw, aw)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = aw
	e = dA
	goto a
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, eo, b, aG, ab, bm, aH, bn, aI, bo, aJ, bp, aK, bq, aL, br int32
	var aM, ep, eq, aN, bs, aO, bt, aP, bu, aQ, bv, aR, bw, ac, er, es int32
	var et, aS, eu, ev, bx, aT, by, aU, ew, bz, bA, aV, E, F, ex, ey int32
	var ez, eA, bB, aW, aX, bC, aY, c, bD, eB, eC, bE, eD, aZ, eE, O int32
	var bF, bG, eF, eG, eH, bH, bI, n, eI, eJ, a0, a1, bJ, bK, bL, bM int32
	var bN, P, G, bO, bP, e, bQ, bR, bS, bT, a2, eK, bU, bV, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, ad, eW, a3, ae, bW, y, eX int32
	var eY, o, bX, bY, bZ, af, b0, eZ, e0, b1, b2, b3, e1, b4, e2, a4 int32
	var e3, Q, b5, b6, e4, e5, e6, b7, p, e7, b8, e8, b9, e9, fa, C int32
	var ca, cb, cc, cd, ce, cf, fb, ag, fc, j, cg, ch, fd, fe, ff, ci int32
	var cj, ck, fg, fh, fi, cl, q, fj, fk, a5, a6, cm, cn, co, cp, cq int32
	var H, R, cr, cs, f, ct, cu, cv, cw, a7, fl, cx, cy, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, ah, fx, a8, ai, cz, z, fy, fz int32
	var r, cA, cB, cC, aj, cD, fA, fB, cE, cF, s, fC, fD, a9, ba, cG int32
	var cH, cI, cJ, cK, I, S, cL, cM, g, cN, cO, cP, cQ, bb, fE, cR int32
	var cS, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, ak, fQ, bc, al int32
	var cT, A, fR, fS, t, cU, cV, cW, am, cX, fT, fU, cY, cZ, fV, c0 int32
	var fW, bd, fX, T, c1, c2, fY, fZ, f0, c3, u, f1, f2, be, bf, c4 int32
	var c5, c6, c7, c8, J, U, c9, da, h, db, dc, dd, de, bg, f3, df int32
	var dg, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, an, gf, bh, ao int32
	var dh, B, gg, gh, v, di, dj, dk, ap, dl, gi, gj, dm, dn, do, dp int32
	var gk, bi, gl, V, dq, dr, gm, gn, gp, ds, w, gq, dt, gr, du, gs int32
	var gt, i, dv, dw, gu, gv, W, gw, gx, bj, bk, dx, dy, dz, dA, X int32
	var K, dB, dC, dD, aq, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, ar, as, dS, dT, L, N, dU, dV, k, l, dW, dX, at int32
	var au, x, dY, d, dZ, Y, d0, d1, D, av, d2, d3, aw, d4, d5, ax int32
	var d6, d7, ay, d8, d9, az, ea, eb, Z, aA, gy, gz, gA, aB, ec, ed int32
	var aC, ee, ef, aD, eg, eh, aE, ei, ej, aF, ek, el, em, aa int32
	var en, gB, gC, gD int64
	_, _ = et, gA
	bl = 0
	eo = m.G0
	b = eo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	aG = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	if l3 == bl {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto f
	}
	if ab == 0 {
		goto G
	}
	bm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aH
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 19347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 24710
	er = m.G10
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, ac+98279, b)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		goto m
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eg {
		goto n
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eh
	if eh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	em = m.G1
	Fn1958(m, em+19313, 1746, em+1003)
	a = m.M
	aa = 0
h:
	m.G0 = b + 128
	return aa
f:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 19347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 24710
	gy = m.G10
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, aA+98279, b+32)
	a = m.M
	goto f
aK:
	Z = F + 2
	goto e
aL:
	Z = F + 3
	goto e
i:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
aN:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eB))) = aY
	eC = m.G5
	if bC == eC {
		goto j
	}
	bE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[0])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[32])))
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aZ, eE)
	a = m.M
	if O == 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		n = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
	n = O
L:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = m.G43
	if eI == eJ {
		goto aP
	}
	bN = b + 68
	P = n
	G = 0
	bO = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bP = 0
	e = Fn1968(m, P, bN, bO, bP)
	a = m.M
	if G == bP {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	if e == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = m.G17
	if a2 != eK {
		goto aR
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if bU <= 1073741823 {
		goto aS
	}
	y = e
s:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[33])))
	o = m.Env.PyUnicode_Concat(m, eY, y)
	a = m.M
	if o != 0 {
		goto aT
	}
	k = y
	l = 1749
c:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		x = l
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		x = l
		goto b
	}
	at = k
	au = l
t:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	x = au
b:
	dY = m.G1
	Fn1958(m, dY+19313, x, dY+1003)
	a = m.M
aU:
	Y = 0
N:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		D = Y
		goto u
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		D = Y
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = Y
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto v
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw == 0 {
		goto w
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto w
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9
	if d9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az == 0 {
		aa = D
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ea {
		aa = D
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eb
	if eb != 0 {
		aa = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = D
	goto h
O:
	bx = (1 - l2) & 3
	if bx == 0 {
		aV = l2
		goto aV
	}
	aT = b + 96 + l2<<2
	by = bx
	aU = l2
aW:
	ew = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ew == 0 {
		Z = aU
		goto e
	}
	bz = aU + 1
	bA = by + -1
	if bA != 0 {
		aT = aT + 4
		by = bA
		aU = bz
		goto aW
	}
	aV = bz
aV:
	if uint32(l2+-2) < 3 {
		goto i
	}
	E = b + 96 + aV<<2
	F = aV
aX:
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if ex == 0 {
		Z = F
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ey != 0 {
		goto aY
	}
	Z = F + 1
	goto e
aH:
	aS = 0
	eu = m.G1
	ev = Fn2256(m, l3, bm, b+64, aS, b+96, l2, ab, eu+19347, aS)
	a = m.M
	if ev < aS {
		goto f
	}
	goto O
G:
	if l2 != 5 {
		goto aJ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bw + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	goto i
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = 0
	ep = m.G1
	eq = Fn2256(m, l3, bm, b+64, aM, b+96, l2, ab, ep+19347, aM)
	a = m.M
	if eq < aM {
		goto f
	}
	if 4 < uint32(l2) {
		goto i
	}
	goto O
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	goto H
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bp {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	goto I
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	goto J
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	goto K
aY:
	ez = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ez == 0 {
		goto aK
	}
	eA = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if eA == 0 {
		goto aL
	}
	bB = F + 4
	if bB != 5 {
		E = E + 16
		F = bB
		goto aX
	}
	goto i
a:
	dZ = m.G1
	Fn1958(m, dZ+19313, d, dZ+1003)
	a = m.M
	goto aU
r:
	d = 1749
	goto a
k:
	dU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dU {
		x = N
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dV
	if dV == 0 {
		at = L
		au = N
		goto t
	}
	x = N
	goto b
j:
	e1 = m.G5
	if aX == e1 {
		goto l
	}
	b4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[0])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[34])))
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e2, a4, e3)
	a = m.M
	if Q == 0 {
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		p = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5 + 1
	p = Q
P:
	e7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[35])))
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if b9 == 0 {
		goto ba
	}
	e9 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, p, b8)
	a = m.M
	C = e9
bb:
	if C != 0 {
		goto bc
	}
	L = p
	N = 1750
	goto k
aM:
	bI = m.G1
	Fn1958(m, bI+19313, 1747, bI+1003)
	a = m.M
	D = 0
	goto u
aO:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto bd
	}
	eF = m.G11
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bG, eG)
	a = m.M
	if eH == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	bH = Fn1978(m, aZ)
	a = m.M
	if bH != 0 {
		n = bH
		goto L
	}
	goto r
aP:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bJ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bJ + 1
be:
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
bf:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bN = b + 64
	P = a0
	G = a1
	bO = 2
	goto aQ
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto j
S:
	L = b1
	N = 1749
	goto k
T:
	if 1073741823 < a3 {
		y = ae
		goto s
	}
	bW = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		y = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = ae
	goto s
aR:
	eL = m.G36
	if a2 != eL {
		goto bg
	}
	eM = m.G36
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ad = eO
U:
	if ad == 0 {
		b1 = e
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = eW
	ae = ad
	goto T
aS:
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	a3 = bV
	ae = e
	goto T
bg:
	eP = m.G35
	if a2 == eP {
		eQ = m.G35
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ad = eS
		goto U
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[17])))
	eV = m.Env.PyObject_Format(m, e, eU)
	a = m.M
	ad = eV
	goto U
aT:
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
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ <= af {
		goto W
	}
	if af <= bZ>>1 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b0 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eZ+af<<2))) = o
	goto R
W:
	e0 = m.Env.PyList_Append(m, c, o)
	a = m.M
	if e0 != -1 {
		goto R
	}
	b1 = o
	goto S
X:
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		x = as
		goto b
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT == 0 {
		at = ar
		au = as
		goto t
	}
	x = as
	goto b
d:
	dp = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[0])))
	bi = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[36])))
	gl = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bi, gl)
	a = m.M
	if V == 0 {
		goto bi
	}
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dq {
		w = V
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dq + 1
	w = V
Y:
	gq = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[37])))
	gr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if du == 0 {
		goto bj
	}
	gs = m.T0[du].(func(*base.Module, int32, int32) int32)(m, w, dt)
	a = m.M
	i = gs
bk:
	if i != 0 {
		goto bl
	}
	L = w
	N = 1757
	goto k
Z:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto d
l:
	fV = m.G5
	if aW == fV {
		goto d
	}
	c0 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[0])))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[32])))
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bd, fX)
	a = m.M
	if T == 0 {
		goto bm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		u = T
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c1 + 1
	u = T
aa:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f2 = m.G43
	if f1 == f2 {
		goto bn
	}
	c8 = b + 68
	J = 0
	U = u
	c9 = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	da = 0
	h = Fn1968(m, U, c8, c9, da)
	a = m.M
	if J == da {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto z
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	if h != 0 {
		goto bp
	}
	d = 1756
	goto a
a9:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto ac
	}
	e4 = m.G11
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, b6, e5)
	a = m.M
	if e6 != 0 {
		goto bq
	}
	d = 1750
	goto a
ac:
	b7 = Fn1978(m, a4)
	a = m.M
	if b7 != 0 {
		p = b7
		goto P
	}
	d = 1750
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ba:
	fa = m.Env.PyObject_GetAttr(m, p, b8)
	a = m.M
	C = fa
	goto bb
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	cc = Fn2264(m, aW, C)
	a = m.M
	if !(0 <= cc) {
		k = C
		l = 1750
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	cf = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[0])))
	ag = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[32])))
	fc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, fb, ag, fc)
	a = m.M
	if cc == 0 {
		goto br
	}
	if j == 0 {
		goto bs
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		s = j
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cg + 1
	s = j
af:
	fC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fD = m.G43
	if fC == fD {
		goto bt
	}
	cK = b + 68
	I = 0
	S = s
	cL = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cM = 0
	g = Fn1968(m, S, cK, cL, cM)
	a = m.M
	if I == cM {
		goto A
	}
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if g != 0 {
		goto bv
	}
	d = 1751
	goto a
br:
	if j == 0 {
		goto bw
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		q = j
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cj + 1
	q = j
ah:
	fj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fk = m.G43
	if fj == fk {
		goto bx
	}
	cq = b + 68
	H = 0
	R = q
	cr = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	cs = 0
	f = Fn1968(m, R, cq, cr, cs)
	a = m.M
	if H == cs {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	if f != 0 {
		goto bz
	}
	d = 1754
	goto a
bs:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto aj
	}
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, ch, fe)
	a = m.M
	if ff != 0 {
		goto bA
	}
	d = 1751
	goto a
aj:
	ci = Fn1978(m, ag)
	a = m.M
	if ci != 0 {
		s = ci
		goto af
	}
	d = 1751
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bw:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto ak
	}
	fg = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, ck, fh)
	a = m.M
	if fi != 0 {
		goto bB
	}
	d = 1754
	goto a
ak:
	cl = Fn1978(m, ag)
	a = m.M
	if cl != 0 {
		q = cl
		goto ah
	}
	d = 1754
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bx:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cm {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cm + 1
bC:
	cn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cn + 1
bD:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto al
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	cq = b + 64
	H = a6
	R = a5
	cr = 2
	goto by
bz:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G17
	if a7 != fl {
		goto bE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if cx <= 1073741823 {
		goto bF
	}
	z = f
C:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[38])))
	r = m.Env.PyUnicode_Concat(m, fz, z)
	a = m.M
	if r != 0 {
		goto bG
	}
	L = z
	N = 1754
	goto k
am:
	if 1073741823 < a8 {
		z = ai
		goto C
	}
	cz = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		z = ai
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = ai
	goto C
bE:
	fm = m.G36
	if a7 != fm {
		goto bH
	}
	fn = m.G36
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
	fp = m.T0[fo].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ah = fp
an:
	if ah != 0 {
		goto bI
	}
	k = f
	l = 1754
	goto c
bF:
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	a8 = cy
	ai = f
	goto am
bH:
	fq = m.G35
	if a7 == fq {
		fr = m.G35
		fs = *(*int32)(unsafe.Add(a, uint32(fr)+44))
		ft = m.T0[fs].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ah = ft
		goto an
	}
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[17])))
	fw = m.Env.PyObject_Format(m, f, fv)
	a = m.M
	ah = fw
	goto an
bI:
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = fx
	ai = ah
	goto am
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto ao
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cC <= aj {
		goto ap
	}
	if aj <= cC>>1 {
		goto ap
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cD + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+aj<<2))) = r
bK:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto l
ap:
	fB = m.Env.PyList_Append(m, c, r)
	a = m.M
	if fB != -1 {
		goto bK
	}
	k = r
	l = 1754
	goto c
bt:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cG + 1
bL:
	cH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cH + 1
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto aq
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	cK = b + 64
	I = ba
	S = a9
	cL = 2
	goto bu
bv:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fE = m.G17
	if bb != fE {
		goto bN
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if cR <= 1073741823 {
		goto bO
	}
	A = g
D:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[39])))
	t = m.Env.PyUnicode_Concat(m, fS, A)
	a = m.M
	if t != 0 {
		goto bP
	}
	ar = A
	as = 1751
	goto X
ar:
	if 1073741823 < bc {
		A = al
		goto D
	}
	cT = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		A = al
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	A = al
	goto D
bN:
	fF = m.G36
	if bb != fF {
		goto bQ
	}
	fG = m.G36
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+44))
	fI = m.T0[fH].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ak = fI
as:
	if ak != 0 {
		goto bR
	}
	k = g
	l = 1751
	goto c
bO:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	bc = cS
	al = g
	goto ar
bQ:
	fJ = m.G35
	if bb == fJ {
		fK = m.G35
		fL = *(*int32)(unsafe.Add(a, uint32(fK)+44))
		fM = m.T0[fL].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ak = fM
		goto as
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[17])))
	fP = m.Env.PyObject_Format(m, g, fO)
	a = m.M
	ak = fP
	goto as
bR:
	fQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = fQ
	al = ak
	goto ar
bP:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW <= am {
		goto au
	}
	if am <= cW>>1 {
		goto au
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cX + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am + 1
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fT+am<<2))) = t
bT:
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cZ
	if cZ != 0 {
		goto d
	}
	do = t
	goto Z
au:
	fU = m.Env.PyList_Append(m, c, t)
	a = m.M
	if fU != -1 {
		goto bT
	}
	k = t
	l = 1751
	goto c
bm:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto av
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, c2, fZ)
	a = m.M
	if f0 != 0 {
		goto bU
	}
	d = 1756
	goto a
av:
	c3 = Fn1978(m, bd)
	a = m.M
	if c3 != 0 {
		u = c3
		goto aa
	}
	d = 1756
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bn:
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c4 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c4 + 1
bV:
	c5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c5 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c5 + 1
bW:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto aw
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	c8 = b + 64
	J = bf
	U = be
	c9 = 2
	goto bo
bp:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f3 = m.G17
	if bg != f3 {
		goto bX
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if df <= 1073741823 {
		goto bY
	}
	B = h
E:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[40])))
	v = m.Env.PyUnicode_Concat(m, gh, B)
	a = m.M
	if v != 0 {
		goto bZ
	}
	ar = B
	as = 1756
	goto X
ax:
	if 1073741823 < bh {
		B = ao
		goto E
	}
	dh = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		B = ao
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = ao
	goto E
bX:
	f4 = m.G36
	if bg != f4 {
		goto b0
	}
	f5 = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+44))
	f7 = m.T0[f6].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	an = f7
ay:
	if an != 0 {
		goto b1
	}
	k = h
	l = 1756
	goto c
bY:
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	bh = dg
	ao = h
	goto ax
b0:
	f8 = m.G35
	if bg == f8 {
		f9 = m.G35
		ga = *(*int32)(unsafe.Add(a, uint32(f9)+44))
		gb = m.T0[ga].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		an = gb
		goto ay
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[17])))
	ge = m.Env.PyObject_Format(m, h, gd)
	a = m.M
	an = ge
	goto ay
b1:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = gf
	ao = an
	goto ax
bZ:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto az
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dk <= ap {
		goto aA
	}
	if ap <= dk>>1 {
		goto aA
	}
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dl {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dl + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap + 1
	gi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+ap<<2))) = v
b3:
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dm {
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	if dn != 0 {
		goto d
	}
	do = v
	goto Z
aA:
	gj = m.Env.PyList_Append(m, c, v)
	a = m.M
	if gj != -1 {
		goto b3
	}
	k = v
	l = 1756
	goto c
bi:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aB
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, dr, gn)
	a = m.M
	if gp != 0 {
		goto b4
	}
	d = 1757
	goto a
aB:
	ds = Fn1978(m, bi)
	a = m.M
	if ds != 0 {
		w = ds
		goto Y
	}
	d = 1757
	goto a
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bj:
	gt = m.Env.PyObject_GetAttr(m, w, dt)
	a = m.M
	i = gt
	goto bk
bl:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto aC
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[41])))
	W = m.Env.PyUnicode_Join(m, gv, c)
	a = m.M
	if W == 0 {
		goto b5
	}
	gw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gx = m.G43
	if gw == gx {
		goto b6
	}
	X = i
	K = 0
	dB = b + 68
	dC = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dD = 0
	aq = Fn1968(m, X, dB, dC, dD)
	a = m.M
	if K == dD {
		goto F
	}
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto F
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	if aq != 0 {
		goto b8
	}
	d = 1757
	goto a
b5:
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		x = 1757
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dQ
	dR = 1757
	if dQ != 0 {
		x = dR
		goto b
	}
	at = i
	au = dR
	goto t
b6:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dx {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dx + 1
b9:
	dy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dy {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dy + 1
ca:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto aF
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	X = bj
	K = bk
	dB = b + 64
	dC = 2
	goto b7
b8:
	dK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dK {
		goto aG
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL
	if dL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	dM = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < dN {
		Y = dM
		goto N
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = dN + 1
	Y = dO
	goto N
}
func Fn3998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, f2, b, ci, cj, t, by, f3, bz, bA, ck, bB, cl, bC, cm, cn int32
	var co, f4, f5, cp, f6, cq, f7, cr, aU, cs, ct, bD, bE, f8, bF, bG int32
	var H, I, f9, ga, gb, gc, cu, bH, cv, bI, cw, bJ, cx, gd, cy, ge int32
	var cz, aV, g, cA, gf, bK, cB, gg, gh, aW, cC, cD, aX, gi, gj, gk int32
	var cE, cF, cG, gl, bL, gm, ae, cH, cI, gn, gp, gq, cJ, p, gr, cK int32
	var gs, cL, gt, gu, q, v, cM, cN, gv, gw, bM, bN, cO, cP, cQ, cR int32
	var J, w, cS, cT, gx, x, cU, c, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, y, gy, c4, gz, c5, gA, gB, n, bO, c6, c7, bP, gC, gD, o int32
	var c8, bQ, c9, da, db, dc, gE, gF, aY, h, dd, bR, de, df, dg, gG int32
	var gH, dh, gI, di, gJ, gK, d, gL, dj, dk, gM, bS, gN, af, dl, dm int32
	var gO, gP, gQ, gR, gS, dn, r, gT, do, gU, dp, gV, gW, z, gX, bT int32
	var dq, dr, gY, A, aZ, ds, gZ, dt, g0, g1, g2, g3, a0, du, dv, dw int32
	var dx, dy, dz, dA, dB, g4, bU, dC, dD, B, g5, dE, g6, dF, g7, g8 int32
	var i, g9, dG, ha, dH, hb, hc, e, K, dI, hd, he, dJ, dK, a1, dL int32
	var hf, dM, bV, dN, dO, ag, hg, hh, hi, hj, bW, dP, dQ, dR, hk, hl int32
	var hm, a2, dS, bX, dT, dU, bY, dV, ah, ai, dW, dX, l, dY, dZ, hn int32
	var bZ, u, aj, d0, ho, hp, d1, d2, d3, d4, d5, d6, k, f, hq, d7 int32
	var hr, d8, hs, ht, j, d9, ea, hu, b0, hv, ak, eb, ec, hw, hx, hy int32
	var ed, s, hz, ee, hA, ef, hB, hC, C, eg, eh, ei, L, ej, ek, D int32
	var el, em, hD, hE, a3, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, hF, hG, a4, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, al, am, an, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var hH, eY, eZ, hI, hJ, hK, ao, e0, b1, b2, e1, ap, aq, ar, as, at int32
	var au, av, E, e2, e3, e4, a5, e5, e6, N, O, P, e7, e8, e9, fa int32
	var fb, fc, fd, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, fe, ff, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, Q, R, S, T, U, V, W, X, Y, fg, fh, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, bg, bh, bi, bj, bk, bl, bm, bn, fi, fj, aN int32
	var aO, aP, aQ, bo, aR, F, fk, fl, fm, fn, cd, fo, fp, fq, hL, ce int32
	var fr, fs, cf, ft, fu, fv, fw, Z, aa, ab, ac, ad, fx, fy, fz, fA int32
	var fB, fC, fD, fE, cg, fF, G, bp, fG, fH, bq, fI, fJ, br, fK, fL int32
	var bs, fM, fN, fO, fP, aS, bt, hM, hN, hO, bu, fQ, fR, bv, fS, fT int32
	var bw, fU, fV, bx, fW, fX, fY, fZ, f0, aT int32
	var f1, hP, hQ int64
	_, _, _, _, _ = gk, hj, hm, hK, hO
	ch = 0
	f2 = m.G0
	b = f2 - 160
	m.G0 = b
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f1
	ci = 3
	if ci < l2 {
		goto ay
	}
	cj = ci
az:
	t = m.Env.PyTuple_FromArray(m, l1+12, cj+-3)
	a = m.M
	if t == 0 {
		aT = ch
		goto d
	}
	by = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f3
	hP = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hQ
	if l3 == 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto E
	}
	if bz == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ck {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ck + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cm + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
aA:
	cn = 3
	if l2 < cn {
		goto aG
	}
	co = cn
aH:
	f4 = m.G1
	f5 = Fn3958(m, l3, l1+l2<<2, b+128, b+112, co, bz, f4+35476)
	a = m.M
	if f5 < 0 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cp != 0 {
		aU = cp
		goto aI
	}
	f6 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < cq {
		goto aJ
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = cq + 1
aJ:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	aU = cr
aI:
	if 2 < l2 {
		aV = aU
		goto e
	}
	cs = 3
	ct = l2 & cs
	if ct == cs {
		bG = l2
		goto aK
	}
	bD = b + 112 + l2<<2
	bE = 0
aL:
	f8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if f8 == 0 {
		goto aM
	}
	bF = bE + 1
	if ct^bF != 3 {
		bD = bD + 4
		bE = bF
		goto aL
	}
	bG = l2 + bF
aK:
	if uint32(l2) < 3 {
		aV = aU
		goto e
	}
	H = bG
	I = b + 112 + bG<<2
aN:
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f9 == 0 {
		aS = H
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ga != 0 {
		goto aO
	}
	aS = H + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt + 35476
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt + 24710
	hM = m.G10
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, bt+98279, b+80)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bu == 0 {
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fQ {
		goto g
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fR
	if fR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fS {
		goto j
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fT
	if fT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == 0 {
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fU {
		goto k
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fV
	if fV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bx == 0 {
		goto l
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fY {
		goto F
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fZ
	if fZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	f0 = m.G1
	Fn3792(m, f0+35430, 281, f0+969)
	a = m.M
	aT = ch
d:
	m.G0 = b + 160
	return aT
ay:
	cj = l2
	goto az
aP:
	aS = H + 2
	goto f
aQ:
	aS = H + 3
	goto f
aM:
	aS = l2 + bE
	goto f
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == 0 {
		goto o
	}
	fK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fK {
		goto o
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fL
	if fL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bs == 0 {
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		goto p
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
p:
	fO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fO {
		aT = G
		goto d
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fP
	if fP != 0 {
		aT = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aT = G
	goto d
q:
	fF = m.G1
	Fn3792(m, fF+35430, cg, fF+969)
	a = m.M
	G = 0
	goto a
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	cG = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[45])))
	bL = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[46])))
	gm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bL, gm)
	a = m.M
	if ae == 0 {
		goto aS
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		p = ae
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH + 1
	p = ae
H:
	gr = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[47])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cL == 0 {
		goto aT
	}
	gt = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, p, cK)
	a = m.M
	q = gt
aU:
	if q != 0 {
		goto aV
	}
	v = 0
	Q = v
	R = v
	S = p
	T = v
	U = v
	V = v
	W = 283
	X = v
	Y = v
r:
	fg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fg {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aF = Q
	aG = R
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
s:
	if aF == 0 {
		aN = aG
		aO = aH
		aP = aI
		aQ = aJ
		bo = aK
		aR = aL
		F = aM
		goto t
	}
	bg = aF
	bh = aG
	bi = aH
	bj = aI
	bk = aJ
	bl = aK
	bm = aL
	bn = aM
aW:
	fi = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fi {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fj
	if fj != 0 {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = bh
	aO = bi
	aP = bj
	aQ = bk
	bo = bl
	aR = bm
	F = bn
t:
	if F == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	fm = m.G1
	Fn3792(m, fm+35430, bo, fm+969)
	a = m.M
	if aO == 0 {
		goto aX
	}
	fn = aQ
	cd = aO
	fo = aP
	fp = aN
	fq = aR
aY:
	hL = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = hL
	fr = 0
	fs = fn
	cf = cd
	ft = fo
	fu = fp
	fv = fq
aZ:
	if 1073741823 < ce {
		goto I
	}
	fw = ce + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fw
	if fw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
I:
	Z = fu
	aa = fr
	ab = ft
	ac = fs
	ad = fv
J:
	if ab == 0 {
		goto v
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fx {
		goto v
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fy
	if fy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto w
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fB {
		goto x
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fC
	if fC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		G = aa
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fD {
		G = aa
		goto a
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fE
	if fE != 0 {
		G = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = aa
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 35476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 24710
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, aX+98279, b)
	a = m.M
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cA + 1
a1:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cB
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	aW = m.Env.PyObject_VectorcallMethod(m, gh, b+128, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto K
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if aW != 0 {
		goto aR
	}
	cg = 282
	goto q
D:
	if l2 < 3 {
		goto a0
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cw + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cx + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	gd = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < cy {
		goto a5
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = cy + 1
a5:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	aV = cz
	goto e
aG:
	co = l2
	goto aH
aO:
	gb = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gb == 0 {
		goto aP
	}
	gc = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gc == 0 {
		goto aQ
	}
	cu = H + 4
	if cu != 3 {
		H = cu
		I = I + 16
		goto aN
	}
	aV = aU
	goto e
aS:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto L
	}
	gn = m.G11
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cI, gp)
	a = m.M
	if gq != 0 {
		goto a6
	}
	cg = 283
	goto q
L:
	cJ = Fn3813(m, bL)
	a = m.M
	if cJ != 0 {
		p = cJ
		goto H
	}
	cg = 283
	goto q
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aT:
	gu = m.Env.PyObject_GetAttr(m, p, cK)
	a = m.M
	q = gu
	goto aU
aX:
	Z = aN
	aa = 0
	ab = aP
	ac = aQ
	ad = aR
	goto J
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto M
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	gv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gw = m.G43
	if gv == gw {
		goto a7
	}
	J = q
	w = 0
	cS = b + 128 | 4
	cT = -2147483645
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	gx = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[49])))
	if x == 0 {
		c2 = J
		c3 = w
		goto a9
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cU + 1
ba:
	c = m.Env.PyObject_Vectorcall(m, J, cS, cT, x)
	a = m.M
	if w == 0 {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if c != 0 {
		goto bb
	}
	c1 = 0
	c2 = c1
	c3 = c1
a9:
	y = 0
	b3 = c2
	b4 = y
	b5 = y
	b6 = c3
	b7 = y
	b8 = y
	b9 = y
	ca = 283
	cb = y
	cc = y
bc:
	if b6 == 0 {
		aw = b3
		ax = b4
		ay = b5
		az = b7
		aA = b8
		aB = b9
		aC = ca
		aD = cb
		aE = cc
		goto z
	}
	a6 = b3
	a7 = b4
	a8 = b5
	a9 = b6
	ba = b7
	bb = b8
	bc = b9
	bd = ca
	be = cb
	bf = cc
bd:
	fe = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fe {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ff
	if ff != 0 {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	az = ba
	aA = bb
	aB = bc
	aC = bd
	aD = be
	aE = bf
z:
	if ay == 0 {
		aF = aw
		aG = ax
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		goto s
	}
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
	V = aB
	W = aC
	X = aD
	Y = aE
	goto r
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cO {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cO + 1
be:
	cP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cP + 1
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto P
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	J = bM
	w = bN
	cS = b + 128
	cT = 4
	goto a8
bb:
	gy = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[50])))
	gz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if c5 == 0 {
		goto bg
	}
	gA = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, g, c4)
	a = m.M
	n = gA
bh:
	bO = 284
	if n != 0 {
		goto bi
	}
	c6 = 0
	N = c6
	O = c6
	P = bO
b:
	e7 = 0
	e8 = N
	e9 = O
	fa = P
	fb = e7
	fc = e7
bj:
	fd = m.G1
	Fn3792(m, fd+35430, fa, fd+969)
	a = m.M
	fn = e8
	cd = c
	fo = e9
	fp = fb
	fq = fc
	goto aY
bg:
	gB = m.Env.PyObject_GetAttr(m, g, c4)
	a = m.M
	n = gB
	goto bh
bi:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c7 + 1
bk:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	o = m.Env.PyObject_VectorcallMethod(m, gD, b+128, int32(-2147483647), bP)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto A
	}
	bQ = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		da = bQ
		goto bl
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9
bl:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if o == 0 {
		N = 0
		O = bP
		P = bO
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dc + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	aY = 0
	h = m.Env.PyObject_VectorcallMethod(m, gF, b+128, int32(-2147483646), aY)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto B
	}
	bR = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		df = bR
		goto bn
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto B
	}
	df = de
bn:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if h == 0 {
		N = aY
		O = 0
		P = bO
		goto b
	}
	gG = m.G5
	if h != gG {
		goto bo
	}
	gH = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[50])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if di == 0 {
		goto bp
	}
	gJ = m.T0[di].(func(*base.Module, int32, int32) int32)(m, g, dh)
	a = m.M
	d = gJ
bq:
	gL = m.G5
	if d == 0 {
		e5 = aY
		e6 = gL
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
br:
	dk = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[45])))
	bS = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[53])))
	gN = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bS, gN)
	a = m.M
	if af == 0 {
		goto bs
	}
	dl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dl {
		r = af
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dl + 1
	r = af
R:
	gT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[54])))
	gU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dp == 0 {
		goto bt
	}
	gV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, r, do)
	a = m.M
	z = gV
bu:
	gX = m.G5
	if z != 0 {
		goto bv
	}
	bT = 0
	Q = d
	R = bT
	S = d
	T = c
	U = gX
	V = bT
	W = 286
	X = bT
	Y = r
	goto r
Q:
	N = e5
	O = e6
	P = 286
	goto b
S:
	a5 = 0
	Q = d
	R = a5
	S = d
	T = c
	U = e4
	V = a5
	W = 286
	X = a5
	Y = a5
	goto r
c:
	e2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e2 {
		goto T
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e3
	if e3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	b3 = 0
	b4 = ap
	b5 = aq
	b6 = ar
	b7 = c
	b8 = h
	b9 = as
	ca = at
	cb = au
	cc = av
	goto bc
C:
	e1 = 0
	bg = e
	bh = e1
	bi = c
	bj = h
	bk = i
	bl = b1
	bm = e1
	bn = b2
	goto aW
U:
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto V
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	hH = Fn3973(m)
	a = m.M
	if hH != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	eY = m.G1
	if u != 0 {
		goto bx
	}
	eZ = 24710
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY + eZ
	hI = m.G25
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, eY+49421, b+64)
	a = m.M
bw:
	ao = 0
	e0 = 289
	if u != 0 {
		ap = ao
		aq = ao
		ar = ao
		as = i
		at = e0
		au = ao
		av = ao
		E = u
		goto c
	}
	N = i
	O = h
	P = e0
	goto b
W:
	e8 = i
	e9 = h
	fa = eU
	fb = k
	fc = f
	goto bj
X:
	eU = 290
	goto W
Y:
	ap = k
	aq = eS
	ar = 0
	as = i
	at = eT
	au = f
	av = j
	E = j
	goto c
Z:
	eS = 0
	eT = 290
	goto Y
aa:
	ap = k
	aq = 0
	ar = eQ
	as = i
	at = eR
	au = f
	av = j
	E = j
	goto c
h:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if eO <= 1073741823 {
		goto bz
	}
	Z = an
	aa = c
	ab = h
	ac = al
	ad = am
	goto J
ab:
	al = eL
	am = eM
	an = eN
	goto h
ac:
	eL = eI
	eM = eK
	eN = eJ
	goto ab
ad:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	eI = eF
	eJ = eG
	eK = eH
	goto ac
bo:
	g5 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[46])))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dF == 0 {
		goto bA
	}
	g7 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, h, dE)
	a = m.M
	i = g7
bB:
	if i != 0 {
		goto bC
	}
	N = aY
	O = h
	P = 289
	goto b
bp:
	gK = m.Env.PyObject_GetAttr(m, g, dh)
	a = m.M
	d = gK
	goto bq
bs:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bD
	}
	gO = m.G11
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.G5
	gR = m.Env.PyErr_GivenExceptionMatches(m, dm, gP)
	a = m.M
	if gR == 0 {
		e4 = gQ
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	gS = m.G5
	dn = Fn3813(m, bS)
	a = m.M
	if dn == 0 {
		e4 = gS
		goto S
	}
	r = dn
	goto R
bt:
	gW = m.Env.PyObject_GetAttr(m, r, do)
	a = m.M
	z = gW
	goto bu
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	gY = m.G5
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		aZ = 0
		a6 = d
		a7 = aZ
		a8 = d
		a9 = z
		ba = c
		bb = gY
		bc = aZ
		bd = 287
		be = aZ
		bf = aZ
		goto bd
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c
	gZ = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < dt {
		goto bF
	}
	g0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g0))) = dt + 1
bF:
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	a0 = m.Env.PyObject_VectorcallMethod(m, g3, b+128, int32(-2147483644), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto af
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dv
	if dv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto ag
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto ah
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ai
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	g4 = m.G5
	if a0 == 0 {
		e5 = 0
		e6 = g4
		goto Q
	}
	bU = 0
	dC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dC {
		al = bU
		am = bU
		an = bU
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dD
	B = 0
	if dD == B {
		eE = a0
		eF = B
		eG = B
		eH = B
		goto ad
	}
	al = B
	am = B
	an = B
	goto h
bA:
	g8 = m.Env.PyObject_GetAttr(m, h, dE)
	a = m.M
	i = g8
	goto bB
bC:
	g9 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[56])))
	ha = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dH == 0 {
		goto bG
	}
	hb = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, h, dG)
	a = m.M
	e = hb
bH:
	if e != 0 {
		goto bI
	}
	K = 0
	ap = K
	aq = K
	ar = K
	as = K
	at = 289
	au = K
	av = K
	E = i
	goto c
bG:
	hc = m.Env.PyObject_GetAttr(m, h, dG)
	a = m.M
	e = hc
	goto bH
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hd = m.G21
	if dI == hd {
		goto bJ
	}
	he = m.G20
	if dI != he {
		goto bK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dJ != 2 {
		ag = dJ
		goto aj
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dL {
		dM = dK
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dL + 1
	hf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dM = hf
bL:
	bV = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dN <= 1073741823 {
		dU = dN
		bY = bV
		dV = a1
		goto ak
	}
	ah = bV
	ai = a1
al:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		k = ah
		f = ai
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX == 0 {
		d4 = e
		d5 = ah
		d6 = ai
		goto am
	}
	k = ah
	f = ai
i:
	hq = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[50])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if d8 == 0 {
		goto bM
	}
	hs = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, g, d7)
	a = m.M
	j = hs
bN:
	if j == 0 {
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d9 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d9 + 1
bO:
	ea = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[45])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[53])))
	hv = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hu, b0, hv)
	a = m.M
	if ak == 0 {
		goto bP
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eb {
		s = ak
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eb + 1
	s = ak
an:
	hz = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[54])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if ef == 0 {
		goto bQ
	}
	hB = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, s, ee)
	a = m.M
	C = hB
bR:
	eg = 290
	if C == 0 {
		eQ = s
		eR = eg
		goto aa
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto ao
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	L = Fn3999(m, i, C)
	a = m.M
	if L != 0 {
		goto bS
	}
	eS = C
	eT = eg
	goto Y
am:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	k = d5
	f = d6
	goto i
bT:
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	hn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(hn)+112))
	u = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if u != 0 {
		goto bU
	}
	eV = 0
	goto U
aq:
	b1 = 289
	b2 = 0
	goto C
bK:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bT
	}
	goto aq
ak:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dU + 1
	ah = bY
	ai = dV
	goto al
bV:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dS + 1
bW:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741824 <= dT {
		ah = bX
		ai = a2
		goto al
	}
	dU = dT
	bY = bX
	dV = a2
	goto ak
aj:
	if ag < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hg = m.G1
	hh = m.G25
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, hg+98363, b+32)
	a = m.M
	goto aq
bJ:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dO == 2 {
		goto bV
	}
	ag = dO
	goto aj
bX:
	bW = 0
	dP = 289
	if ag < bW {
		b1 = dP
		b2 = bW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	dQ = m.G1
	if ag == 1 {
		goto bY
	}
	dR = 24710
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ + dR
	hk = m.G25
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, dQ+49421, b+48)
	a = m.M
	b1 = dP
	b2 = bW
	goto C
bY:
	dR = 98896
	goto bZ
bU:
	aj = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aj == 0 {
		eV = 1
		goto U
	}
	d0 = 0
	ho = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hp = Fn3972(m, ho, 2)
	a = m.M
	if !(d0 <= hp) {
		d1 = 0
		ap = d1
		aq = d1
		ar = l
		as = i
		at = 289
		au = d0
		av = aj
		E = u
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		k = aj
		f = u
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		k = aj
		f = u
		goto i
	}
	d4 = l
	d5 = aj
	d6 = u
	goto am
bM:
	ht = m.Env.PyObject_GetAttr(m, g, d7)
	a = m.M
	j = ht
	goto bN
bP:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto b0
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, ec, hx)
	a = m.M
	if hy == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ed = Fn3813(m, b0)
	a = m.M
	if ed == 0 {
		goto Z
	}
	s = ed
	goto an
bQ:
	hC = m.Env.PyObject_GetAttr(m, s, ee)
	a = m.M
	C = hC
	goto bR
bS:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		eQ = L
		eR = 291
		goto aa
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = em + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	a3 = m.Env.PyObject_VectorcallMethod(m, hE, b+128, int32(-2147483644), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < en {
		goto as
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo
	if eo != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	er = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	if a3 == 0 {
		goto X
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	ex = m.G5
	if f == ex {
		eL = i
		eM = ex
		eN = k
		goto ab
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ey + 1
b3:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	a4 = m.Env.PyObject_VectorcallMethod(m, hG, b+128, int32(-2147483647), ez)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if a4 == 0 {
		eU = 293
		goto W
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		eI = i
		eJ = k
		eK = f
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		al = i
		am = f
		an = k
		goto h
	}
	eE = a4
	eF = i
	eG = k
	eH = f
	goto ad
bz:
	eP = eO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	ce = eP
	fr = c
	fs = al
	cf = c
	ft = h
	fu = an
	fv = am
	goto aZ
bx:
	eZ = 98896
	goto by
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, fZ, b, cl, cm, t, by, f0, bz, bA, cn, bB, co, bC, cp, cq int32
	var cr, f1, f2, cs, f3, ct, f4, cu, aU, cv, cw, bD, bE, f5, bF, bG int32
	var H, I, f6, f7, f8, f9, cx, bH, cy, bI, cz, bJ, cA, ga, cB, gb int32
	var cC, aV, g, cD, gc, bK, cE, gd, ge, aW, cF, cG, aX, gf, gg, gh int32
	var cH, cI, cJ, gi, bL, gj, ae, cK, cL, gk, gl, gm, cM, p, gn, cN int32
	var gp, cO, gq, gr, q, v, cP, cQ, gs, gt, bM, bN, cR, cS, cT, cU int32
	var J, w, cV, cW, gu, x, cX, c, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, y, gv, c7, gw, c8, gx, gy, n, bO, c9, da, bP, gz, gA, o int32
	var db, bQ, dc, dd, de, df, gB, gC, aY, h, dg, bR, dh, di, dj, gD int32
	var gE, dk, gF, dl, gG, gH, d, gI, dm, dn, gJ, bS, gK, af, do, dp int32
	var gL, gM, gN, gO, gP, dq, r, gQ, dr, gR, ds, gS, gT, z, gU, bT int32
	var dt, du, gV, A, aZ, gW, dv, gX, gY, dw, gZ, g0, a0, dx, dy, dz int32
	var dA, dB, dC, dD, dE, g1, bU, dF, dG, B, g2, dH, g3, dI, g4, g5 int32
	var i, g6, dJ, g7, dK, g8, g9, e, K, dL, ha, hb, dM, dN, a1, dO int32
	var hc, dP, bV, dQ, dR, ag, hd, he, hf, hg, bW, dS, dT, dU, hh, hi int32
	var hj, a2, dV, bX, dW, dX, bY, dY, ah, ai, dZ, d0, l, d1, d2, hk int32
	var bZ, u, aj, d3, hl, hm, d4, d5, d6, d7, d8, d9, f, k, hn, ea int32
	var ho, eb, hp, hq, j, ec, ed, hr, b0, hs, ak, ee, ef, ht, hu, hv int32
	var eg, s, hw, eh, hx, ei, hy, hz, C, ej, ek, el, L, em, en, D int32
	var eo, ep, hA, hB, a3, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, hC, hD, a4, eD, eE, eF, eG, eH, eI, eJ, eK, b1, b2, b3 int32
	var al, am, an, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, hE, eV, eW int32
	var hF, hG, hH, ao, eX, b4, b5, eY, ap, aq, ar, as, at, au, av, E int32
	var eZ, e0, e1, a5, e2, e3, N, O, P, e4, e5, e6, e7, e8, e9, fa int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, fb, fc, aw, ax, ay, az, aA, aB, aC, aD, aE, Q int32
	var R, S, T, U, V, W, X, Y, fd, fe, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, bg, bh, bi, bj, bk, bl, bm, bn, ff, fg, aN, aO, aP, aQ int32
	var bo, aR, F, fh, fi, fj, fk, cg, fl, fm, fn, hI, ch, fo, fp, ci int32
	var fq, fr, fs, ft, Z, aa, ab, ac, ad, fu, fv, fw, fx, fy, fz, fA int32
	var fB, cj, fC, G, bp, fD, fE, bq, fF, fG, br, fH, fI, bs, fJ, fK int32
	var fL, fM, aS, bt, hJ, hK, hL, bu, fN, fO, bv, fP, fQ, bw, fR, fS int32
	var bx, fT, fU, fV, fW, fX, aT int32
	var fY, hM, hN int64
	_, _, _, _, _ = gh, hg, hj, hH, hL
	ck = 0
	fZ = m.G0
	b = fZ - 160
	m.G0 = b
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	cl = 3
	if cl < l2 {
		goto ax
	}
	cm = cl
ay:
	t = m.Env.PyTuple_FromArray(m, l1+12, cm+-3)
	a = m.M
	if t == 0 {
		aT = ck
		goto d
	}
	by = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f0
	hM = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hN
	if l3 == 0 {
		goto E
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto F
	}
	if bz == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < co {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = co + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
az:
	cq = 3
	if l2 < cq {
		goto aF
	}
	cr = cq
aG:
	f1 = m.G1
	f2 = Fn3958(m, l3, l1+l2<<2, b+128, b+112, cr, bz, f1+31923)
	a = m.M
	if f2 < 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cs != 0 {
		aU = cs
		goto aH
	}
	f3 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ct {
		goto aI
	}
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f4))) = ct + 1
aI:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cu
	aU = cu
aH:
	if 2 < l2 {
		aV = aU
		goto e
	}
	cv = 3
	cw = l2 & cv
	if cw == cv {
		bG = l2
		goto aJ
	}
	bD = b + 112 + l2<<2
	bE = 0
aK:
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if f5 == 0 {
		goto aL
	}
	bF = bE + 1
	if cw^bF != 3 {
		bD = bD + 4
		bE = bF
		goto aK
	}
	bG = l2 + bF
aJ:
	if uint32(l2) < 3 {
		aV = aU
		goto e
	}
	H = bG
	I = b + 112 + bG<<2
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f6 == 0 {
		aS = H
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if f7 != 0 {
		goto aN
	}
	aS = H + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt + 31923
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt + 24710
	hJ = m.G10
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, bt+98279, b+80)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bu == 0 {
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fN {
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fO
	if fO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fP {
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fQ
	if fQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == 0 {
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fR {
		goto k
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fS
	if fS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bx == 0 {
		goto l
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fT {
		goto l
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fU
	if fU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fV {
		goto G
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	fX = m.G1
	Fn3792(m, fX+31877, 315, fX+969)
	a = m.M
	aT = ck
d:
	m.G0 = b + 160
	return aT
ax:
	cm = l2
	goto ay
aO:
	aS = H + 2
	goto f
aP:
	aS = H + 3
	goto f
aL:
	aS = l2 + bE
	goto f
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto m
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fD {
		goto m
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fE
	if fE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq == 0 {
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fF {
		goto n
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fG
	if fG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == 0 {
		goto o
	}
	fH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fH {
		goto o
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fI
	if fI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bs == 0 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fJ {
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fK
	if fK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
p:
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fL {
		aT = G
		goto d
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		aT = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aT = G
	goto d
q:
	fC = m.G1
	Fn3792(m, fC+31877, cj, fC+969)
	a = m.M
	G = 0
	goto a
aQ:
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto H
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cI
	if cI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	cJ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[45])))
	bL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[46])))
	gj = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bL, gj)
	a = m.M
	if ae == 0 {
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		p = ae
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK + 1
	p = ae
I:
	gn = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[47])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cO == 0 {
		goto aS
	}
	gq = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, p, cN)
	a = m.M
	q = gq
aT:
	if q != 0 {
		goto aU
	}
	v = 0
	Q = v
	R = v
	S = p
	T = v
	U = v
	V = v
	W = 317
	X = v
	Y = v
r:
	fd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fd {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fe
	if fe != 0 {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aF = Q
	aG = R
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
s:
	if aF == 0 {
		aN = aG
		aO = aH
		aP = aI
		aQ = aJ
		bo = aK
		aR = aL
		F = aM
		goto t
	}
	bg = aF
	bh = aG
	bi = aH
	bj = aI
	bk = aJ
	bl = aK
	bm = aL
	bn = aM
aV:
	ff = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ff {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fg
	if fg != 0 {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = bh
	aO = bi
	aP = bj
	aQ = bk
	bo = bl
	aR = bm
	F = bn
t:
	if F == 0 {
		goto u
	}
	fh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fh {
		goto u
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fi
	if fi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	fj = m.G1
	Fn3792(m, fj+31877, bo, fj+969)
	a = m.M
	if aO == 0 {
		goto aW
	}
	fk = aQ
	cg = aO
	fl = aP
	fm = aN
	fn = aR
aX:
	hI = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = hI
	fo = 0
	fp = fk
	ci = cg
	fq = fl
	fr = fm
	fs = fn
aY:
	if 1073741823 < ch {
		goto J
	}
	ft = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	Z = fr
	aa = fo
	ab = fq
	ac = fp
	ad = fs
K:
	if ab == 0 {
		goto v
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fu {
		goto v
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fv
	if fv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fw {
		goto w
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fx
	if fx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fy {
		goto x
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fz
	if fz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		G = aa
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fA {
		G = aa
		goto a
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fB
	if fB != 0 {
		G = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = aa
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 31923
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 24710
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aX+98279, b)
	a = m.M
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	aW = m.Env.PyObject_VectorcallMethod(m, ge, b+128, int32(-2147483647), cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto L
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if aW != 0 {
		goto aQ
	}
	cj = 316
	goto q
E:
	if l2 < 3 {
		goto aZ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cy + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cA + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	ga = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < cB {
		goto a4
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cB + 1
a4:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	aV = cC
	goto e
aF:
	cr = l2
	goto aG
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if f8 == 0 {
		goto aO
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if f9 == 0 {
		goto aP
	}
	cx = H + 4
	if cx != 3 {
		H = cx
		I = I + 16
		goto aM
	}
	aV = aU
	goto e
aR:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto M
	}
	gk = m.G11
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, cL, gl)
	a = m.M
	if gm != 0 {
		goto a5
	}
	cj = 317
	goto q
M:
	cM = Fn3813(m, bL)
	a = m.M
	if cM != 0 {
		p = cM
		goto I
	}
	cj = 317
	goto q
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aS:
	gr = m.Env.PyObject_GetAttr(m, p, cN)
	a = m.M
	q = gr
	goto aT
aW:
	Z = aN
	aa = 0
	ab = aP
	ac = aQ
	ad = aR
	goto K
aU:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	gs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gt = m.G43
	if gs == gt {
		goto a6
	}
	J = q
	w = 0
	cV = b + 128 | 4
	cW = -2147483645
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	gu = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[49])))
	if x == 0 {
		c5 = J
		c6 = w
		goto a8
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cX + 1
a9:
	c = m.Env.PyObject_Vectorcall(m, J, cV, cW, x)
	a = m.M
	if w == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	if c != 0 {
		goto ba
	}
	c4 = 0
	c5 = c4
	c6 = c4
a8:
	y = 0
	b6 = c5
	b7 = y
	b8 = y
	b9 = c6
	ca = y
	cb = y
	cc = y
	cd = 317
	ce = y
	cf = y
bb:
	if b9 == 0 {
		aw = b6
		ax = b7
		ay = b8
		az = ca
		aA = cb
		aB = cc
		aC = cd
		aD = ce
		aE = cf
		goto z
	}
	a6 = b6
	a7 = b7
	a8 = b8
	a9 = b9
	ba = ca
	bb = cb
	bc = cc
	bd = cd
	be = ce
	bf = cf
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fb {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fc
	if fc != 0 {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	az = ba
	aA = bb
	aB = bc
	aC = bd
	aD = be
	aE = bf
z:
	if ay == 0 {
		aF = aw
		aG = ax
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		goto s
	}
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
	V = aB
	W = aC
	X = aD
	Y = aE
	goto r
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
bd:
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cS + 1
be:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	J = bM
	w = bN
	cV = b + 128
	cW = 4
	goto a7
ba:
	gv = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[50])))
	gw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if c8 == 0 {
		goto bf
	}
	gx = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, g, c7)
	a = m.M
	n = gx
bg:
	bO = 318
	if n != 0 {
		goto bh
	}
	c9 = 0
	N = c9
	O = c9
	P = bO
b:
	e4 = 0
	e5 = N
	e6 = O
	e7 = P
	e8 = e4
	e9 = e4
bi:
	fa = m.G1
	Fn3792(m, fa+31877, e7, fa+969)
	a = m.M
	fk = e5
	cg = c
	fl = e6
	fm = e8
	fn = e9
	goto aX
bf:
	gy = m.Env.PyObject_GetAttr(m, g, c7)
	a = m.M
	n = gy
	goto bg
bh:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bj:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	o = m.Env.PyObject_VectorcallMethod(m, gA, b+128, int32(-2147483647), bP)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto A
	}
	bQ = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		dd = bQ
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc
bk:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if o == 0 {
		N = 0
		O = bP
		P = bO
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = df + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	aY = 0
	h = m.Env.PyObject_VectorcallMethod(m, gC, b+128, int32(-2147483646), aY)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto B
	}
	bR = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		di = bR
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto B
	}
	di = dh
bm:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dj
	if dj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if h == 0 {
		N = aY
		O = 0
		P = bO
		goto b
	}
	gD = m.G5
	if h != gD {
		goto bn
	}
	gE = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[50])))
	gF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dl == 0 {
		goto bo
	}
	gG = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, g, dk)
	a = m.M
	d = gG
bp:
	gI = m.G5
	if d == 0 {
		e2 = aY
		e3 = gI
		goto R
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bq:
	dn = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[45])))
	bS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[53])))
	gK = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bS, gK)
	a = m.M
	if af == 0 {
		goto br
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		r = af
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = do + 1
	r = af
S:
	gQ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[59])))
	gR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if ds == 0 {
		goto bs
	}
	gS = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, r, dr)
	a = m.M
	z = gS
bt:
	gU = m.G5
	if z != 0 {
		goto bu
	}
	bT = 0
	Q = d
	R = bT
	S = d
	T = c
	U = gU
	V = bT
	W = 320
	X = bT
	Y = r
	goto r
R:
	N = e2
	O = e3
	P = 320
	goto b
T:
	a5 = 0
	Q = d
	R = a5
	S = d
	T = c
	U = e1
	V = a5
	W = 320
	X = a5
	Y = a5
	goto r
c:
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	b6 = 0
	b7 = ap
	b8 = aq
	b9 = ar
	ca = c
	cb = h
	cc = as
	cd = at
	ce = au
	cf = av
	goto bb
C:
	eY = 0
	bg = e
	bh = eY
	bi = c
	bj = h
	bk = i
	bl = b4
	bm = eY
	bn = b5
	goto aV
V:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	hE = Fn3973(m)
	a = m.M
	if hE != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eV = m.G1
	if u != 0 {
		goto bw
	}
	eW = 24710
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV + eW
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, eV+49421, b+64)
	a = m.M
bv:
	ao = 0
	eX = 323
	if u != 0 {
		ap = ao
		aq = ao
		ar = ao
		as = i
		at = eX
		au = ao
		av = ao
		E = u
		goto c
	}
	N = i
	O = h
	P = eX
	goto b
X:
	e5 = i
	e6 = h
	e7 = eR
	e8 = f
	e9 = k
	goto bi
Y:
	eR = 324
	goto X
Z:
	ap = f
	aq = eP
	ar = 0
	as = i
	at = eQ
	au = k
	av = j
	E = j
	goto c
aa:
	eP = 0
	eQ = 324
	goto Z
ab:
	ap = f
	aq = 0
	ar = eN
	as = i
	at = eO
	au = k
	av = j
	E = j
	goto c
h:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL <= 1073741823 {
		goto by
	}
	Z = an
	aa = c
	ab = h
	ac = al
	ad = am
	goto K
D:
	al = b1
	am = b3
	an = b2
	goto h
ac:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	b1 = eI
	b2 = eJ
	b3 = eK
	goto D
bn:
	g2 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[46])))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dI == 0 {
		goto bz
	}
	g4 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, h, dH)
	a = m.M
	i = g4
bA:
	if i != 0 {
		goto bB
	}
	N = aY
	O = h
	P = 323
	goto b
bo:
	gH = m.Env.PyObject_GetAttr(m, g, dk)
	a = m.M
	d = gH
	goto bp
br:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bC
	}
	gL = m.G11
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.G5
	gO = m.Env.PyErr_GivenExceptionMatches(m, dp, gM)
	a = m.M
	if gO == 0 {
		e1 = gN
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	gP = m.G5
	dq = Fn3813(m, bS)
	a = m.M
	if dq == 0 {
		e1 = gP
		goto T
	}
	r = dq
	goto S
bs:
	gT = m.Env.PyObject_GetAttr(m, r, dr)
	a = m.M
	z = gT
	goto bt
bu:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto ad
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	gV = m.G5
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		aZ = 0
		a6 = d
		a7 = aZ
		a8 = d
		a9 = z
		ba = c
		bb = gV
		bc = aZ
		bd = 321
		be = aZ
		bf = aZ
		goto bc
	}
	gW = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < dv {
		goto bD
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = dv + 1
bD:
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gY
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	a0 = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483644), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	g1 = m.G5
	if a0 == 0 {
		e2 = 0
		e3 = g1
		goto R
	}
	bU = 0
	dF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dF {
		al = bU
		am = bU
		an = bU
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG
	B = 0
	if dG == B {
		eH = a0
		eI = B
		eJ = B
		eK = B
		goto ac
	}
	al = B
	am = B
	an = B
	goto h
bz:
	g5 = m.Env.PyObject_GetAttr(m, h, dH)
	a = m.M
	i = g5
	goto bA
bB:
	g6 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[56])))
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dK == 0 {
		goto bF
	}
	g8 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, h, dJ)
	a = m.M
	e = g8
bG:
	if e != 0 {
		goto bH
	}
	K = 0
	ap = K
	aq = K
	ar = K
	as = K
	at = 323
	au = K
	av = K
	E = i
	goto c
bF:
	g9 = m.Env.PyObject_GetAttr(m, h, dJ)
	a = m.M
	e = g9
	goto bG
bH:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ha = m.G21
	if dL == ha {
		goto bI
	}
	hb = m.G20
	if dL != hb {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM != 2 {
		ag = dM
		goto ai
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dO {
		dP = dN
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dO + 1
	hc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dP = hc
bK:
	bV = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dQ <= 1073741823 {
		dX = dQ
		bY = bV
		dY = a1
		goto aj
	}
	ah = bV
	ai = a1
ak:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		f = ah
		k = ai
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	if d0 == 0 {
		d7 = e
		d8 = ah
		d9 = ai
		goto al
	}
	f = ah
	k = ai
i:
	hn = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[50])))
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if eb == 0 {
		goto bL
	}
	hp = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, g, ea)
	a = m.M
	j = hp
bM:
	if j == 0 {
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ec {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ec + 1
bN:
	ed = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[45])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[53])))
	hs = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hr, b0, hs)
	a = m.M
	if ak == 0 {
		goto bO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ee {
		s = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee + 1
	s = ak
am:
	hw = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[59])))
	hx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ei == 0 {
		goto bP
	}
	hy = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, s, eh)
	a = m.M
	C = hy
bQ:
	ej = 324
	if C == 0 {
		eN = s
		eO = ej
		goto ab
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ek {
		goto an
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	L = Fn3999(m, i, C)
	a = m.M
	if L != 0 {
		goto bR
	}
	eP = C
	eQ = ej
	goto Z
al:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	f = d8
	k = d9
	goto i
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ao
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	hk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	u = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if u != 0 {
		goto bT
	}
	eS = 0
	goto V
ap:
	b4 = 323
	b5 = 0
	goto C
bJ:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bS
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dX + 1
	ah = bY
	ai = dY
	goto ak
bU:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV + 1
bV:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741824 <= dW {
		ah = bX
		ai = a2
		goto ak
	}
	dX = dW
	bY = bX
	dY = a2
	goto aj
ai:
	if ag < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hd = m.G1
	he = m.G25
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+98363, b+32)
	a = m.M
	goto ap
bI:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dR == 2 {
		goto bU
	}
	ag = dR
	goto ai
bW:
	bW = 0
	dS = 323
	if ag < bW {
		b4 = dS
		b5 = bW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	dT = m.G1
	if ag == 1 {
		goto bX
	}
	dU = 24710
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT + dU
	hh = m.G25
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, dT+49421, b+48)
	a = m.M
	b4 = dS
	b5 = bW
	goto C
bX:
	dU = 98896
	goto bY
bT:
	aj = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aj == 0 {
		eS = 1
		goto V
	}
	d3 = 0
	hl = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hm = Fn3972(m, hl, 2)
	a = m.M
	if !(d3 <= hm) {
		d4 = 0
		ap = d4
		aq = d4
		ar = l
		as = i
		at = 323
		au = d3
		av = aj
		E = u
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		f = aj
		k = u
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		f = aj
		k = u
		goto i
	}
	d7 = l
	d8 = aj
	d9 = u
	goto al
bL:
	hq = m.Env.PyObject_GetAttr(m, g, ea)
	a = m.M
	j = hq
	goto bM
bO:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto bZ
	}
	ht = m.G11
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, ef, hu)
	a = m.M
	if hv == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	eg = Fn3813(m, b0)
	a = m.M
	if eg == 0 {
		goto aa
	}
	s = eg
	goto am
bP:
	hz = m.Env.PyObject_GetAttr(m, s, eh)
	a = m.M
	C = hz
	goto bQ
bR:
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		eN = L
		eO = 325
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eo + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	a3 = m.Env.PyObject_VectorcallMethod(m, hB, b+128, int32(-2147483644), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto as
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto at
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto au
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	if a3 == 0 {
		goto Y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto av
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ez
	if ez != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	eA = m.G5
	if f == eA {
		b1 = i
		b2 = eA
		b3 = k
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eB + 1
b2:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eC
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	a4 = m.Env.PyObject_VectorcallMethod(m, hD, b+128, int32(-2147483647), eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eD {
		goto aw
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	if eE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if a4 == 0 {
		eR = 327
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eF {
		b1 = i
		b2 = f
		b3 = k
		goto D
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	if eG != 0 {
		al = i
		am = k
		an = f
		goto h
	}
	eH = a4
	eI = i
	eJ = f
	eK = k
	goto ac
by:
	eM = eL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	ch = eM
	fo = c
	fp = al
	ci = c
	fq = h
	fr = an
	fs = am
	goto aY
bw:
	eW = 98896
	goto bx
}
func Fn4056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, aa, cd, A, ab, P, ac, Q, ad, ce, cf, R, ae, S, af int32
	var B, cg, ch, ci, cj, ck, ag, T, U, ah, cl, ai, aj, V, q, r int32
	var cm, cn, co, cp, ak, cq, al, cr, c, cs, am, ct, cu, h, cv, cw int32
	var cx, cy, an, ao, ap, aq, ar, as, at, cz, au, cA, av, cB, cC, i int32
	var cD, cE, cF, cG, aw, ax, ay, az, cH, aA, cI, aB, cJ, cK, j, aC int32
	var aD, aE, cL, cM, C, aF, W, aG, aH, aI, aJ, aK, aL, aM, aN, cN int32
	var aO, cO, cP, aP, cQ, aQ, cR, aR, cS, cT, f, aS, cU, aT, cV, aU int32
	var cW, cX, s, cY, cZ, D, aV, aW, aX, aY, aZ, a0, a1, a2, c0, a3 int32
	var c1, a4, c2, c3, k, c4, c5, c6, c7, a5, a6, a7, a8, c8, a9, c9 int32
	var ba, da, db, dc, dd, bb, de, bc, df, bd, dg, dh, g, be, di, bf int32
	var dj, bg, dk, dl, t, dm, dn, E, bh, bi, bj, bk, bl, bm, bn, bo int32
	var do, bp, dp, bq, dq, dr, e, br, ds, dt, u, X, bs, bt, bu, du int32
	var dv, dw, dx, dy, dz, dA, dB, bv, bw, dC, v, l, bx, by, dD, bz int32
	var dE, bA, dF, dG, bB, bC, bD, bE, dH, bF, dI, bG, dJ, dK, w, dL int32
	var dM, F, bH, bI, bJ, bK, bL, bM, bN, bO, bP, x, Y, Z, G, bQ int32
	var bR, bS, bT, H, I, bU, bV, o, p, bW, bX, bY, bZ, d, b0, n int32
	var J, b1, b2, K, b3, b4, y, L, dN, dO, dP, N, b5, b6, O, b7 int32
	var b8, b9, z int32
	var dQ, dR, dS, ca, cb int64
	var dT float64
	_, _ = ci, dP
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	dQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 60699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, B+98279, b)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	b9 = m.G1
	Fn3792(m, b9+60604, 898, b9+969)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 60699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, L+98279, b+32)
	a = m.M
	goto e
S:
	y = q + 2
	goto b
T:
	y = q + 3
	goto b
h:
	cq = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[62])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if am == 0 {
		goto U
	}
	ct = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	h = ct
V:
	if h != 0 {
		goto W
	}
	d = 899
a:
	b0 = m.G1
	Fn3792(m, b0+60604, d, b0+969)
	a = m.M
	n = 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		z = n
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		z = n
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		z = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = n
	goto g
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		V = l2
		goto X
	}
	T = l2
	U = b + 56 + l2<<2
	ah = ag
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if cl == 0 {
		y = T
		goto b
	}
	ai = T + 1
	aj = ah + -1
	if aj != 0 {
		T = ai
		U = U + 4
		ah = aj
		goto Y
	}
	V = ai
X:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 56 + V<<2
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm == 0 {
		y = q
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cn != 0 {
		goto aa
	}
	y = q + 1
	goto b
P:
	cj = m.G1
	ck = Fn3958(m, l3, ab, b+64, b+56, l2, A, cj+60699)
	a = m.M
	if ck < 0 {
		goto e
	}
	goto r
p:
	if l2 != 2 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto h
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	ce = m.G1
	cf = Fn3958(m, l3, ab, b+64, b+56, l2, A, ce+60699)
	a = m.M
	if cf < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
Q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto q
aa:
	co = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if co == 0 {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cp == 0 {
		goto T
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto Z
	}
	goto h
U:
	cu = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	h = cu
	goto V
W:
	cv = m.G31
	if h == cv {
		goto s
	}
	cw = m.G30
	if h == cw {
		goto s
	}
	cx = m.G5
	if h != cx {
		goto af
	}
s:
	cy = m.G31
	ao = base.B2i32(h == cy)
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ao == 0 {
		goto ah
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		n = ar
		goto i
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	n = at
	goto i
u:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	d = bY
	goto a
c:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		d = o
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		d = o
		goto a
	}
	bY = o
	bZ = p
	goto u
af:
	an = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= an {
		ao = an
		goto ag
	}
	o = 899
	p = h
	goto c
ah:
	cz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[63])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if av == 0 {
		goto ai
	}
	cB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	i = cB
aj:
	if i != 0 {
		goto ak
	}
	d = 901
	goto a
ai:
	cC = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	i = cC
	goto aj
ak:
	cD = m.G31
	if i == cD {
		goto v
	}
	cE = m.G30
	if i == cE {
		goto v
	}
	cF = m.G5
	if i != cF {
		goto al
	}
v:
	cG = m.G31
	ax = base.B2i32(i == cG)
am:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if ax == 0 {
		goto j
	}
	cH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[63])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aB == 0 {
		goto an
	}
	cJ = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	j = cJ
ao:
	aC = 902
	if j == 0 {
		d = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
ap:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	C = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto n
	}
	W = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		aH = W
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG
aq:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if C == 0 {
		d = aC
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[65])))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if aO == 0 {
		goto ar
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, aM)
	a = m.M
	aP = cO
as:
	if 0 <= aP {
		goto at
	}
	d = 903
	goto a
al:
	aw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto am
	}
	o = 901
	p = i
	goto c
y:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		d = H
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV == 0 {
		bY = H
		bZ = I
		goto u
	}
	d = H
	goto a
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto A
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if x == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if Z == 0 {
		d = Y
		goto a
	}
	H = Y
	I = Z
	goto y
j:
	c0 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[67])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a4 == 0 {
		goto au
	}
	c2 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	k = c2
av:
	if k != 0 {
		goto aw
	}
	d = 905
	goto a
an:
	cK = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	j = cK
	goto ao
ar:
	cP = m.Env.PyObject_SetAttr(m, c, aN, aM)
	a = m.M
	aP = cP
	goto as
at:
	cQ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[68])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aR == 0 {
		goto ax
	}
	cS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = cS
ay:
	if f != 0 {
		goto az
	}
	d = 904
	goto a
ax:
	cT = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = cT
	goto ay
az:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
aA:
	cU = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[69])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aU == 0 {
		goto aB
	}
	cW = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	s = cW
aC:
	if s != 0 {
		goto aD
	}
	x = f
	Y = 904
	Z = 0
	G = f
	goto z
aB:
	cX = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	s = cX
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	D = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if D == 0 {
		d = 904
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto j
au:
	c3 = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	k = c3
	goto av
aw:
	c4 = m.G31
	if k == c4 {
		goto E
	}
	c5 = m.G30
	if k == c5 {
		goto E
	}
	c6 = m.G5
	if k != c6 {
		goto aE
	}
E:
	c7 = m.G31
	a6 = base.B2i32(k == c7)
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if a6 != 0 {
		goto k
	}
	c8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[67])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if ba == 0 {
		goto aG
	}
	da = m.G31
	db = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, da)
	a = m.M
	bb = db
aH:
	if 0 <= bb {
		goto aI
	}
	d = 906
	goto a
aE:
	a5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto aF
	}
	o = 905
	p = k
	goto c
k:
	do = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[62])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bq == 0 {
		goto aJ
	}
	dq = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	e = dq
aK:
	if e != 0 {
		goto aL
	}
	d = 908
	goto a
aG:
	dc = m.G31
	dd = m.Env.PyObject_SetAttr(m, c, a9, dc)
	a = m.M
	bb = dd
	goto aH
aI:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[68])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aM
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	g = dg
aN:
	if g != 0 {
		goto aO
	}
	d = 907
	goto a
aM:
	dh = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	g = dh
	goto aN
aO:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
aP:
	di = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[69])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bg == 0 {
		goto aQ
	}
	dk = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	t = dk
aR:
	if t != 0 {
		goto aS
	}
	x = 0
	Y = 907
	Z = g
	G = g
	goto z
aQ:
	dl = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	t = dl
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	E = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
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
	if E == 0 {
		d = 907
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto k
aJ:
	dr = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	e = dr
	goto aK
aL:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G36
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[72])))
	if br != ds {
		goto aT
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X&1 == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		l = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bs + 1
	l = u
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[62])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bA == 0 {
		goto aV
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, l)
	a = m.M
	bB = dF
aW:
	if 0 <= bB {
		goto aX
	}
	H = 908
	I = l
	goto y
d:
	if v != 0 {
		l = v
		goto J
	}
	o = 908
	p = e
	goto c
aY:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bt != 0 {
		goto aZ
	}
	bw = bv
a0:
	dC = m.Env.PyLong_FromLong(m, bw+1)
	a = m.M
	v = dC
	goto d
aT:
	dz = m.G35
	if br != dz {
		goto a1
	}
	dT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dA = m.Env.PyFloat_FromDouble(m, base.F64_add(dT, float64(1)))
	a = m.M
	v = dA
	goto d
aU:
	bt = X & 2
	bu = int32(uint32(X) >> 3)
	if bu == 1 {
		goto aY
	}
	if bu != 2 {
		goto a2
	}
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ca = dR<<30 | dS
	if bt != 0 {
		goto a3
	}
	cb = ca
a4:
	du = m.Env.PyLong_FromLongLong(m, cb+1)
	a = m.M
	v = du
	goto d
a2:
	dv = m.G36
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, e, u)
	a = m.M
	v = dy
	goto d
a3:
	cb = 0 - ca
	goto a4
a1:
	dB = m.Env.PyNumber_InPlaceAdd(m, e, u)
	a = m.M
	v = dB
	goto d
aZ:
	bw = 0 - bv
	goto a0
aV:
	dG = m.Env.PyObject_SetAttr(m, c, bz, l)
	a = m.M
	bB = dG
	goto aW
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
a5:
	dH = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[73])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bG == 0 {
		goto a6
	}
	dJ = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	w = dJ
a7:
	if w != 0 {
		goto a8
	}
	o = 909
	p = c
	goto c
a6:
	dK = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	w = dK
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483645), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if F == 0 {
		d = 909
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		n = bN
		goto i
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	n = bP
	goto i
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, ef, b, n, aS, eg, aa, aT, ax, aU, ay, aV, eh, ei, az, aW int32
	var aA, aX, ab, ej, ek, el, em, en, aY, aB, aC, aZ, eo, a0, a1, aD int32
	var D, E, ep, eq, er, es, a2, et, a3, f, d, eu, a4, ev, ew, g int32
	var ex, ey, ez, eA, a5, a6, a7, a8, a9, ba, bb, eB, eC, ac, bc, bd int32
	var be, bf, eD, bg, ad, eE, eF, eG, bh, u, bi, eH, eI, eJ, bj, bk int32
	var N, bl, bm, bn, eK, eL, O, bo, bp, bq, aE, br, bs, bt, eM, bu int32
	var eN, bv, eO, eP, h, bw, eQ, eR, eS, eT, bx, by, bz, bA, bB, eU int32
	var bC, eV, bD, eW, eX, i, eY, eZ, e0, e1, bE, bF, bG, bH, bI, bJ int32
	var bK, e2, e3, ae, bL, bM, bN, bO, e4, bP, af, e5, e6, e7, bQ, v int32
	var bR, e8, e9, fa, bS, P, bT, bU, bV, fb, fc, Q, bW, bX, bY, aF int32
	var bZ, b0, b1, fd, b2, fe, b3, ff, fg, j, fh, fi, fj, fk, b4, b5 int32
	var b6, b7, b8, b9, ca, fl, fm, ag, cb, cc, cd, ce, fn, cf, ah, fo int32
	var fp, fq, cg, w, ch, fr, fs, ft, ci, R, cj, ck, cl, fu, fv, S int32
	var cm, cn, co, aG, cp, cq, cr, fw, cs, fx, ct, fy, fz, r, fA, cu int32
	var fB, cv, fC, fD, o, cw, cx, T, fE, fF, aH, aI, cy, cz, cA, cB int32
	var F, U, cC, cD, c, cE, cF, cG, cH, cI, cJ, cK, fG, aJ, fH, V int32
	var cL, cM, fI, fJ, fK, cN, s, fL, cO, fM, cP, fN, fO, p, cQ, cR int32
	var fP, cS, fQ, cT, fR, fS, G, fT, fU, aK, aL, cU, cV, cW, cX, H int32
	var W, cY, cZ, c0, ai, c1, c2, c3, c4, c5, c6, c7, c8, fV, c9, fW int32
	var da, fX, fY, k, db, dc, fZ, f0, aj, dd, aM, de, df, dg, dh, di int32
	var dj, f1, dk, f2, dl, f3, f4, I, f5, f6, ak, dm, dn, do, dp, dq int32
	var dr, f7, ds, f8, dt, f9, ga, l, du, gb, gc, gd, ge, dv, dw, dx int32
	var dy, dz, dA, gf, gg, q, dB, dC, gh, gi, gj, gk, dD, dE, dF, dG int32
	var dH, dI, gl, gm, al, dJ, dK, dL, dM, X, B, dN, dO, am, dP, dQ int32
	var dR, aN, aO, e, dS, an, ao, ap, dT, dU, J, K, L, dV, dW, x int32
	var y, z, dX, dY, aP, aQ, aR, C, A, dZ, aq, d0, d1, t, ar, d2 int32
	var d3, as, d4, d5, d6, d7, Y, at, gn, gp, gq, au, d8, d9, av, ea int32
	var eb, ec, ed, ee, Z int32
	var gr int64
	_, _ = el, gq
	aw = 0
	ef = m.G0
	b = ef - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == aw {
		Z = aw
		goto h
	}
	aS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eg
	gr = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gr
	if l3 == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto w
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto x
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 48614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 24710
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ab+98279, b)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto n
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eb
	if eb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	ee = m.G1
	Fn4538(m, ee+48539, 206, ee+1246)
	a = m.M
	Z = aw
h:
	m.G0 = b + 96
	return Z
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d8 {
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d9
	if d9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 48614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 24710
	gn = m.G10
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, at+98279, b+32)
	a = m.M
	goto i
aw:
	Y = D + 2
	goto f
ax:
	Y = D + 3
	goto f
k:
	et = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[77])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a4 == 0 {
		goto ay
	}
	ev = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	g = ev
az:
	if g != 0 {
		goto aA
	}
	e = 211
a:
	dS = m.G1
	Fn4538(m, dS+48539, e, dS+1246)
	a = m.M
	t = 0
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	d6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= d6 {
		Z = t
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d7
	if d7 != 0 {
		Z = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	Z = t
	goto h
z:
	aY = (2 - l2) & 3
	if aY == 0 {
		aD = l2
		goto aB
	}
	aB = l2
	aC = b + 64 + l2<<2
	aZ = aY
aC:
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eo == 0 {
		Y = aB
		goto f
	}
	a0 = aB + 1
	a1 = aZ + -1
	if a1 != 0 {
		aB = a0
		aC = aC + 4
		aZ = a1
		goto aC
	}
	aD = a0
aB:
	if uint32(l2+1) < 3 {
		goto k
	}
	D = aD
	E = b + 64 + aD<<2
aD:
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if ep == 0 {
		Y = D
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if eq != 0 {
		goto aE
	}
	Y = D + 1
	goto f
at:
	em = m.G1
	en = Fn4639(m, l3, aT, b+80, n, b+64, l2, aa, em+48614, 1)
	a = m.M
	if en < 0 {
		goto i
	}
	goto z
w:
	if l2 != 2 {
		goto av
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aW + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto k
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aV + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	eh = m.G1
	ei = Fn4639(m, l3, aT, b+80, n, b+64, l2, aa, eh+48614, 1)
	a = m.M
	if ei < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto z
au:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto x
aE:
	er = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if er == 0 {
		goto aw
	}
	es = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if es == 0 {
		goto ax
	}
	a2 = D + 4
	if a2 != 2 {
		D = a2
		E = E + 16
		goto aD
	}
	goto k
ay:
	ew = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	g = ew
	goto az
l:
	t = 0
	goto d
A:
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto l
b:
	dZ = m.G1
	Fn4538(m, dZ+48539, C, dZ+1246)
	a = m.M
	if A == 0 {
		goto l
	}
	aq = A
	goto A
q:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	C = aP
	A = aR
	goto b
e:
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		C = x
		A = z
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		C = x
		A = z
		goto b
	}
	aP = x
	aQ = y
	aR = z
	goto q
m:
	dV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dV {
		C = J
		A = L
		goto b
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dW
	if dW == 0 {
		aP = J
		aQ = K
		aR = L
		goto q
	}
	C = J
	A = L
	goto b
B:
	dT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dT {
		C = an
		A = ap
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU
	if dU == 0 {
		aP = an
		aQ = ao
		aR = ap
		goto q
	}
	C = an
	A = ap
	goto b
aA:
	ex = m.G31
	if g == ex {
		goto C
	}
	ey = m.G30
	if g == ey {
		goto C
	}
	ez = m.G5
	if g != ez {
		goto aJ
	}
C:
	eA = m.G31
	a7 = base.B2i32(g == eA)
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if a7 != 0 {
		goto aL
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ba + 1
aM:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ac = m.Env.PyObject_VectorcallMethod(m, eC, b+80, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if ac != 0 {
		goto aN
	}
	e = 212
	goto a
aJ:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto aK
	}
	x = 211
	y = g
	z = a5
	goto e
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	e = aN
	goto a
aL:
	eM = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[79])))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bv == 0 {
		goto aO
	}
	eO = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	h = eO
aP:
	bw = 214
	if h == 0 {
		e = bw
		goto a
	}
	eQ = m.G31
	if h == eQ {
		goto F
	}
	eR = m.G30
	if h == eR {
		goto F
	}
	eS = m.G5
	if h != eS {
		goto aQ
	}
F:
	eT = m.G31
	bz = base.B2i32(h == eT)
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if bz == 0 {
		goto H
	}
	eU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[80])))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bD == 0 {
		goto aS
	}
	eW = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	i = eW
aT:
	if i == 0 {
		e = bw
		goto a
	}
	eY = m.G31
	if i == eY {
		goto I
	}
	eZ = m.G30
	if i == eZ {
		goto I
	}
	e0 = m.G5
	if i != e0 {
		goto aU
	}
I:
	e1 = m.G31
	bG = base.B2i32(i == e1)
aV:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if bG != 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
aW:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ae = m.Env.PyObject_VectorcallMethod(m, e3, b+80, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if ae != 0 {
		goto aX
	}
	e = 215
	goto a
aN:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	eD = m.G1
	bg = 213
	ad = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ad == 0 {
		e = bg
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[81])))
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eG = m.G17
	if eF == eG {
		u = ad
		goto aY
	}
	bh = Fn4650(m, ad, eE)
	a = m.M
	if bh == 0 {
		e = bg
		goto a
	}
	u = bh
aY:
	bi = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = 31
	bk = *(*int32)(unsafe.Add(a, uint32(u)+16))
	N = Fn4646(m, b+80, 3, eJ+bj, bk<<25>>(uint(bj)%32)+int32(uint32(bk)>>2)&7)
	a = m.M
	if N == 0 {
		J = 213
		K = u
		L = 0
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	eK = m.G6
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	O = Fn4564(m, eL, b+76, -2147483647, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	bq = 213
	if O == 0 {
		e = bq
		goto a
	}
	aE = 0
	Fn4570(m, O, aE, aE, aE)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	bt = 213
	if bs == 0 {
		aN = bt
		aO = O
		goto r
	}
	e = bt
	goto a
aO:
	eP = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	h = eP
	goto aP
aQ:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bx <= by {
		bz = by
		goto aR
	}
	x = 214
	y = h
	z = bx
	goto e
H:
	fd = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[84])))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if b3 == 0 {
		goto aZ
	}
	ff = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, b2)
	a = m.M
	j = ff
a0:
	if j != 0 {
		goto a1
	}
	e = 217
	goto a
aS:
	eX = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	i = eX
	goto aT
aU:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aV
	}
	x = 214
	y = i
	z = bE
	goto e
aX:
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	e4 = m.G1
	bP = 216
	af = m.Env.PyObject_Repr(m, d)
	a = m.M
	if af == 0 {
		e = bP
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[81])))
	e6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e7 = m.G17
	if e6 == e7 {
		v = af
		goto a2
	}
	bQ = Fn4650(m, af, e5)
	a = m.M
	if bQ == 0 {
		e = bP
		goto a
	}
	v = bQ
a2:
	bR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = Fn4646(m, b+80, 3, fa+22, bS<<25>>31+int32(uint32(bS)>>2)&7)
	a = m.M
	if P == 0 {
		an = 216
		ao = v
		ap = 0
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	fb = m.G6
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	Q = Fn4564(m, fc, b+76, -2147483647, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	bY = 216
	if Q == 0 {
		e = bY
		goto a
	}
	aF = 0
	Fn4570(m, Q, aF, aF, aF)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		e = bY
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	b1 = 216
	if b0 != 0 {
		e = b1
		goto a
	}
	aN = b1
	aO = Q
	goto r
aZ:
	fg = m.Env.PyObject_GetAttr(m, d, b2)
	a = m.M
	j = fg
	goto a0
a1:
	fh = m.G31
	if j == fh {
		goto R
	}
	fi = m.G30
	if j == fi {
		goto R
	}
	fj = m.G5
	if j != fj {
		goto a3
	}
R:
	fk = m.G31
	b6 = base.B2i32(j == fk)
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if b6 == 0 {
		goto a5
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
a6:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ag = m.Env.PyObject_VectorcallMethod(m, fm, b+80, int32(-2147483647), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	if ag != 0 {
		goto a7
	}
	e = 218
	goto a
a3:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto a4
	}
	x = 217
	y = j
	z = b4
	goto e
U:
	dP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dP {
		goto V
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dQ
	if dQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
V:
	dR = m.G1
	Fn4538(m, dR+48539, dO, dR+1246)
	a = m.M
	t = 0
	goto d
a5:
	fw = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[86])))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if ct == 0 {
		goto a8
	}
	fy = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	r = fy
a9:
	if r != 0 {
		goto ba
	}
	e = 220
	goto a
a7:
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	fn = m.G1
	cf = 219
	ah = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ah == 0 {
		e = cf
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[81])))
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fq = m.G17
	if fp == fq {
		w = ah
		goto bb
	}
	cg = Fn4650(m, ah, fo)
	a = m.M
	if cg == 0 {
		e = cf
		goto a
	}
	w = cg
bb:
	ch = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ft = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = Fn4646(m, b+80, 3, ft+27, ci<<25>>31+int32(uint32(ci)>>2)&7)
	a = m.M
	if R == 0 {
		dO = 219
		am = w
		goto U
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	fu = m.G6
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	S = Fn4564(m, fv, b+76, -2147483647, cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	co = 219
	if S == 0 {
		e = co
		goto a
	}
	aG = 0
	Fn4570(m, S, aG, aG, aG)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		e = co
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	cr = 219
	if cq == 0 {
		aN = cr
		aO = S
		goto r
	}
	e = cr
	goto a
a8:
	fz = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	r = fz
	goto a9
ba:
	fA = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[88])))
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cv == 0 {
		goto bc
	}
	fC = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, r, cu)
	a = m.M
	o = fC
bd:
	if o != 0 {
		goto be
	}
	J = 220
	K = r
	L = 0
	goto m
bc:
	fD = m.Env.PyObject_GetAttr(m, r, cu)
	a = m.M
	o = fD
	goto bd
be:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	T = m.Env.PyDict_Copy(m, n)
	a = m.M
	if T == 0 {
		dO = 220
		am = o
		goto U
	}
	fE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fF = m.G43
	if fE == fF {
		goto bf
	}
	F = 0
	U = o
	cC = b + 84
	cD = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	c = m.Env.PyObject_VectorcallDict(m, U, cC, cD, T)
	a = m.M
	if F == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	cI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	if c != 0 {
		goto bh
	}
	e = 220
	goto a
bf:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy + 1
bi:
	cz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cz + 1
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	F = aI
	U = aH
	cC = b + 80
	cD = 2
	goto bg
bh:
	cK = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[89])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[90])))
	fH = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fG, aJ, fH)
	a = m.M
	if V == 0 {
		goto bk
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		s = V
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cL + 1
	s = V
ad:
	fL = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[91])))
	fM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cP == 0 {
		goto bl
	}
	fN = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, s, cO)
	a = m.M
	p = fN
bm:
	if p != 0 {
		goto bn
	}
	J = 222
	K = s
	L = c
	goto m
c:
	dN = m.G1
	Fn4538(m, dN+48539, B, dN+1246)
	a = m.M
	aq = c
	goto A
t:
	B = 222
	goto c
bk:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bo
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cM, fJ)
	a = m.M
	if fK == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cN = Fn4580(m, aJ)
	a = m.M
	if cN == 0 {
		goto t
	}
	s = cN
	goto ad
bl:
	fO = m.Env.PyObject_GetAttr(m, s, cO)
	a = m.M
	p = fO
	goto bm
bn:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	fP = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[92])))
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cT == 0 {
		goto bp
	}
	fR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, d, cS)
	a = m.M
	G = fR
bq:
	if G != 0 {
		goto br
	}
	an = 222
	ao = p
	ap = c
	goto B
bp:
	fS = m.Env.PyObject_GetAttr(m, d, cS)
	a = m.M
	G = fS
	goto bq
br:
	fT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fU = m.G43
	if fT == fU {
		goto bs
	}
	H = 0
	W = p
	cY = b + 84
	cZ = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	c0 = 0
	ai = Fn4564(m, W, cY, cZ, c0)
	a = m.M
	if H == c0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	if ai == 0 {
		goto t
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	fV = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[80])))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if da == 0 {
		goto bu
	}
	fX = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c9)
	a = m.M
	k = fX
bv:
	db = 228
	if k == 0 {
		B = db
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, f0, b+80, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto v
	}
	aM = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		df = aM
		goto bx
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto v
	}
	df = de
bx:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aj == 0 {
		B = db
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto ai
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = di
	if di != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
by:
	f1 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[94])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dl == 0 {
		goto bz
	}
	f3 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, d, dk)
	a = m.M
	I = f3
bA:
	if I != 0 {
		goto bB
	}
	J = 229
	K = c
	L = c
	goto m
bs:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cU + 1
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cV {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cV + 1
bD:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	H = aL
	W = aK
	cY = b + 80
	cZ = 3
	goto bt
bu:
	fY = m.Env.PyObject_GetAttr(m, d, c9)
	a = m.M
	k = fY
	goto bv
bz:
	f4 = m.Env.PyObject_GetAttr(m, d, dk)
	a = m.M
	I = f4
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, f6, b+80, int32(-2147483646), int32(0))
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	if ak == 0 {
		B = 229
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	f7 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[84])))
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dt == 0 {
		goto bE
	}
	f9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	l = f9
bF:
	du = 231
	if l == 0 {
		B = du
		goto c
	}
	gb = m.G31
	if l == gb {
		goto an
	}
	gc = m.G30
	if l == gc {
		goto an
	}
	gd = m.G5
	if l != gd {
		goto bG
	}
an:
	ge = m.G31
	dw = base.B2i32(l == ge)
bH:
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if dw == 0 {
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
bI:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	q = m.Env.PyObject_VectorcallMethod(m, gg, b+80, int32(-2147483647), dA)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if q == 0 {
		B = du
		goto c
	}
	gh = m.G31
	if q == gh {
		goto aq
	}
	gi = m.G30
	if q == gi {
		goto aq
	}
	gj = m.G5
	if q != gj {
		goto bJ
	}
aq:
	gk = m.G31
	dE = base.B2i32(q == gk)
bK:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	if dE != 0 {
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bL:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	al = m.Env.PyObject_VectorcallMethod(m, gm, b+80, int32(-2147483647), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto as
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if al != 0 {
		goto bM
	}
	B = 232
	goto c
bE:
	ga = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	l = ga
	goto bF
bG:
	dv = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dv {
		dw = dv
		goto bH
	}
	x = 231
	y = l
	z = c
	goto e
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		t = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	if X == 1073741823 {
		t = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		t = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = c
	goto d
bJ:
	dD = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dD {
		dE = dD
		goto bK
	}
	x = 231
	y = q
	z = c
	goto e
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dL {
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dM
	if dM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
}
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bh, eX, aI, aJ, bi, aK, bj, aL, eY, eZ, bk, e0, bl, e1 int32
	var bm, aM, e2, ae, e3, e4, e5, af, bn, bo, ag, bp, aN, aO, bq, e6 int32
	var br, e7, bs, g, c, aP, aQ, bt, bu, bv, e8, aR, bw, e9, fa, n int32
	var bx, by, A, fb, bz, bA, bB, fc, fd, fe, ah, bC, bD, bE, ff, fg int32
	var fh, fi, bF, bG, bH, bI, fj, fk, u, fl, bJ, fm, bK, fn, fo, i int32
	var bL, bM, fp, aS, bN, ai, fq, fr, fs, bO, o, ft, aT, aU, aj, fu int32
	var fv, fw, bP, v, bQ, fx, fy, bR, fz, fA, bS, bT, bU, bV, bW, P int32
	var bX, bY, bZ, b0, fB, fC, aV, aW, b1, b2, b3, b4, aX, Q, b5, b6 int32
	var R, b7, b8, b9, ca, ak, aY, cb, cc, fD, cd, fE, ce, fF, fG, l int32
	var fH, fI, fJ, fK, cf, cg, ch, ci, cj, fL, aZ, fM, S, ck, cl, fN int32
	var fO, fP, cm, q, fQ, cn, fR, co, fS, fT, w, cp, cq, cr, cs, ct int32
	var cu, cv, fU, fV, al, cw, cx, cy, cz, T, fW, cA, fX, cB, fY, fZ int32
	var f0, f1, cC, h, f2, cD, f3, cE, f4, f5, f6, f7, cF, cG, f8, a0 int32
	var f9, U, cH, cI, ga, gb, gc, cJ, j, gd, cK, ge, cL, gf, gg, B int32
	var gh, gi, a1, a2, cM, cN, cO, cP, V, C, cQ, cR, cS, am, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, gj, gk, an, c2, c3, c4, c5, c6, gl int32
	var a3, gm, W, c7, c8, gn, gp, gq, c9, D, da, r, a4, gr, db, dc int32
	var a5, dd, X, de, a6, df, dg, dh, di, s, t, a7, dj, gs, a8, gt int32
	var Y, dk, dl, gu, gv, gw, dm, p, gx, dn, gy, do, gz, gA, E, gB int32
	var gC, a9, ba, dp, dq, dr, ds, Z, F, dt, du, dv, ao, dw, dx, dy int32
	var dz, dA, dB, dC, dD, gD, dE, gE, dF, dG, dH, ap, dI, dJ, dK, dL int32
	var dM, dN, G, aq, ar, gF, gG, as, dO, dP, dQ, dR, dS, dT, bb, gH int32
	var dU, dV, at, dW, dX, dY, dZ, d0, d1, au, d2, d3, d4, av, d5, d6 int32
	var d7, aw, d8, d9, ax, ay, az, aA, aB, aC, ea, eb, k, gI, ec, gJ int32
	var ed, gK, gL, H, gM, gN, bc, bd, ee, ef, eg, eh, aa, I, ei, ej int32
	var ek, aD, el, em, en, eo, ep, eq, er, es, gO, et, gP, eu, ev, ew int32
	var ex, be, ey, ez, eA, eB, eC, eD, eE, ab, ac, J, eF, eG, K, L int32
	var N, eH, eI, x, y, eJ, eK, eL, eM, eN, e, d, f, eO, gQ, bf int32
	var bg, aE, aF, eP, z, O, eQ, eR, aG, eS, eT, aH, eU, eV, ad int32
	var gR int64
	_, _, _, _ = e5, fb, fe, gG
	eW = m.G0
	b = eW - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bh = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eX
	gR = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gR
	if l3 == 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto j
	}
	if aI == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 38052
	fb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	bz = A + 5792
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 1 {
		goto aI
	}
	bA = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	if l2 < 1 {
		goto aK
	}
	bB = A + 24710
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, A+98279, b)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	bE = m.G1
	Fn4709(m, bE+38033, 275, bE+1425)
	a = m.M
	ad = 0
c:
	m.G0 = b + 112
	return ad
d:
	eQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aG == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH == 0 {
		ad = z
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		ad = z
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		ad = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ad = z
	goto c
K:
	if 1073741823 < bf {
		z = aE
		O = aF
		goto d
	}
	eP = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		z = aE
		O = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	z = aE
	O = aF
	goto d
a:
	eO = m.G1
	Fn4709(m, eO+38033, e, eO+1425)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = gQ
	bg = d
	aE = 0
	aF = f
	goto K
aM:
	ff = m.G31
	if n == ff {
		goto L
	}
	fg = m.G30
	if n == fg {
		goto L
	}
	fh = m.G5
	if n != fh {
		goto aN
	}
L:
	fi = m.G31
	bG = base.B2i32(n == fi)
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if bG == 0 {
		goto aP
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[107])))
	u = Fn4696(m, fk)
	a = m.M
	if u != 0 {
		goto aQ
	}
	e = 277
	d = c
	f = g
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		bu = aQ
		goto aR
	}
	bt = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	bu = bt
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		aR = bu
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = e8
aS:
	if 1073741823 < aR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
aT:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	n = m.Env.PyObject_VectorcallMethod(m, fa, b+96, int32(-2147483647), bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if n != 0 {
		goto aM
	}
	e = 276
	d = c
	f = g
	goto a
G:
	switch l2 + -1 {
	case 0:
		aN = 0
		goto O
	case 1:
		goto aU
	default:
		goto aF
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
H:
	aL = 0
	eY = m.G1
	eZ = Fn4877(m, l3, l1+l2<<2, b+96, aL, b+64, l2, aI, eY+38052, aL)
	a = m.M
	if eZ < aL {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk != 0 {
		aM = bk
		goto aV
	}
	e0 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bl {
		goto aW
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bl + 1
aW:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	aM = bm
aV:
	if l2 != 0 {
		g = aM
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e2 != 0 {
		g = aM
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 38052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 98896
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, ae+98279, b+32)
	a = m.M
	goto j
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto H
aE:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto I
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bq + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aN != 0 {
		g = aN
		goto e
	}
	e6 = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < br {
		goto a0
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = br + 1
a0:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	g = bs
	goto e
aU:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	aN = ag
	goto O
aG:
	bz = A + 6863
	goto aH
aI:
	bA = 1
	goto aJ
aK:
	bB = A + 98896
	goto aL
P:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	e = eL
	d = c
	f = eN
	goto a
f:
	if y == 0 {
		e = x
		d = c
		f = g
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		e = x
		d = c
		f = g
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		e = x
		d = c
		f = g
		goto a
	}
	eL = x
	eM = y
	eN = g
	goto P
g:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		x = K
		y = L
		goto f
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eI
	if eI != 0 {
		x = K
		y = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	x = K
	y = L
	goto f
h:
	eF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eF {
		goto Q
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eG
	if eG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if i == 0 {
		x = ab
		y = ac
		goto f
	}
	K = ab
	L = ac
	N = i
	goto g
R:
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	e = eC
	d = c
	f = eE
	goto a
m:
	gI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[105])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if ed == 0 {
		goto a2
	}
	gK = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	H = gK
a3:
	if H == 0 {
		goto a4
	}
	gM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gN = m.G43
	if gM == gN {
		goto a5
	}
	aa = k
	I = 0
	ei = b + 100
	ej = -2147483646
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	ek = 0
	aD = Fn4697(m, aa, ei, ej, ek)
	a = m.M
	if I == ek {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < el {
		goto n
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = em
	if em != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	ep = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ep {
		goto T
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eq
	if eq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	if aD != 0 {
		goto a7
	}
	e = 289
	d = c
	f = h
	goto a
U:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		e = aA
		d = c
		f = aC
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb == 0 {
		eC = aA
		eD = aB
		eE = aC
		goto R
	}
	e = aA
	d = c
	f = aC
	goto a
o:
	if ay == 0 {
		e = ax
		d = c
		f = az
		goto a
	}
	aA = ax
	aB = ay
	aC = az
	goto U
aN:
	bF = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto aO
	}
	ax = 276
	ay = n
	az = g
	goto o
aP:
	fD = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[101])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if ce == 0 {
		goto a8
	}
	fF = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	l = fF
a9:
	if l != 0 {
		goto ba
	}
	e = 279
	d = c
	f = g
	goto a
aQ:
	fl = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[108])))
	fm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bK == 0 {
		goto bb
	}
	fn = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	i = fn
bc:
	if i != 0 {
		goto bd
	}
	ab = 277
	ac = 0
	J = u
	goto h
bb:
	fo = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	i = fo
	goto bc
bd:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	fp = m.G1
	aS = 0
	bN = 278
	ai = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ai == aS {
		K = bN
		L = aS
		N = i
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[109])))
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fs = m.G17
	if fr == fs {
		o = ai
		goto be
	}
	bO = Fn4887(m, ai, fq)
	a = m.M
	if bO == 0 {
		K = bN
		L = aS
		N = i
		goto g
	}
	o = bO
be:
	ft = m.G1
	aT = 0
	aU = 278
	aj = m.Env.PyObject_Repr(m, g)
	a = m.M
	if aj == aT {
		ab = aU
		ac = aT
		J = o
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[109])))
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fw = m.G17
	if fv == fw {
		v = aj
		goto bf
	}
	bP = Fn4887(m, aj, fu)
	a = m.M
	if bP == 0 {
		ab = aU
		ac = aT
		J = o
		goto h
	}
	v = bP
bf:
	bQ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	fz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bT = 25
	bU = 31
	bV = 2
	bW = 7
	P = Fn4914(m, b+96, 4, fz+fA+26, bS<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bS)>>(uint(bV)%32))&bW|(bR<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bR)>>(uint(bV)%32))&bW))
	a = m.M
	if P == 0 {
		ab = aU
		ac = v
		J = o
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	fB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fC = m.G43
	if fB == fC {
		goto bg
	}
	aX = 0
	Q = i
	b5 = b + 80
	b6 = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	R = Fn4697(m, Q, b5, b6, 0)
	a = m.M
	Fn4672(m, aX)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	ak = 277
	if R == 0 {
		e = ak
		d = c
		f = g
		goto a
	}
	aY = 0
	Fn4743(m, R, aY, aY, aY)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		e = ak
		d = c
		f = g
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		e = ak
		d = c
		f = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = ak
	d = c
	f = g
	goto a
bg:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b1 + 1
bi:
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
bj:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	aX = aW
	Q = aV
	b5 = b + 76
	b6 = 2
	goto bh
a8:
	fG = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	l = fG
	goto a9
ba:
	fH = m.G31
	if l == fH {
		goto ab
	}
	fI = m.G30
	if l == fI {
		goto ab
	}
	fJ = m.G5
	if l != fJ {
		goto bk
	}
ab:
	fK = m.G31
	cg = base.B2i32(l == fK)
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto ac
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	if cg == 0 {
		h = g
		goto ad
	}
	cj = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[103])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[107])))
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fL, aZ, fM)
	a = m.M
	if S == 0 {
		goto bm
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		q = S
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ck + 1
	q = S
ae:
	fQ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[112])))
	fR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if co == 0 {
		goto bn
	}
	fS = m.T0[co].(func(*base.Module, int32, int32) int32)(m, q, cn)
	a = m.M
	w = fS
bo:
	if w != 0 {
		goto bp
	}
	aA = 280
	aB = q
	aC = g
	goto U
bk:
	cf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto bl
	}
	ax = 279
	ay = l
	az = g
	goto o
p:
	gd = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[105])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cL == 0 {
		goto bq
	}
	gf = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	B = gf
br:
	if B == 0 {
		goto bs
	}
	gh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = m.G43
	if gh == gi {
		goto bt
	}
	V = j
	C = 0
	cQ = b + 100
	cR = -2147483646
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	cS = 0
	am = Fn4697(m, V, cQ, cR, cS)
	a = m.M
	if C == cS {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cX {
		goto ag
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cY
	if cY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	if am != 0 {
		goto bv
	}
	e = 285
	d = c
	f = h
	goto a
bw:
	e = 282
	d = c
	f = T
	goto a
ad:
	f2 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[102])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f3)+76))
	if cE == 0 {
		goto bx
	}
	f4 = m.G5
	f5 = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, f4)
	a = m.M
	cF = f5
by:
	if 0 <= cF {
		goto bz
	}
	e = 283
	d = c
	f = h
	goto a
bm:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto ah
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cl, fO)
	a = m.M
	if fP != 0 {
		goto bA
	}
	e = 280
	d = c
	f = g
	goto a
ah:
	cm = Fn4712(m, aZ)
	a = m.M
	if cm != 0 {
		q = cm
		goto ae
	}
	e = 280
	d = c
	f = g
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bn:
	fT = m.Env.PyObject_GetAttr(m, q, cn)
	a = m.M
	w = fT
	goto bo
bp:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	cr = m.Env.PyObject_IsInstance(m, g, w)
	a = m.M
	if cr == -1 {
		K = 280
		L = 0
		N = w
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto aj
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if cr == 0 {
		goto bB
	}
	T = g
r:
	fW = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[101])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if cB == 0 {
		goto bC
	}
	fY = m.G30
	fZ = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, fY)
	a = m.M
	cC = fZ
bD:
	if cC < 0 {
		goto bw
	}
	h = T
	goto ad
bB:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bE:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	al = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483647), cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if al == 0 {
		e = 281
		d = c
		f = g
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		T = al
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		T = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	T = al
	goto r
bC:
	f0 = m.G30
	f1 = m.Env.PyObject_SetAttr(m, c, cA, f0)
	a = m.M
	cC = f1
	goto bD
bx:
	f6 = m.G5
	f7 = m.Env.PyObject_SetAttr(m, c, cD, f6)
	a = m.M
	cF = f7
	goto by
bz:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[103])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[104])))
	f9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, f8, a0, f9)
	a = m.M
	if U == 0 {
		goto bF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cH {
		j = U
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cH + 1
	j = U
	goto p
bF:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto al
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bG
	}
	e = 285
	d = c
	f = h
	goto a
al:
	cJ = Fn4712(m, a0)
	a = m.M
	if cJ != 0 {
		j = cJ
		goto p
	}
	e = 285
	d = c
	f = h
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bq:
	gg = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	B = gg
	goto br
am:
	Fn4888(m, D, b+92, b+88, b+84)
	a = m.M
	dj = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[103])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[114])))
	gt = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gs, a8, gt)
	a = m.M
	if Y == 0 {
		goto bH
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		p = Y
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk + 1
	p = Y
an:
	gx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[105])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if do == 0 {
		goto bI
	}
	gz = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	E = gz
bJ:
	if E == 0 {
		dU = p
		goto ao
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = m.G43
	if gB == gC {
		goto bK
	}
	Z = p
	F = 0
	dt = b + 100
	du = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	dv = 0
	ao = Fn4697(m, Z, dt, du, dv)
	a = m.M
	if F == dv {
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto s
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	dy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	if ao == 0 {
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dC {
		goto ar
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dD
	if dD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	gD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < dE {
		goto bM
	}
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(gE))) = dE + 1
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dH = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a7
	if ap == 0 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto u
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto v
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto at
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if gF == G {
		goto at
	}
	gG = m.Env.PyException_SetTraceback(m, ar, G)
	a = m.M
at:
	as = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ar
	if as == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	if aq == 0 {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	gH = m.G5
	e = 287
	d = gH
	f = h
	goto a
i:
	di = 0
	s = di
	t = di
	a7 = a4
	goto am
bs:
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if df <= 1073741823 {
		goto bN
	}
	e = 285
	d = c
	f = h
	goto a
bt:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cM {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cM + 1
bO:
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cN {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
bP:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto au
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	V = a1
	C = a2
	cQ = b + 96
	cR = 3
	goto bu
bv:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto av
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	an = m.Env.PyObject_VectorcallMethod(m, gk, b+96, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto aw
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if an == 0 {
		goto bR
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto ax
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	c6 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[103])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[114])))
	gm = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, gl, a3, gm)
	a = m.M
	if W == 0 {
		goto bS
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		k = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = c7 + 1
	k = W
	goto m
bR:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(D)+92))
	r = *(*int32)(unsafe.Add(a, uint32(da)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(da))) = a4
	if r == a4 {
		goto bT
	}
	gr = m.G5
	if r != gr {
		goto bU
	}
bT:
	if r == 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
bS:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto ay
	}
	gn = m.G11
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c8, gp)
	a = m.M
	if gq != 0 {
		goto bV
	}
	e = 289
	d = c
	f = h
	goto a
ay:
	c9 = Fn4712(m, a3)
	a = m.M
	if c9 != 0 {
		k = c9
		goto m
	}
	e = 289
	d = c
	f = h
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bU:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dd + 1
bW:
	X = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if X != 0 {
		goto bX
	}
	a6 = 0
az:
	s = a6
	t = a5
	a7 = r
	goto am
bX:
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < de {
		a6 = X
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = de + 1
	a6 = X
	goto az
bN:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	dh = 285
	if dg != 0 {
		e = dh
		d = c
		f = h
		goto a
	}
	eL = dh
	eM = j
	eN = h
	goto P
ao:
	dV = *(*int32)(unsafe.Add(a, uint32(D)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a7
	if at == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if t == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == d4 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
E:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == d7 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ax = 289
	ay = dU
	az = h
	goto o
t:
	dU = 0
	goto ao
bH:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bY
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dl, gv)
	a = m.M
	if gw == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dm = Fn4712(m, a8)
	a = m.M
	if dm == 0 {
		goto t
	}
	p = dm
	goto an
bI:
	gA = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	E = gA
	goto bJ
bK:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dp {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dp + 1
bZ:
	dq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dq {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dq + 1
b0:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		goto aA
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	Z = a9
	F = ba
	dt = b + 96
	du = 3
	goto bL
a2:
	gL = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	H = gL
	goto a3
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if ez <= 1073741823 {
		goto b1
	}
	e = 289
	d = c
	f = h
	goto a
a5:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee + 1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ef + 1
b3:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	aa = bc
	I = bd
	ei = b + 96
	ej = 3
	goto a6
a7:
	er = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	gO = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < et {
		goto b4
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = et + 1
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ex {
		z = ew
		O = h
		goto d
	}
	be = m.G5
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = ey
	bf = ey
	bg = be
	aE = be
	aF = h
	goto K
b1:
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	eB = 289
	if eA != 0 {
		e = eB
		d = c
		f = h
		goto a
	}
	eC = eB
	eD = k
	eE = h
	goto R
}
func Fn7311(m *base.Module, l0 int32) int32 {
	a := m.M
	var dB, e, dC, aY, dD, dE, dF, aZ, a0, al, ay, a1, a2, a3, a4, a5 int32
	var a6, az, dG, dH, dI, dJ, aA, a7, aB, a8, dK, a9, aC, dL, ba, dM int32
	var bb, bc, bd, be, bf, bg, bh, aD, h, J, bi, bj, aE, dN, dO, C int32
	var am, o, dP, dQ, bk, bl, dR, bm, bn, aF, K, dS, dT, aG, an, aH int32
	var aI, ao, ap, aJ, aK, aq, aL, dU, dV, bo, bp, ar, dW, as, bq, br int32
	var dX, bs, bt, aM, at, bu, dY, bv, bw, aN, aO, bx, by, bz, bA, bB int32
	var aP, L, dZ, d0, d1, bC, N, d2, bD, d3, bE, d4, bF, d5, bG, bH int32
	var d6, O, P, bI, bJ, bK, bL, bM, d7, bN, d8, d9, ea, eb, bO, Q int32
	var bP, bQ, bR, bS, ec, ed, bT, ee, ef, eg, eh, aQ, ei, ej, ek, el int32
	var aR, em, en, bU, eo, ep, eq, er, bV, es, bW, et, eu, R, ev, ew int32
	var ex, ey, ez, d, D, bX, eA, eB, eC, bY, bZ, E, b0, eD, eE, eF int32
	var b1, b2, S, eG, eH, eI, eJ, i, eK, eL, aS, b3, b4, eM, eN, eO int32
	var b5, b6, T, eP, eQ, eR, eS, p, eT, b7, eU, eV, eW, b8, b9, U int32
	var eX, eY, eZ, e0, q, e1, ca, e2, e3, e4, cb, cc, V, e5, e6, j int32
	var e7, e8, W, cd, au, ce, cf, cg, ch, ci, cj, X, e9, fa, fb, fc int32
	var r, fd, ck, fe, ff, fg, cl, cm, Y, fh, fi, k, fj, fk, l, fl int32
	var fm, Z, fn, av, cn, co, cp, cq, cr, cs, ct, cu, aa, fo, fp, fq int32
	var fr, s, fs, cv, ft, fu, fv, cw, cx, ab, fw, fx, n, fy, fz, ac int32
	var fA, fB, aw, cy, cz, cA, cB, cC, cD, ad, fC, fD, fE, fF, t, fG int32
	var cE, fH, fI, fJ, cF, cG, aT, fK, fL, fM, fN, fO, cH, fP, fQ, cI int32
	var fR, fS, fT, fU, u, cJ, fV, fW, fX, fY, cK, cL, ae, fZ, f0, f1 int32
	var f2, v, f3, cM, f4, f5, f6, cN, cO, af, f7, f8, f9, ga, w, gb int32
	var cP, gc, gd, ge, cQ, cR, ag, gf, gg, gh, gi, x, gj, cS, gk, gl int32
	var gm, cT, cU, ah, gn, gp, gq, gr, y, gs, cV, gt, gu, gv, cW, cX int32
	var F, cY, gw, gx, gy, cZ, c0, G, c1, gz, gA, gB, c2, c3, H, c4 int32
	var gC, gD, gE, c5, c6, ai, gF, gG, gH, gI, z, gJ, c7, gK, gL, gM int32
	var c8, c9, aj, gN, gO, gP, gQ, A, gR, da, gS, gT, gU, db, dc, ak int32
	var gV, gW, gX, gY, B, gZ, dd, g0, g1, g2, de, df, I, dg, g3, g4 int32
	var g5, dh, di, dj, dk, dl, dm, dn, do, dp, dq, f, g, dr, ds, dt int32
	var g6, g7, g8, aU, aV, du, dv, b, c, g9, dw, ha, hb, aW, dx, ax int32
	var hc, dy, dz, hd, he, hf, hg, hh, hi, dA, aX int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dK, eK, eT, e1, fd, fs, fG, f3, gb, gj, gs, gJ, gR, gZ
	dB = m.G0
	e = dB - 256
	m.G0 = e
	dC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[115])))
	if aY == 0 {
		goto R
	}
	if aY != l0 {
		goto S
	}
	aX = 0
g:
	m.G0 = e + 256
	return aX
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
T:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[115]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[116]))) = al
	ay = 0
	if al != 0 {
		goto U
	}
	b = 1
	c = ay
a:
	g9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[115])))
	if dw == 0 {
		goto V
	}
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[116])))
	if c^1|base.B2i32(hb == 0) != 0 {
		ax = dw
		goto W
	}
	aW = m.G1
	Fn7320(m, aW+54545, b, aW+2004)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[115])))
	if dx == 0 {
		goto d
	}
	ax = dx
W:
	hc = m.G1
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[115]))) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dy {
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz
	if dz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
d:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[115])))
	if hi != 0 {
		goto X
	}
	dA = -1
Y:
	aX = dA
	goto g
S:
	dD = m.G1
	dE = m.G6
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetString(m, dF, dD+97155)
	a = m.M
	aX = -1
	goto g
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + 1
Z:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[117]))) = a3
	if a3 == 0 {
		b = 1
		c = ay
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[118]))) = a5
	if a5 == 0 {
		b = 1
		c = ay
		goto a
	}
	a6 = 0
	az = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[117])))
	dI = m.Env.PyObject_SetAttrString(m, dG, az+83040, dH)
	a = m.M
	if !(a6 <= dI) {
		b = 1
		c = a6
		goto a
	}
	dJ = m.G7
	aA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if aA&-65536 == 51314688 {
		goto aa
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aA)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aB + 54550
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aB + 50801
	a8 = e + 48
	dK = m.Env.PyOS_snprintf(m, a8, int32(200), aB+74492, e+a7)
	a = m.M
	a9 = 1
	aC = 0
	dL = m.Env.PyErr_WarnEx(m, aC, a8, a9)
	a = m.M
	if dL < aC {
		b = a9
		c = aC
		goto a
	}
aa:
	ba = 0
	dM = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[119]))) = bb
	if bb == 0 {
		b = 1
		c = ba
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+98896, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[120]))) = be
	if be == 0 {
		b = 1
		c = bc
		goto a
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyUnicode_FromStringAndSize(m, bg+98896, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[121]))) = bh
	if bh == 0 {
		b = 1
		c = bf
		goto a
	}
	aD = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aD, int32(2135))
	a = m.M
	if h == aD {
		b = 1
		c = aD
		goto a
	}
	J = h + 16
	bi = 0
	bj = bi
	aE = bi
ab:
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+463456+aE))))
	C = bj
	am = dO | 65280
	o = aE + 1
ac:
	if am&1 == 0 {
		goto ad
	}
	dP = m.G1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+463456+o))))
	*(*uint8)(unsafe.Add(a, uint32(J+C))) = uint8(dQ)
	bk = 1
	ao = C + bk
	ap = o + bk
ae:
	if 2135 <= uint32(ao) {
		goto af
	}
	if am&512 == 0 {
		bj = ao
		aE = ap
		goto ab
	}
	C = ao
	am = int32(uint32(am) >> 1)
	o = ap
	goto ac
af:
	if ap != 1536 {
		goto ag
	}
	aJ = 0
	aK = aJ
	aq = aJ
	aL = aJ
ah:
	dU = m.G1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+462976+aq))))
	bo = dV & 127
	bp = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, J+aK, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ar
	if ar == bp {
		as = ar
		goto h
	}
	if uint32(aL) < 14 {
		as = ar
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	as = dW
h:
	if as != 0 {
		goto ai
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	b = 1
	c = 0
	goto a
ad:
	bl = o + 2
	dR = m.G1
	bm = dR + 463456 + o
	bn = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	aF = bn & 255
	K = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if bn <= -1 {
		goto aj
	}
	aG = bl
	an = K
	aH = aF
j:
	aI = an + 3
	if aI == 0 {
		goto ak
	}
	base.MemoryCopy(m, J+C, J+(C-(aH+an))+-3, aI)
ak:
	ao = aI + C
	ap = aG
	goto ae
aj:
	if !(base.I32_extend8_s(K) < 0) {
		aG = bl
		an = K & 31
		aH = K<<2&384 + aF
		goto j
	}
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+463456+o+2))))
	aG = o + 3
	an = dT
	aH = K<<7&16256 + aF
	goto j
ag:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+73750)
	a = m.M
	aU = 1
	aV = 0
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		b = aU
		c = aV
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		b = aU
		c = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aU
	c = aV
	goto a
al:
	aM = bs
	at = -52
am:
	bu = m.G1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bu+463392+at+52))))
	bv = dY & 511
	bw = m.Env.PyBytes_FromStringAndSize(m, J+aM, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu+830308+at+600))) = bw
	if bw != 0 {
		goto an
	}
	aN = 1
	aO = 0
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		b = aN
		c = aO
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		b = aN
		c = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aN
	c = aO
	goto a
ai:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX+830308+aq+140))) = as
	bs = aK + bo
	bt = aL + 1
	if bt != 102 {
		aK = bs
		aq = aq + 4
		aL = bt
		goto ah
	}
	goto al
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aP = 140
ap:
	L = 0
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+830308+aP)))
	d1 = m.Env.PyObject_Hash(m, d0)
	a = m.M
	if d1 == -1 {
		goto aq
	}
	bC = aP + 4
	if bC == 600 {
		goto ar
	}
	aP = bC
	goto ap
an:
	bz = at + 4
	if bz != 0 {
		aM = aM + bv
		at = bz
		goto am
	}
	goto ao
ar:
	N = 1
	d2 = m.G1
	bD = m.Env.PyLong_FromLong(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[122]))) = bD
	if bD == 0 {
		b = N
		c = L
		goto a
	}
	d3 = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[123]))) = bE
	if bE == 0 {
		b = N
		c = L
		goto a
	}
	d4 = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[124]))) = bF
	if bF == 0 {
		b = N
		c = L
		goto a
	}
	d5 = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[125]))) = bG
	if bG == 0 {
		b = N
		c = L
		goto a
	}
	bH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bH == 0 {
		goto e
	}
	d6 = m.G1
	O = m.Env.PyUnicode_FromStringAndSize(m, d6+89535, int32(9))
	a = m.M
	if O == 0 {
		goto e
	}
	P = m.Env.PyObject_GetItem(m, bH, O)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if P == 0 {
		goto e
	}
	bK = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	if bK == -1 {
		goto e
	}
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[126]))) = bK
as:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea != 0 {
		goto c
	}
	eb = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	bO = 1
	Q = m.Env.PyTuple_Pack(m, bO, e)
	a = m.M
	if Q == 0 {
		goto at
	}
	bP = m.G1
	bQ = Fn7312(m, 0, bP+729472, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[127]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		bT = bQ
		goto au
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
av:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[127])))
	bT = ed
au:
	if bT != 0 {
		goto n
	}
at:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto n
	}
	b = 1
	c = bO
	goto a
aq:
	b = 1
	c = L
	goto a
e:
	bN = 1
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[126]))) = bN
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto as
	}
	b = 1
	c = bN
	goto a
c:
	dt = 1
	b = dt
	c = dt
	goto a
n:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		goto c
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[128])))
	if eh == 0 {
		goto aw
	}
	aQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[115])))
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130])))
	el = m.Env.PyObject_SetAttr(m, ei, ej, ek)
	a = m.M
	if el < 0 {
		goto c
	}
aw:
	aR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aR == 0 {
		goto c
	}
	em = m.G1
	en = m.Env.PyDict_GetItemString(m, aR, em+54550)
	a = m.M
	if en != 0 {
		goto ax
	}
	bU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
	ep = m.Env.PyDict_SetItemString(m, aR, bU+54550, eo)
	a = m.M
	if ep < 0 {
		goto c
	}
ax:
	eq = Fn7313(m)
	a = m.M
	if eq < 0 {
		goto c
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = er
	bV = 1
	es = m.G1
	bW = m.Env.PyTuple_FromArray(m, e+48, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[131]))) = bW
	if bW == 0 {
		b = 1
		c = bV
		goto a
	}
	et = Fn7314(m)
	a = m.M
	if et < 0 {
		goto c
	}
	eu = Fn7315(m)
	a = m.M
	if eu < 0 {
		goto c
	}
	R = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ez
	d = 1
	D = Fn7316(m, e+48)
	a = m.M
	if D == 0 {
		b = 7
		c = d
		goto a
	}
	bX = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[116])))
	eB = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	eC = m.Env.PyDict_SetItem(m, eA, eB, D)
	a = m.M
	if 0 <= eC {
		goto ay
	}
	f = 7
	g = D
b:
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		b = f
		c = d
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		b = f
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = f
	c = d
	goto a
ay:
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		b = 10
		c = d
		goto a
	}
	b0 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[116])))
	eE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[138])))
	eF = m.Env.PyDict_SetItem(m, eD, eE, E)
	a = m.M
	if !(0 <= eF) {
		f = 10
		g = E
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	S = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[132])))
	eH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[139])))
	eI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	eJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	i = Fn7317(m, S+729264, eG, eH, eI, eJ)
	a = m.M
	if i == 0 {
		b = 12
		c = d
		goto a
	}
	eK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	eL = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aS
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b3 + 1
az:
	b4 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[116])))
	eN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[132])))
	eO = m.Env.PyDict_SetItem(m, eM, eN, i)
	a = m.M
	if !(0 <= eO) {
		f = 12
		g = i
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	T = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	eR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[116])))
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	p = Fn7317(m, T+729280, eP, eQ, eR, eS)
	a = m.M
	if p == 0 {
		b = 22
		c = d
		goto a
	}
	eT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	b7 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[116])))
	eV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[133])))
	eW = m.Env.PyDict_SetItem(m, eU, eV, p)
	a = m.M
	if !(0 <= eW) {
		f = 22
		g = p
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto r
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	U = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	eY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	eZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[116])))
	e0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	q = Fn7317(m, U+729296, eX, eY, eZ, e0)
	a = m.M
	if q == 0 {
		b = 28
		c = d
		goto a
	}
	e1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	ca = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[116])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[142])))
	e4 = m.Env.PyDict_SetItem(m, e2, e3, q)
	a = m.M
	if !(0 <= e4) {
		f = 28
		g = q
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	V = 31
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[132])))
	j = Fn7318(m, e6)
	a = m.M
	if j == 0 {
		b = V
		c = d
		goto a
	}
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[142])))
	W = Fn7318(m, e8)
	a = m.M
	if W == 0 {
		goto aA
	}
	cd = m.G52
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = W
	au = Fn7319(m, j, e+48|4, -2147483645)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if au == 0 {
		b = V
		c = d
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	X = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	fa = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	fb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[116])))
	fc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
	r = Fn7317(m, X+729312, e9, fa, fb, fc)
	a = m.M
	if r != 0 {
		goto aB
	}
	b = 33
	c = d
	goto a
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		b = ab
		c = d
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		b = ab
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = ab
	c = d
	goto a
aA:
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		b = V
		c = d
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		b = V
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = V
	c = d
	goto a
aB:
	fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ck = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[116])))
	ff = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[144])))
	fg = m.Env.PyDict_SetItem(m, fe, ff, r)
	a = m.M
	if !(0 <= fg) {
		f = 33
		g = r
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	Y = 37
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[132])))
	k = Fn7318(m, fi)
	a = m.M
	if k == 0 {
		b = Y
		c = d
		goto a
	}
	fj = m.G17
	fk = m.G36
	l = m.Env.PyNumber_Or(m, fk, fj)
	a = m.M
	if l == 0 {
		goto f
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[144])))
	Z = Fn7318(m, fm)
	a = m.M
	if Z == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Z
	fn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fn
	av = Fn7319(m, k, e+52, -2147483646)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if av == 0 {
		b = Y
		c = d
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	aa = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[146])))
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[139])))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147])))
	s = Fn7317(m, aa+729328, fo, fp, fq, fr)
	a = m.M
	if s != 0 {
		goto aE
	}
	b = 39
	c = d
	goto a
f:
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		b = Y
		c = d
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		b = Y
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = Y
	c = d
	goto a
aD:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
aE:
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[116])))
	fu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[146])))
	fv = m.Env.PyDict_SetItem(m, ft, fu, s)
	a = m.M
	if !(0 <= fv) {
		f = 39
		g = s
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	ab = 42
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[132])))
	n = Fn7318(m, fx)
	a = m.M
	if n == 0 {
		b = ab
		c = d
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[146])))
	ac = Fn7318(m, fz)
	a = m.M
	if ac == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fB
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ac
	aw = Fn7319(m, n, e+52, -2147483646)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto D
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aw == 0 {
		b = ab
		c = d
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
E:
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[139])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	fF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	t = Fn7317(m, ad+729344, fC, fD, fE, fF)
	a = m.M
	if t == 0 {
		b = 46
		c = d
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cE = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[116])))
	fI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[149])))
	fJ = m.Env.PyDict_SetItem(m, fH, fI, t)
	a = m.M
	if !(0 <= fJ) {
		f = 46
		g = t
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	aT = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[116])))
	fL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[151])))
	fM = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[124])))
	fN = m.Env.PyDict_SetItem(m, fK, fL, fM)
	a = m.M
	if !(0 <= fN) {
		b = 55
		c = d
		goto a
	}
	fO = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[152])))
	fP = m.G36
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cI == 0 {
		goto aF
	}
	fR = m.G36
	fS = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, fR, cH)
	a = m.M
	u = fS
aG:
	if u != 0 {
		goto aH
	}
	b = 56
	c = d
	goto a
aF:
	fT = m.G36
	fU = m.Env.PyObject_GetAttr(m, fT, cH)
	a = m.M
	u = fU
	goto aG
aH:
	cJ = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[116])))
	fW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[153])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fY = m.Env.PyDict_SetItem(m, fV, fW, fX)
	a = m.M
	if !(0 <= fY) {
		f = 56
		g = u
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	ae = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[154])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[139])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[116])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[155])))
	v = Fn7317(m, ae+729360, fZ, f0, f1, f2)
	a = m.M
	if v == 0 {
		b = 60
		c = d
		goto a
	}
	f3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cM = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[116])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[154])))
	f6 = m.Env.PyDict_SetItem(m, f4, f5, v)
	a = m.M
	if !(0 <= f6) {
		f = 60
		g = v
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	af = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[156])))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[139])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[116])))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[157])))
	w = Fn7317(m, af+729376, f7, f8, f9, ga)
	a = m.M
	if w == 0 {
		b = 103
		c = d
		goto a
	}
	gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[116])))
	gd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[156])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, w)
	a = m.M
	if !(0 <= ge) {
		f = 103
		g = w
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto I
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	ag = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	gg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[139])))
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[116])))
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159])))
	x = Fn7317(m, ag+729392, gf, gg, gh, gi)
	a = m.M
	if x == 0 {
		b = 106
		c = d
		goto a
	}
	gj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cS = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[116])))
	gl = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[158])))
	gm = m.Env.PyDict_SetItem(m, gk, gl, x)
	a = m.M
	if !(0 <= gm) {
		f = 106
		g = x
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	ah = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[160])))
	gp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139])))
	gq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
	y = Fn7317(m, ah+729408, gn, gp, gq, gr)
	a = m.M
	if y == 0 {
		b = 112
		c = d
		goto a
	}
	gs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cV = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[116])))
	gu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[160])))
	gv = m.Env.PyDict_SetItem(m, gt, gu, y)
	a = m.M
	if !(0 <= gv) {
		f = 112
		g = y
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		b = 172
		c = d
		goto a
	}
	cY = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[116])))
	gx = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[162])))
	gy = m.Env.PyDict_SetItem(m, gw, gx, F)
	a = m.M
	if !(0 <= gy) {
		f = 172
		g = F
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto L
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b = 173
		c = d
		goto a
	}
	c1 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[116])))
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[163])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, G)
	a = m.M
	if !(0 <= gB) {
		f = 173
		g = G
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto M
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		b = 174
		c = d
		goto a
	}
	c4 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[116])))
	gD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[164])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, H)
	a = m.M
	if !(0 <= gE) {
		f = 174
		g = H
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	ai = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	gG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[139])))
	gH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[116])))
	gI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[165])))
	z = Fn7317(m, ai+729424, gF, gG, gH, gI)
	a = m.M
	if z == 0 {
		b = 178
		c = d
		goto a
	}
	gJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	c7 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[116])))
	gL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[134])))
	gM = m.Env.PyDict_SetItem(m, gK, gL, z)
	a = m.M
	if !(0 <= gM) {
		f = 178
		g = z
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	aj = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[135])))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[116])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[166])))
	A = Fn7317(m, aj+729440, gN, gO, gP, gQ)
	a = m.M
	if A == 0 {
		b = 196
		c = d
		goto a
	}
	gR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	da = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[116])))
	gT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[135])))
	gU = m.Env.PyDict_SetItem(m, gS, gT, A)
	a = m.M
	if !(0 <= gU) {
		f = 196
		g = A
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ak = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[136])))
	gW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[139])))
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[116])))
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	B = Fn7317(m, ak+729456, gV, gW, gX, gY)
	a = m.M
	if B == 0 {
		b = 208
		c = d
		goto a
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	dd = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[116])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[136])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, B)
	a = m.M
	if !(0 <= g2) {
		f = 208
		g = B
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto c
	}
	dg = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[168])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, I)
	a = m.M
	if !(0 <= g5) {
		f = 1
		g = I
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dh {
		goto d
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = di
	if di != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
V:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto d
	}
	he = m.G1
	hf = m.G3
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+54545)
	a = m.M
	goto d
X:
	dA = 0
	goto Y
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, fm, b, fn, a8, a9, bU, ba, fo, fp, Y, aK, fq, fr, fs, aL int32
	var bV, as, ft, bW, fu, bX, fv, aM, fw, fx, fy, bY, bZ, fz, K, b0 int32
	var bb, w, aN, b1, b2, k, b3, b4, b5, b6, at, aO, Z, fA, bc, aa int32
	var fB, b7, bd, b8, be, b9, fC, B, bf, C, am, D, o, n, l, x int32
	var y, ca, fD, bg, fE, au, cb, cc, fF, fG, fH, cd, E, fI, fJ, bh int32
	var bi, ce, cf, cg, ch, an, av, ci, cj, ck, u, cl, cm, cn, co, cp int32
	var fK, fL, cq, bj, cr, cs, ct, cu, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var aw, fU, aP, bk, cv, d, cw, cx, cy, fV, bl, fW, ax, cz, cA, fX int32
	var fY, fZ, cB, F, f0, f1, bm, bn, cC, cD, cE, cF, ay, cG, ao, cH int32
	var cI, r, cJ, cK, cL, cM, cN, cO, f2, f3, cP, bo, cQ, cR, cS, cT int32
	var f4, f5, f6, f7, f8, f9, ga, gb, az, bp, bq, aQ, cU, p, cV, cW int32
	var v, cX, cY, cZ, gc, br, gd, aA, c0, c1, ge, gf, gg, c2, c3, c4 int32
	var G, gh, gi, bs, bt, c5, c6, c7, c8, aB, c9, ap, da, db, s, dc int32
	var dd, de, df, dg, dh, gj, gk, di, bu, dj, dk, dl, dm, gl, gm, gn int32
	var gp, gq, gr, gs, gt, aC, bv, bw, aR, dn, z, do, dp, dq, gu, bx int32
	var gv, aD, dr, ds, gw, gx, gy, dt, H, gz, gA, by, bz, du, dv, dw int32
	var dx, dy, aE, aq, dz, dA, c, dB, dC, dD, dE, dF, dG, gB, gC, gD int32
	var dH, bA, dI, dJ, dK, gE, gF, gG, gH, gI, dL, bB, gJ, dM, dN, gK int32
	var aF, L, dO, dP, gL, gM, dQ, dR, dS, dT, gN, gO, gP, gQ, bC, A int32
	var gR, gS, gT, gU, dU, dV, dW, dX, dY, gV, bD, gW, aG, dZ, d0, gX int32
	var gY, gZ, d1, I, g0, g1, ab, d2, g2, g3, bE, bF, d3, d4, d5, d6 int32
	var d7, aH, ar, d8, d9, J, ea, eb, ec, ed, ee, ef, eg, aS, eh, g4 int32
	var g5, ei, ej, N, ek, el, t, em, en, eo, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, ep, eq, bG, bH, bI, bJ, bK, bL, bM, bN, a1, a2, e, f int32
	var q, g, h, i, j, aI, g6, ac, O, g7, er, g8, g9, ha, hb, hc int32
	var bO, es, et, bP, hd, eu, bQ, ev, he, hf, bR, hg, a3, ew, a4, ex int32
	var ey, ez, eA, a5, eB, eC, eD, eE, eF, eG, eH, a6, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, eY, P, Q, R, S, T, U, V, W, X, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, a7 int32
	var ff, fg, fh, aJ int32
	var hh, hi, hj, fi, bS int64
	var fj, fk, fl float64
	_, _ = fs, fy
	bT = 0
	fm = m.G0
	b = fm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	fn = m.G1
	hh = *(*int64)(unsafe.Add(a, uint32(fn)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	if l3 == bT {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto b
	}
	if a8 == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 67248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 98896
	fw = m.G10
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aM+98279, b)
	a = m.M
b:
	fh = m.G1
	Fn7465(m, fh+67244, 745, fh+1473)
	a = m.M
	aJ = 0
d:
	m.G0 = b + 96
	return aJ
X:
	b0 = 746
	if K != 0 {
		goto aH
	}
	bb = 0
	b3 = bb
	b4 = bb
	b5 = b0
	b6 = bb
aI:
	at = 0
	ad = b3
	ae = at
	af = b4
	ag = b5
	ah = b6
	ai = at
	aj = at
	ak = at
	al = at
c:
	eY = m.G1
	Fn7465(m, eY+67244, ag, eY+1473)
	a = m.M
	P = ad
	Q = ae
	R = af
	S = 0
	T = ah
	U = ai
	V = aj
	W = ak
	X = al
e:
	if R == 0 {
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eZ {
		goto m
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e0
	if e0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e1 {
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e2
	if e2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		aJ = S
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ff {
		aJ = S
		goto d
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fg
	if fg != 0 {
		aJ = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aJ = S
	goto d
aJ:
	fz = m.Env.PyObject_GetAttr(m, as, bW)
	a = m.M
	K = fz
	goto X
aK:
	if Y == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto b
u:
	ft = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[170])))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if bX == 0 {
		goto aJ
	}
	fv = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, as, bW)
	a = m.M
	K = fv
	goto X
V:
	if l2 != 1 {
		goto aG
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	as = aL
	goto u
W:
	ba = 0
	fo = m.G1
	fp = Fn7598(m, l3, l1+l2<<2, b+64, ba, b+60, l2, a8, fo+67248, ba)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fp < ba {
		goto aK
	}
	if l2 != 0 {
		as = Y
		goto u
	}
	if Y != 0 {
		as = Y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 67248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 98896
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aK+98279, b+32)
	a = m.M
	goto b
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	goto W
Y:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	ad = eO
	ae = eP
	af = eQ
	ag = eS
	ah = eT
	ai = eU
	aj = eV
	ak = eW
	al = eX
	goto c
a:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	g6 = m.G22
	if aI == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g6)))
	if ac != O {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = 0
	a4 = aI
aO:
	ex = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ex {
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ey
	if ey != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ez + 1
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bf
	if a5 == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if B != 0 {
		goto aQ
	}
	P = e
	Q = f
	R = w
	S = k
	T = k
	U = g
	V = h
	W = i
	X = j
	goto e
g:
	e = a1
	f = y
	q = a2
	g = x
	h = o
	i = n
	j = l
	goto a
y:
	a1 = D
	a2 = 750
	goto g
z:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bG
	f = bI
	q = bJ
	g = bK
	h = bL
	i = bM
	j = bN
	goto a
Z:
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		e = aT
		f = aV
		q = aW
		g = aX
		h = aY
		i = aZ
		j = a0
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		e = aT
		f = aV
		q = aW
		g = aX
		h = aY
		i = aZ
		j = a0
		goto a
	}
	bG = aT
	bH = aU
	bI = aV
	bJ = aW
	bK = aX
	bL = aY
	bM = aZ
	bN = a0
	goto z
aa:
	a1 = d
	a2 = 751
	goto g
A:
	e = d
	f = p
	q = 754
	g = v
	h = z
	i = n
	j = l
	goto a
ab:
	e = d
	f = p
	q = eo
	g = v
	h = z
	i = c
	j = L
	goto a
ac:
	aT = d
	aU = em
	aV = p
	aW = en
	aX = v
	aY = z
	aZ = c
	a0 = L
	goto Z
B:
	eo = 757
	goto ab
aR:
	N = 0
	if 1073741823 < aN {
		ad = N
		ae = N
		af = N
		ag = b0
		ah = N
		ai = N
		aj = N
		ak = N
		al = N
		goto c
	}
	ek = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	el = 746
	t = 0
	if ek != 0 {
		ad = t
		ae = t
		af = t
		ag = el
		ah = t
		ai = t
		aj = t
		ak = t
		al = t
		goto c
	}
	eO = t
	eP = t
	eQ = t
	eR = K
	eS = el
	eT = t
	eU = t
	eV = t
	eW = t
	eX = t
	goto Y
aS:
	aO = b + 68
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	bc = fA
aT:
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if aa == 0 {
		goto aU
	}
	fB = m.G5
	if aa != fB {
		goto aV
	}
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if b7 != 0 {
		bc = b7
		goto aT
	}
	bd = 0
	B = bd
	bf = bd
	C = bd
aW:
	am = 0
	D = am
	o = am
	n = am
	l = am
	x = am
	y = am
C:
	ca = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[171])))
	bg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[172])))
	fE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bg, fE)
	a = m.M
	if au == 0 {
		goto aX
	}
	cb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cb {
		E = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cb + 1
	E = au
ad:
	fI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fJ = m.G43
	if fI == fJ {
		goto aY
	}
	an = 0
	av = E
	ci = -2147483647
	cj = aO
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ck = 0
	u = Fn7449(m, av, cj, ci, ck)
	a = m.M
	if an == ck {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cl {
		goto D
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cm
	if cm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	cn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ae:
	if u == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fK = m.G36
	fL = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[173])))
	if cp != fK {
		goto a0
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bj&1 == 0 {
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if cr <= 1073741823 {
		goto a2
	}
	d = u
E:
	if D == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	cy = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[171])))
	bl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[172])))
	fW = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bl, fW)
	a = m.M
	if ax == 0 {
		goto a3
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		F = ax
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cz + 1
	F = ax
af:
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f1 = m.G43
	if f0 == f1 {
		goto a4
	}
	ay = F
	cG = -2147483647
	ao = 0
	cH = aO
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cI = 0
	r = Fn7449(m, ay, cH, cG, cI)
	a = m.M
	if ao == cI {
		goto G
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto G
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	cN = 751
	if r == 0 {
		a1 = d
		a2 = cN
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G36
	f3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[173])))
	if cO != f2 {
		goto a6
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bo&1 == 0 {
		goto a7
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if cQ <= 1073741823 {
		goto a8
	}
	p = r
H:
	if y == 0 {
		goto I
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto I
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	v = Fn7637(m, d, p, 0)
	a = m.M
	if v != 0 {
		goto a9
	}
	e = d
	f = p
	q = 752
	g = x
	h = o
	i = n
	j = l
	goto a
aH:
	w = m.Env.PyObject_GetIter(m, K)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if w == 0 {
		goto aR
	}
	if 1073741823 < aN {
		goto ah
	}
	b1 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b1
	if b1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	b2 = 0
	k = m.Env.PyList_New(m, b2)
	a = m.M
	if k != 0 {
		goto aS
	}
	b3 = b2
	b4 = w
	b5 = 747
	b6 = 0
	goto aI
aV:
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
ba:
	be = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b9 + 1
bb:
	fC = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	B = fC
	bf = aa
	C = be
	goto aW
aX:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bc
	}
	fF = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cc, fG)
	a = m.M
	if fH == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cd = Fn7466(m, bg)
	a = m.M
	if cd == 0 {
		goto y
	}
	E = cd
	goto ad
aY:
	bh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cf {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cf + 1
be:
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	an = bi
	av = bh
	ci = 2
	cj = b + 64
	goto aZ
aj:
	if 1073741823 < bk {
		d = aP
		goto E
	}
	cv = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		d = aP
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = aP
	goto E
h:
	if aw != 0 {
		goto bf
	}
	aT = D
	aU = u
	aV = y
	aW = 750
	aX = x
	aY = o
	aZ = n
	a0 = l
	goto Z
a0:
	fR = m.G35
	if cp != fR {
		goto bg
	}
	fj = *(*float64)(unsafe.Add(a, uint32(u)+8))
	fS = m.Env.PyFloat_FromDouble(m, base.F64_add(fj, fj))
	a = m.M
	aw = fS
	goto h
a1:
	if bj&-8 != 8 {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bj&2 != 0 {
		goto bi
	}
	cu = ct
bj:
	fM = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cu)<<1)
	a = m.M
	aw = fM
	goto h
a2:
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	aP = u
	bk = cs
	goto aj
bh:
	fN = m.G36
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+48))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fQ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, u, cq)
	a = m.M
	aw = fQ
	goto h
bi:
	cu = 0 - ct
	goto bj
bg:
	fT = m.Env.PyNumber_Multiply(m, u, cq)
	a = m.M
	aw = fT
	goto h
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = aw
	bk = fU
	goto aj
a3:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bk
	}
	fX = m.G11
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cA, fY)
	a = m.M
	if fZ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cB = Fn7466(m, bl)
	a = m.M
	if cB == 0 {
		goto aa
	}
	F = cB
	goto af
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
bl:
	cD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cD + 1
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	ay = bm
	cG = 2
	ao = bn
	cH = b + 64
	goto a5
J:
	gh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gi = m.G43
	if gh == gi {
		goto bn
	}
	aB = G
	c9 = -2147483647
	ap = 0
	da = aO
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	db = 0
	s = Fn7449(m, aB, da, c9, db)
	a = m.M
	if ap == db {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	de = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
al:
	dg = 753
	if s == 0 {
		e = d
		f = p
		q = dg
		g = v
		h = o
		i = n
		j = l
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gj = m.G36
	gk = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[173])))
	if dh != gj {
		goto bp
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bu&1 == 0 {
		goto bq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if dj <= 1073741823 {
		goto br
	}
	z = s
L:
	if o == 0 {
		goto M
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < do {
		goto M
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dp
	if dp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dq = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[171])))
	bx = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[172])))
	gv = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bx, gv)
	a = m.M
	if aD == 0 {
		goto bs
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dr {
		H = aD
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dr + 1
	H = aD
am:
	gz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gA = m.G43
	if gz == gA {
		goto bt
	}
	dy = -2147483647
	aE = H
	aq = 0
	dz = aO
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	dA = 0
	c = Fn7449(m, aE, dz, dy, dA)
	a = m.M
	if aq == dA {
		goto N
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
N:
	dD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dD {
		goto an
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dE
	if dE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	if c == 0 {
		goto A
	}
	if n == 0 {
		goto O
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = m.G36
	gD = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[174])))
	if gB != gC {
		goto P
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA&1 == 0 {
		goto bv
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		L = c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dI + 1
	L = c
ao:
	if l == 0 {
		goto Q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto Q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G36
	if gL != gM {
		goto bw
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dQ&1 == 0 {
		goto bx
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		A = c
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
	A = c
ap:
	gR = m.G31
	if A == gR {
		goto aq
	}
	gS = m.G30
	if A == gS {
		goto aq
	}
	gT = m.G5
	if A != gT {
		goto by
	}
aq:
	gU = m.G31
	dV = base.B2i32(A == gU)
bz:
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dY = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[171])))
	bD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[175])))
	gW = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bD, gW)
	a = m.M
	if aG == 0 {
		goto bA
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dZ {
		I = aG
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ + 1
	I = aG
as:
	g0 = m.G30
	g1 = m.G31
	if dV != 0 {
		goto bB
	}
	ab = g0
bC:
	d2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d2 + 1
bD:
	g2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g3 = m.G43
	if g2 == g3 {
		goto bE
	}
	d7 = -2147483643
	aH = I
	ar = 0
	d8 = b + 64 | 4
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	d9 = 0
	J = Fn7449(m, aH, d8, d7, d9)
	a = m.M
	if ar == d9 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ea {
		goto R
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eb
	if eb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	ee = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
au:
	if J == 0 {
		goto B
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eg <= aS {
		goto av
	}
	if aS <= eg>>1 {
		goto av
	}
	eh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eh {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eh + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(g4+aS<<2))) = J
bH:
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ei {
		D = d
		o = z
		n = c
		l = L
		x = v
		y = p
		goto C
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ej
	if ej != 0 {
		D = d
		o = z
		n = c
		l = L
		x = v
		y = p
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	D = d
	o = z
	n = c
	l = L
	x = v
	y = p
	goto C
bI:
	if 1073741823 < bp {
		a1 = d
		a2 = cN
		goto g
	}
	c3 = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c3
	c4 = 751
	if c3 != 0 {
		e = d
		f = y
		q = c4
		g = x
		h = o
		i = n
		j = l
		goto a
	}
	bG = d
	bH = r
	bI = y
	bJ = c4
	bK = x
	bL = o
	bM = n
	bN = l
	goto z
aw:
	if 1073741823 < bq {
		p = aQ
		goto H
	}
	cU = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		p = aQ
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	p = aQ
	goto H
i:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if az == 0 {
		goto bI
	}
	bq = bp
	aQ = az
	goto aw
a6:
	f9 = m.G35
	if cO != f9 {
		goto bJ
	}
	fk = *(*float64)(unsafe.Add(a, uint32(r)+8))
	ga = m.Env.PyFloat_FromDouble(m, base.F64_add(fk, fk))
	a = m.M
	az = ga
	goto i
a7:
	if bo&-8 != 8 {
		goto bK
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bo&2 != 0 {
		goto bL
	}
	cT = cS
bM:
	f4 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cT)<<1)
	a = m.M
	az = f4
	goto i
a8:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	bq = cR
	aQ = r
	goto aw
bK:
	f5 = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+48))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	f8 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, r, cP)
	a = m.M
	az = f8
	goto i
bL:
	cT = 0 - cS
	goto bM
bJ:
	gb = m.Env.PyNumber_Multiply(m, r, cP)
	a = m.M
	az = gb
	goto i
a9:
	if x == 0 {
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	cZ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[171])))
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[172])))
	gd = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gc, br, gd)
	a = m.M
	if aA == 0 {
		goto bN
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		G = aA
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0 + 1
	G = aA
	goto J
bN:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto ax
	}
	ge = m.G11
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, c1, gf)
	a = m.M
	if gg != 0 {
		goto bO
	}
	e = d
	f = p
	q = 753
	g = v
	h = o
	i = n
	j = l
	goto a
ax:
	c2 = Fn7466(m, br)
	a = m.M
	if c2 != 0 {
		G = c2
		goto J
	}
	e = d
	f = p
	q = 753
	g = v
	h = o
	i = n
	j = l
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bn:
	bs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c5 + 1
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c6 + 1
bQ:
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c7 {
		goto ay
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c8
	if c8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	aB = bs
	c9 = 2
	ap = bt
	da = b + 64
	goto bo
j:
	if aF != 0 {
		L = aF
		goto ao
	}
	e = d
	f = p
	q = 755
	g = v
	h = z
	i = c
	j = l
	goto a
bR:
	gK = m.Env.PyLong_FromLong(m, int32(uint32(bB)>>1))
	a = m.M
	aF = gK
	goto j
bS:
	if 1073741823 < bv {
		e = d
		f = p
		q = dg
		g = v
		h = o
		i = n
		j = l
		goto a
	}
	dM = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dM
	dN = 753
	if dM == 0 {
		bG = d
		bH = s
		bI = p
		bJ = dN
		bK = v
		bL = o
		bM = n
		bN = l
		goto z
	}
	e = d
	f = p
	q = dN
	g = v
	h = o
	i = n
	j = l
	goto a
az:
	if 1073741823 < bw {
		z = aR
		goto L
	}
	dn = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dn
	if dn != 0 {
		z = aR
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = aR
	goto L
k:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if aC == 0 {
		goto bS
	}
	bw = bv
	aR = aC
	goto az
bp:
	gr = m.G35
	if dh != gr {
		goto bT
	}
	fl = *(*float64)(unsafe.Add(a, uint32(s)+8))
	gs = m.Env.PyFloat_FromDouble(m, base.F64_add(fl, fl))
	a = m.M
	aC = gs
	goto k
bq:
	if bu&-8 != 8 {
		goto bU
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bu&2 != 0 {
		goto bV
	}
	dm = dl
bW:
	gl = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dm)<<1)
	a = m.M
	aC = gl
	goto k
br:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	bw = dk
	aR = s
	goto az
bU:
	gm = m.G36
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+48))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	gq = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, s, di)
	a = m.M
	aC = gq
	goto k
bV:
	dm = 0 - dl
	goto bW
bT:
	gt = m.Env.PyNumber_Multiply(m, s, di)
	a = m.M
	aC = gt
	goto k
bs:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bX
	}
	gw = m.G11
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, ds, gx)
	a = m.M
	if gy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dt = Fn7466(m, bx)
	a = m.M
	if dt == 0 {
		goto A
	}
	H = dt
	goto am
bt:
	by = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = du + 1
bY:
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dv + 1
bZ:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto aA
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	dy = 2
	aE = by
	aq = bz
	dz = b + 64
	goto bu
P:
	gJ = m.Env.PyNumber_Rshift(m, c, dH)
	a = m.M
	aF = gJ
	goto j
bv:
	dJ = bA & 2
	dK = int32(uint32(bA) >> 3)
	if dK == 1 {
		goto b0
	}
	if dK != 2 {
		goto b1
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fi = hi<<30 | hj
	if dJ != 0 {
		goto b2
	}
	bS = fi
b3:
	if bS < 0 {
		goto P
	}
	gE = m.Env.PyLong_FromLongLong(m, int64(uint64(bS)>>1))
	a = m.M
	aF = gE
	goto j
b0:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dJ != 0 {
		goto b4
	}
	bB = dL
b5:
	if 0 <= bB {
		goto bR
	}
	goto P
b1:
	gF = m.G36
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+48))
	gI = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	aF = gI
	goto j
b2:
	bS = 0 - fi
	goto b3
b4:
	bB = 0 - dL
	goto b5
aB:
	if bC != 0 {
		A = bC
		goto ap
	}
	eo = 756
	goto ab
bw:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[174])))
	gQ = m.Env.PyNumber_And(m, c, gP)
	a = m.M
	bC = gQ
	goto aB
bx:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dQ&2 == 0 {
		dT = dS
		goto b6
	}
	dT = 1073741824 - dS
b6:
	gN = m.Env.PyLong_FromLong(m, dT&1)
	a = m.M
	bC = gN
	goto aB
by:
	dU = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= dU {
		dV = dU
		goto bz
	}
	em = A
	en = 756
	goto ac
bA:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto b7
	}
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, d0, gY)
	a = m.M
	if gZ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	d1 = Fn7466(m, bD)
	a = m.M
	if d1 == 0 {
		goto B
	}
	I = d1
	goto as
bB:
	ab = g1
	goto bC
bE:
	bE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d3 + 1
b8:
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
b9:
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	d7 = 6
	aH = bE
	ar = bF
	d8 = b + 64
	goto bF
av:
	g5 = m.Env.PyList_Append(m, k, J)
	a = m.M
	if g5 != -1 {
		goto bH
	}
	em = J
	en = 757
	goto ac
f:
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bf
	if a6 == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eI {
		goto T
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eJ
	if eJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	if C == 0 {
		goto U
	}
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if B == 0 {
		ad = e
		ae = f
		af = w
		ag = q
		ah = k
		ai = g
		aj = h
		ak = i
		al = j
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eM {
		ad = e
		ae = f
		af = w
		ag = q
		ah = k
		ai = g
		aj = h
		ak = i
		al = j
		goto c
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eN
	if eN != 0 {
		ad = e
		ae = f
		af = w
		ag = q
		ah = k
		ai = g
		aj = h
		ak = i
		al = j
		goto c
	}
	eO = e
	eP = f
	eQ = w
	eR = B
	eS = q
	eT = k
	eU = g
	eV = h
	eW = i
	eX = j
	goto Y
aN:
	g7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	er = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if er&67108864 == 0 {
		goto ca
	}
	g8 = Fn7599(m, ac, O)
	a = m.M
	bR = g8
aD:
	if bR == 0 {
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	a3 = hg
aE:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = ew
	if a3 == ew {
		goto v
	}
	a4 = a3
	goto aO
ca:
	g9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	if -1 < ha {
		goto l
	}
	if -1 < er {
		goto l
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if hb&1073741824 == 0 {
		goto l
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if hc&64 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if bO == 0 {
		goto cb
	}
	es = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if es < 1 {
		goto f
	}
	et = es
	bP = bO + 16
cc:
	hd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if hd == O {
		a3 = aI
		goto aE
	}
	eu = et + -1
	if eu == 0 {
		goto f
	}
	et = eu
	bP = bP + 4
	goto cc
l:
	hf = m.Env.PyErr_GivenExceptionMatches(m, ac, O)
	a = m.M
	bR = hf
	goto aD
cb:
	bQ = ac
cd:
	if bQ == 0 {
		goto ce
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if ev != O {
		bQ = ev
		goto cd
	}
	a3 = aI
	goto aE
ce:
	he = m.G14
	bR = base.B2i32(O == he)
	goto aD
aQ:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(eF <= 1073741823) {
		P = e
		Q = f
		R = w
		S = k
		T = k
		U = g
		V = h
		W = i
		X = j
		goto e
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eG
	if eG != 0 {
		P = e
		Q = f
		R = w
		S = k
		T = k
		U = g
		V = h
		W = i
		X = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	P = e
	Q = f
	R = w
	S = k
	T = k
	U = g
	V = h
	W = i
	X = j
	goto e
}
func Fn9981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, fe, b, c, ff, fg, bR, fh, fi, fj, N, bS, bT, fk, fl, q int32
	var bU, bV, bW, bX, bY, fm, fn, i, bZ, a9, b0, b1, b2, b3, fo, fp int32
	var b4, b5, aD, b6, fq, b7, ba, b8, b9, ag, fr, fs, ft, fu, bb, ca int32
	var cb, cc, fv, fw, fx, aE, cd, bc, ce, bd, cf, cg, ah, ai, ch, ci int32
	var n, cj, ck, fy, be, E, aj, cl, fz, fA, cm, cn, co, cp, cq, w int32
	var p, fB, ak, fC, fD, bf, fE, fF, fG, fH, cr, bg, fI, fJ, cs, t int32
	var fK, fL, fM, fN, fO, bh, ct, cu, cv, fP, aF, fQ, fR, cw, aG, cx int32
	var cy, fS, cz, cA, aH, cB, cC, fT, fU, cD, aI, cE, bi, fV, fW, cF int32
	var fX, aJ, fY, fZ, f0, cG, f1, f2, cH, f3, f4, f5, cI, aK, cJ, cK int32
	var f6, f7, F, bj, f8, f9, ga, aL, cL, cM, cN, gb, cO, cP, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, cQ, cR, al, cS, gn, gp, cT int32
	var cU, aM, gq, cV, d, bk, am, x, gr, gs, cW, gt, bl, cX, bm, cY int32
	var bn, cZ, bo, c0, c1, gu, gv, gw, c2, c3, c4, c5, c6, gx, c7, aN int32
	var aO, c8, c9, O, da, db, gy, gz, r, dc, dd, G, u, de, df, gA int32
	var gB, h, dg, bp, dh, di, dj, dk, gC, gD, dl, dm, aP, dn, gE, do int32
	var bq, dp, dq, an, gF, gG, gH, gI, br, dr, ds, gJ, gK, gL, aQ, dt int32
	var bs, du, bt, dv, dw, ao, ap, dx, dy, o, dz, dA, gM, bu, y, aq int32
	var dB, gN, gO, dC, dD, dE, dF, dG, ar, as, bv, dH, dI, bw, dJ, dK int32
	var bx, v, by, dL, gP, dM, bz, dN, gQ, dO, gR, dP, bA, gS, dQ, gT int32
	var gU, H, dR, dS, dT, dU, dV, dW, P, dX, dY, gV, gW, s, dZ, d0 int32
	var bB, d1, gX, gY, gZ, g0, d2, d3, d4, d5, d6, d7, bC, g1, g2, d8 int32
	var aR, at, d9, aS, ea, g3, g4, bD, eb, g5, ec, aT, ed, ee, ef, eg int32
	var eh, ei, g6, ej, ek, g7, g8, g9, el, em, en, au, eo, ha, hb, ep int32
	var eq, aU, hc, er, es, k, bE, z, hd, he, et, hf, bF, eu, bG, ev int32
	var bH, ew, bI, ex, ey, hg, hh, hi, ez, eA, hj, hk, eB, bJ, eC, eD int32
	var eE, bK, hl, aV, eF, eG, hm, bL, hn, Q, eH, eI, ho, eJ, eK, eL int32
	var hp, hq, hr, R, S, T, U, eM, aW, hs, ht, hu, bM, hv, hw, hx int32
	var hy, hz, hA, hB, V, eN, eO, hC, eP, bN, eQ, eR, eS, eT, hD, eU int32
	var eV, hE, W, X, Y, I, J, K, L, eW, Z, aa, ab, ac, ad, ae int32
	var eX, eY, eZ, e0, hF, e1, e2, hG, hH, hI, av, aw, ax, bO, aX, aY int32
	var aZ, a0, a1, a2, e3, e4, ay, az, aA, aB, aC, a3, a4, a5, a6, a7 int32
	var e5, e6, A, B, C, D, e7, e8, e9, fa, fb, fc, e, f, g, hJ int32
	var fd, j, l, a8, hK, bP, bQ int32
	_, _, _, _, _, _ = fu, fx, gI, gL, g9, hI
	af = 0
	fe = m.G0
	b = fe - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ff {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	default:
		bP = b
		bQ = af
	}
B:
	m.G0 = bP + 112
	return bQ
r:
	hK = *(*int32)(unsafe.Add(a, uint32(a8)+100))
	bP = a8
	bQ = hK
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	Fn9782(m, j)
	a = m.M
	a8 = l
	goto r
a:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hJ == 0 {
		j = e
		l = f
		goto b
	}
	fd = m.G1
	Fn9940(m)
	a = m.M
	Fn9771(m, fd+17373, g, fd+2156)
	a = m.M
	j = e
	l = f
	goto b
f:
	if A == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e8
	if e8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		goto t
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fa
	if fa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if D == 0 {
		e = l0
		f = b
		g = B
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		e = l0
		f = b
		g = B
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		e = l0
		f = b
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = l0
	f = b
	g = B
	goto a
C:
	e5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e5 {
		A = a4
		B = a5
		C = a6
		D = a7
		goto f
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6
	if e6 != 0 {
		A = a4
		B = a5
		C = a6
		D = a7
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	A = a4
	B = a5
	C = a6
	D = a7
	goto f
i:
	if ay == 0 {
		A = az
		B = aA
		C = aB
		D = aC
		goto f
	}
	a3 = ay
	a4 = az
	a5 = aA
	a6 = aB
	a7 = aC
	goto C
D:
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e3 {
		ay = aX
		az = aY
		aA = aZ
		aB = a1
		aC = a2
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e4
	if e4 != 0 {
		ay = aX
		az = aY
		aA = aZ
		aB = a1
		aC = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ay = aX
	az = aY
	aA = aZ
	aB = a1
	aC = a2
	goto i
g:
	bO = 0
	aX = av
	aY = bO
	aZ = aw
	a0 = ax
	a1 = bO
	a2 = bO
	goto D
E:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		goto F
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e0
	if e0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	hF = Fn9908(m)
	a = m.M
	if hF != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	e1 = m.G1
	if E != 0 {
		goto aC
	}
	e2 = 24710
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	hG = m.G25
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, e1+49421, b+80)
	a = m.M
aB:
	A = E
	B = 1085
	C = 0
	D = 0
	goto f
G:
	av = 0
	aw = 1106
	ax = eX
	goto g
h:
	if ac == 0 {
		ay = Z
		az = aa
		aA = ab
		aB = ad
		aC = ae
		goto i
	}
	aX = Z
	aY = aa
	aZ = ab
	a0 = ac
	a1 = ad
	a2 = ae
	goto D
c:
	eW = 0
	Z = eW
	aa = eW
	ab = I
	ac = J
	ad = K
	ae = L
	goto h
d:
	I = W
	J = X
	K = 0
	L = Y
	goto c
j:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < eV {
		j = l0
		l = b
		goto b
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = eV + 1
	j = l0
	l = b
	goto b
k:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		j = l0
		l = b
		goto b
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = eT + 1
	j = l0
	l = b
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ht = m.G20
	hu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[176])))
	if hs != ht {
		goto aE
	}
	hv = Fn9982(m, aW, bM)
	a = m.M
	V = hv
I:
	if V != 0 {
		goto aF
	}
	e = l0
	f = b
	g = 1114
	goto a
e:
	eM = 0
	Z = R
	aa = eM
	ab = S
	ac = T
	ad = eM
	ae = U
	goto h
J:
	if el == 0 {
		goto H
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = em
	en = m.Env.PyList_New(m, em)
	a = m.M
	if en != 0 {
		goto aG
	}
	e = l0
	f = b
	g = 1105
	goto a
u:
	x = bk
K:
	if am != 0 {
		goto aH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gr != gs {
		goto aI
	}
	if cW <= x {
		goto l
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(gt+x<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cX < 1073741824 {
		bn = bl
		cZ = cX
		goto L
	}
	bo = bl
M:
	c7 = bo
	aN = x + 1
aJ:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c7
	if aO == 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c8 {
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c9
	if c9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
v:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = da + 1
aK:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	r = m.Env.PyObject_VectorcallMethod(m, gz, b+104, int32(-2147483647), db)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	G = 0
	u = 1122
	if r == G {
		W = u
		X = d
		Y = G
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = de + 1
aL:
	df = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	h = m.Env.PyObject_VectorcallMethod(m, gB, b+104, int32(-2147483646), int32(0))
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto w
	}
	bp = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		di = bp
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto w
	}
	di = dh
aM:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if h == 0 {
		W = u
		X = d
		Y = G
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gC = m.G21
	if dk == gC {
		goto aN
	}
	gD = m.G20
	if dk != gD {
		goto aO
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dl != 2 {
		an = dl
		goto O
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dn {
		do = dm
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dn + 1
	gE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	do = gE
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(do)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dp <= 1073741823 {
		bt = bq
		dv = dp
		dw = aP
		goto P
	}
	ao = bq
	ap = aP
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		ar = ao
		as = ap
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy == 0 {
		dE = h
		dF = ao
		dG = ap
		goto R
	}
	ar = ao
	as = ap
m:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	dH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dH {
		goto S
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dI
	if dI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
S:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	dJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dJ {
		goto T
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = dK
	if dK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
T:
	bx = 1123
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v == 0 {
		W = bx
		X = d
		Y = G
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dL {
		dM = by
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dL + 1
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dM = gP
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dM
	bz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dN {
		dO = bz
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dO = gQ
aR:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dO
	gR = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[180])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dQ == 0 {
		goto aS
	}
	gT = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bA, dP)
	a = m.M
	H = gT
aT:
	if H == 0 {
		R = v
		S = bx
		T = d
		U = G
		goto e
	}
	dR = 0
	dS = m.Env.PySequence_Contains(m, H, v)
	a = m.M
	if dR <= dS {
		goto aU
	}
	Z = v
	aa = H
	ab = bx
	ac = d
	ad = 0
	ae = dR
	goto h
aV:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cB + 1
aW:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[181])))
	cD = m.Env.PyObject_VectorcallMethod(m, fU, b+104, int32(-2147483647), cC)
	a = m.M
	Fn9747(m, aH)
	a = m.M
	if cD != 0 {
		goto aX
	}
	e = l0
	f = b
	g = 1088
	goto a
U:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		goto aY
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = cy + 1
aY:
	if aG == 0 {
		j = l0
		l = b
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cz {
		j = l0
		l = b
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cA
	if cA != 0 {
		j = l0
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	j = l0
	l = b
	goto b
n:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[182])))
	cw = Fn9919(m, aF, fR)
	a = m.M
	if 0 <= cw {
		goto aZ
	}
	e = l0
	f = b
	g = 1086
	goto a
V:
	if cv != 0 {
		goto U
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aF = fP
	goto n
o:
	cs = 1086
	t = m.Env.PyObject_RichCompare(m, p, ak, int32(3))
	a = m.M
	if t == 0 {
		e = l0
		f = b
		g = cs
		goto a
	}
	fK = m.G31
	if t == fK {
		goto W
	}
	fL = m.G30
	if t == fL {
		goto W
	}
	fM = m.G5
	if t != fM {
		goto a0
	}
W:
	fN = m.G31
	bh = base.B2i32(t == fN)
a1:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	if bh < 0 {
		e = l0
		f = b
		g = cs
		goto a
	}
	cv = bh
	goto V
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	if l2 == bg {
		goto a2
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d = cr
	bk = fJ
	am = fI
	goto u
az:
	if l2 != 0 {
		goto k
	}
	e = l0
	f = b
	g = 1115
	goto a
ay:
	if l2 != 0 {
		goto j
	}
	e = l0
	f = b
	g = 1112
	goto a
ax:
	fg = m.G5
	if l2 == fg {
		goto a3
	}
	bR = 1074
	if l2 == 0 {
		e = l0
		f = b
		g = bR
		goto a
	}
	fh = m.G1
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	m.Env.PyErr_SetString(m, fj, fh+30419)
	a = m.M
	e = l0
	f = b
	g = bR
	goto a
a3:
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bS + 1
a4:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	q = m.Env.PyObject_VectorcallMethod(m, fl, b+104, int32(-2147483647), bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	bW = 1085
	if q == 0 {
		e = l0
		f = b
		g = bW
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bX + 1
a5:
	bY = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	i = m.Env.PyObject_VectorcallMethod(m, fn, b+104, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto x
	}
	a9 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		b1 = a9
		goto a6
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0
a6:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if i == 0 {
		e = l0
		f = b
		g = bW
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = m.G21
	if b3 == fo {
		goto a7
	}
	fp = m.G20
	if b3 != fp {
		goto a8
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b4 != 2 {
		ag = b4
		goto Z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		b7 = b5
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b6 + 1
	fq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = fq
a9:
	ba = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if b8 <= 1073741823 {
		bd = ba
		cf = aD
		cg = b8
		goto aa
	}
	ah = ba
	ai = aD
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		w = ah
		p = ai
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci == 0 {
		co = ah
		cp = ai
		cq = i
		goto ac
	}
	w = ah
	p = ai
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	fB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[183])))
	fC = m.G5
	if ak != fC {
		goto ba
	}
	fD = m.G5
	if p != fD {
		goto o
	}
	aF = w
	goto n
ac:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	w = co
	p = cp
	goto p
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(fy)+112))
	E = m.T0[be].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if E != 0 {
		goto bc
	}
	eY = 0
	goto E
ae:
	av = 0
	aw = 1085
	ax = i
	goto g
a8:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n != 0 {
		goto bb
	}
	goto ae
aa:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cg + 1
	ah = bd
	ai = cf
	goto ab
bd:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cd + 1
be:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741824 <= ce {
		ah = bc
		ai = aE
		goto ab
	}
	bd = bc
	cf = aE
	cg = ce
	goto aa
Z:
	if ag < 3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fr = m.G1
	fs = m.G25
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, fr+98363, b+48)
	a = m.M
	goto ae
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b9 == 2 {
		goto bd
	}
	ag = b9
	goto Z
bf:
	bb = 0
	ca = 1085
	if ag < bb {
		av = bb
		aw = ca
		ax = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	cb = m.G1
	if ag == 1 {
		goto bg
	}
	cc = 24710
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb + cc
	fv = m.G25
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, cb+49421, b+64)
	a = m.M
	av = bb
	aw = ca
	ax = i
	goto g
bg:
	cc = 98896
	goto bh
bc:
	aj = m.T0[be].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aj == 0 {
		eY = 1
		goto E
	}
	cl = 0
	fz = m.T0[be].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fA = Fn9907(m, fz, 2)
	a = m.M
	if !(cl <= fA) {
		a3 = aj
		a4 = E
		a5 = 1085
		a6 = n
		a7 = cl
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		w = aj
		p = E
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		w = aj
		p = E
		goto p
	}
	co = aj
	cp = E
	cq = n
	goto ac
ba:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fE = m.G35
	if bf == fE {
		goto o
	}
	fF = m.G36
	if bf != fF {
		goto bi
	}
	if p == ak {
		aF = w
		goto n
	}
	goto o
bi:
	fG = m.G17
	if bf != fG {
		goto o
	}
	if p == ak {
		aF = w
		goto n
	}
	fH = m.Env.PyUnicode_Equal(m, p, ak)
	a = m.M
	cv = base.B2i32(fH == 0)
	goto V
a2:
	I = 1127
	J = cr
	K = 0
	L = bg
	goto c
a0:
	fO = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bh = fO
	goto a1
aZ:
	if cw == 0 {
		goto aV
	}
	goto U
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cD
	Fn9891(m, l1, b+96, b+92, b+88)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cE + 1
bj:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[184])))
	cF = m.Env.PyObject_VectorcallMethod(m, fW, b+104, int32(-2147483647), bi)
	a = m.M
	Fn9747(m, aI)
	a = m.M
	if cF == bi {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cF
	fX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9747(m, fX)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9747(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9747(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	f0 = m.G1
	cG = 1098
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[183])))
	cH = Fn9919(m, f1, f2)
	a = m.M
	if cH < aJ {
		e = l0
		f = b
		g = cG
		goto a
	}
	if cH == 0 {
		goto af
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[185])))
	cI = Fn9919(m, f4, f5)
	a = m.M
	if cI < 0 {
		e = l0
		f = b
		g = cG
		goto a
	}
	if cI == 0 {
		goto af
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	cK = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[187])))
	F = m.Env.PyObject_VectorcallMethod(m, f7, b+104, int32(-2147483646), int32(0))
	a = m.M
	Fn9747(m, aK)
	a = m.M
	if F != 0 {
		goto bm
	}
	e = l0
	f = b
	g = 1102
	goto a
af:
	cR = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cR != 0 {
		goto bn
	}
	e = l0
	f = b
	g = 1120
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	gj = m.G31
	if F == gj {
		goto ag
	}
	gk = m.G30
	if F == gk {
		goto ag
	}
	gl = m.G5
	if F != gl {
		goto bo
	}
ag:
	gm = m.G31
	el = base.B2i32(F == gm)
	goto J
bk:
	bj = 0
	Fn9747(m, bj)
	a = m.M
	Fn9747(m, bj)
	a = m.M
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn9892(m, l1, f9)
	a = m.M
	if ga == bj {
		goto bp
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cL
	if aL == cL {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		goto bq
	}
	gc = m.G5
	*(*int32)(unsafe.Add(a, uint32(gc))) = cP + 1
bq:
	Fn9747(m, gb)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9893(m, l1, gd, ge, gf)
	a = m.M
	j = l0
	l = b
	goto b
bp:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9893(m, l1, gg, gh, gi)
	a = m.M
	e = l0
	f = b
	g = 1093
	goto a
bo:
	cQ = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= cQ {
		el = cQ
		goto J
	}
	e = l0
	f = b
	g = 1103
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cR
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gn = m.G20
	if cS == gn {
		goto br
	}
	gp = m.G21
	if cS != gp {
		goto bs
	}
br:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		cU = 0
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cT + 1
	cU = 0
bt:
	d = al
	bk = 0
	am = cU
	goto u
bs:
	aM = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if aM == 0 {
		e = l0
		f = b
		g = 1121
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	if cV != 0 {
		d = aM
		bk = -1
		am = cV
		goto u
	}
	av = 0
	aw = 1121
	ax = aM
	goto g
ah:
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto ai
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	ei = 0
	g6 = Fn9908(m)
	a = m.M
	if g6 != 0 {
		I = u
		J = d
		K = y
		L = ei
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ef
	ej = m.G1
	if y != 0 {
		goto bu
	}
	ek = 24710
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej + ek
	g7 = m.G25
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, ej+49421, b+32)
	a = m.M
	I = u
	J = d
	K = y
	L = ei
	goto c
z:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eb {
		ec = bD
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eb + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ec = g5
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aN
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aT == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bP = b
	bQ = ec
	goto B
bx:
	I = 1125
	J = d
	K = 0
	L = bC
	goto c
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < c6 {
		j = l0
		l = b
		goto b
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = c6 + 1
	j = l0
	l = b
	goto b
aH:
	c0 = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c0 != 0 {
		c7 = c0
		aN = x
		goto aJ
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto l
	}
	gu = m.G22
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = Fn9795(m, c1, gv)
	a = m.M
	if gw != 0 {
		goto by
	}
	c2 = 0
	I = 1121
	J = d
	K = c2
	L = c2
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cZ + 1
	bo = bn
	goto M
aI:
	if cW <= x {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cY {
		bo = bm
		goto M
	}
	bn = bm
	cZ = cY
	goto L
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
R:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	ar = dF
	as = dG
	goto m
aO:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		R = h
		S = u
		T = d
		U = G
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto ak
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	gM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(gM)+112))
	y = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if y != 0 {
		goto bz
	}
	ef = 0
	goto ah
P:
	*(*int32)(unsafe.Add(a, uint32(bt))) = dv + 1
	ao = bt
	ap = dw
	goto Q
bA:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dt + 1
bB:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	du = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741824 <= du {
		ao = bs
		ap = aQ
		goto Q
	}
	bt = bs
	dv = du
	dw = aQ
	goto P
O:
	if an < 3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gF = m.G1
	gG = m.G25
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, gF+98363, b)
	a = m.M
	R = h
	S = u
	T = d
	U = G
	goto e
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dq == 2 {
		goto bA
	}
	an = dq
	goto O
bC:
	br = 0
	if an < br {
		R = h
		S = u
		T = d
		U = br
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	dr = m.G1
	if an == 1 {
		goto bD
	}
	ds = 24710
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr + ds
	gJ = m.G25
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, dr+49421, b+16)
	a = m.M
	R = h
	S = u
	T = d
	U = br
	goto e
bD:
	ds = 98896
	goto bE
bz:
	aq = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aq == 0 {
		ef = 1
		goto ah
	}
	dB = 0
	gN = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gO = Fn9907(m, gN, 2)
	a = m.M
	if !(dB <= gO) {
		Z = dB
		aa = aq
		ab = u
		ac = d
		ad = y
		ae = o
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		ar = aq
		as = y
		goto m
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		ar = aq
		as = y
		goto m
	}
	dE = o
	dF = aq
	dG = y
	goto R
aS:
	gU = m.Env.PyObject_GetAttr(m, bA, dP)
	a = m.M
	H = gU
	goto aT
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto al
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	if dS != 1 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dX + 1
bF:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dY
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	s = m.Env.PyObject_VectorcallMethod(m, gW, b+104, int32(-2147483647), dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d0
	if d0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	bB = 1124
	if s == 0 {
		d1 = 0
		I = bB
		J = d
		K = d1
		L = d1
		goto c
	}
	gX = m.G31
	if s == gX {
		goto ao
	}
	gY = m.G30
	if s == gY {
		goto ao
	}
	gZ = m.G5
	if s != gZ {
		goto bG
	}
ao:
	g0 = m.G31
	d5 = base.B2i32(s == g0)
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	if d5 != 0 {
		goto z
	}
	bC = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d8 = m.Env.PySequence_Contains(m, g1, g2)
	a = m.M
	if d8 < bC {
		W = bB
		X = d
		Y = bC
		goto d
	}
	if d8 != 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if d9 <= aS {
		goto aq
	}
	if aS <= d9>>1 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ea {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ea + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aS + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(g3+aS<<2))) = aR
	x = aN
	goto K
bG:
	d2 = 0
	d3 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if d2 <= d3 {
		d5 = d3
		goto bH
	}
	d4 = 0
	Z = d4
	aa = s
	ab = bB
	ac = d
	ad = d4
	ae = d2
	goto h
aq:
	g4 = m.Env.PyList_Append(m, at, aR)
	a = m.M
	if g4 != -1 {
		x = aN
		goto K
	}
	goto bx
bu:
	ek = 98896
	goto bv
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eo = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ha = m.G20
	if eo == ha {
		goto bJ
	}
	hb = m.G21
	if eo != hb {
		goto bK
	}
bJ:
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ep {
		eq = 0
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ep + 1
	eq = 0
bL:
	es = 0
	k = au
	bE = eq
bM:
	z = es
ar:
	if bE != 0 {
		goto bN
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	he = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hd != he {
		goto bO
	}
	if et <= z {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(hf+z<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if eu < 1073741824 {
		bH = bF
		ew = eu
		goto as
	}
	bI = bF
at:
	eE = bI
	bK = z + 1
bP:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eE
	Fn9747(m, hl)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eF {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	eG = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hm
	bL = 0
	hn = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[190])))
	Q = m.Env.PyObject_VectorcallMethod(m, hn, b+104, int32(-2147483646), bL)
	a = m.M
	Fn9747(m, aV)
	a = m.M
	eH = 1107
	if Q == bL {
		W = eH
		X = k
		Y = bL
		goto d
	}
	eI = 0
	ho = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eJ = Fn9895(m, Q, ho)
	a = m.M
	if eJ < eI {
		R = Q
		S = eH
		T = k
		U = eI
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	if eJ == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	z = bK
	goto ar
bK:
	aU = m.Env.PyObject_GetIter(m, au)
	a = m.M
	if aU == 0 {
		e = l0
		f = b
		g = 1106
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hc)+112))
	if er == 0 {
		eX = aU
		goto G
	}
	es = -1
	k = aU
	bE = er
	goto bM
q:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hj == 0 {
		goto H
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = Fn9977(m, l0, hk, b+100)
	a = m.M
	if eB == 1 {
		goto bS
	}
	if eB == 0 {
		goto bT
	}
	e = l0
	f = b
	g = 1112
	goto a
bN:
	ex = m.T0[bE].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ex != 0 {
		eE = ex
		bK = z
		goto bP
	}
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto q
	}
	hg = m.G22
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn9795(m, ey, hh)
	a = m.M
	if hi == 0 {
		eX = k
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(bH))) = ew + 1
	bI = bH
	goto at
bO:
	if et <= z {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k+16+z<<2)))
	ev = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ev {
		bI = bG
		goto at
	}
	bH = bG
	ew = ev
	goto as
bT:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eC {
		goto j
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eD
	if eD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto j
bS:
	Fn9793(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a8 = b
	goto r
bR:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hr = Fn9903(m, hp, hq)
	a = m.M
	if hr != -1 {
		z = bK
		goto ar
	}
	W = 1110
	X = k
	Y = 0
	goto d
aE:
	hw = m.G5
	if bM == hw {
		hx = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		hy = Fn9983(m, aW, hx)
		a = m.M
		V = hy
		goto I
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	hB = m.Env.PyObject_VectorcallMethod(m, hA, b+104, int32(-2147483646), int32(0))
	a = m.M
	V = hB
	goto I
aF:
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eP = Fn9977(m, l0, hC, b+100)
	a = m.M
	if eP == 1 {
		goto bU
	}
	if eP != 0 {
		e = l0
		f = b
		g = 1115
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eQ {
		goto k
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eR
	if eR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto k
bU:
	Fn9793(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a8 = b
	goto r
aC:
	e2 = 98896
	goto aD
}
