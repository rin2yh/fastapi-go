//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p57"
	"unsafe"
)

func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, eW, b, c, eX, eY, bt, eZ, e0, e1, e2, bu, aW, e3, bv, e4 int32
	var e5, p, e6, bw, bx, A, e7, by, bz, bA, s, e8, bB, bC, B, bD int32
	var bE, bF, ak, e9, C, bG, fa, al, aX, bH, bI, bJ, bK, V, N, bL int32
	var bM, bN, W, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aY, D, fb int32
	var bY, aZ, bZ, a0, b0, fc, fd, b1, X, Y, Z, a1, y, fe, b2, aa int32
	var b3, am, b4, ff, b5, a2, a3, fg, b6, a4, fh, b7, fi, fj, O, b8 int32
	var b9, ca, fk, an, cb, cc, a5, a6, a7, cd, a8, a9, fl, fm, ce, ab int32
	var t, j, u, P, v, cf, fn, cg, ba, fo, ch, fp, fq, ci, cj, ck int32
	var cl, cm, ao, cn, co, cp, ap, cq, cr, cs, fr, ct, bb, fs, cu, ft int32
	var fu, k, cv, cw, cx, fv, fw, ac, cy, aq, ar, as, at, ad, fx, fy int32
	var fz, fA, fB, cz, E, cA, fC, cB, bc, fD, cC, fE, fF, cD, fG, fH int32
	var fI, au, cE, cF, ae, bd, cG, cH, F, fJ, fK, fL, fM, fN, fO, be int32
	var Q, G, H, I, bf, J, cI, av, fP, aw, ax, cJ, cK, cL, cM, cN int32
	var cO, o, K, ay, cP, cQ, cR, cS, cT, cU, az, cV, cW, cX, w, bg int32
	var fQ, cY, cZ, c0, bh, c1, af, c2, bi, bj, c3, c4, c5, c6, c7, c8 int32
	var bk, c9, da, db, dc, dd, de, df, dg, dh, fR, di, fS, dj, fT, fU int32
	var fV, dk, fW, fX, fY, fZ, R, dl, dm, dn, do, f0, f1, bl, dp, dq int32
	var f2, f3, dr, q, r, aA, f4, ds, bm, f5, dt, f6, f7, l, du, dv int32
	var f8, f9, ag, dw, bn, dx, dy, dz, dA, dB, dC, bo, dD, dE, dF, dG int32
	var aB, dH, dI, dJ, dK, dL, dM, S, aC, aD, ga, gb, aE, dN, dO, dP int32
	var dQ, dR, dS, T, dT, aF, dU, dV, dW, dX, dY, dZ, aG, d0, d1, d2 int32
	var aH, d3, d4, d5, aI, d6, d7, ah, aJ, aK, d8, d9, g, z, n, e int32
	var L, f, aL, ea, eb, aM, ec, ed, ee, gc, gd, ge, U, gf, ef, gg int32
	var gh, gi, eg, gj, gk, gl, gm, bp, eh, ei, ej, ek, x, gn, gp, gq int32
	var gr, gs, bq, el, em, en, gt, gu, gv, gw, br, eo, aN, ep, eq, er int32
	var es, aO, et, eu, aP, ev, ew, ex, aQ, ey, ez, eA, aR, eB, eC, eD int32
	var aS, eE, eF, eG, eH, eI, eJ, eK, eL, h, i, aT, eM, eN, ai, aj int32
	var aU, eO, eP, aV, eQ, eR, gx, eS, eT, eU, gy, gz, eV int32
	var bs int64
	_ = gb
	d = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eX {
	case 0:
		goto az
	case 1:
		goto aA
	default:
		eV = d
	}
aB:
	m.G0 = b + 64
	return eV
Z:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eV = gz
	goto aB
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4408(m, l0)
	a = m.M
	goto Z
b:
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < eU {
		goto e
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = eU + 1
	goto e
d:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU == 0 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eO {
		goto h
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eP
	if eP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aV == 0 {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eQ {
		goto i
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eR
	if eR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
i:
	gx = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	if gx == 0 {
		goto e
	}
	eS = m.G1
	Fn4543(m)
	a = m.M
	Fn4395(m, eS+47581, aj, eS+1687)
	a = m.M
	goto e
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		ai = h
		aj = i
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		ai = h
		aj = i
		goto d
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		ai = h
		aj = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ai = h
	aj = i
	goto d
aa:
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	goto b
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL == 0 {
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ea {
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eb
	if eb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aM == 0 {
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ec {
		goto k
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ed
	if ed != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
k:
	ee = m.G1
	Fn4395(m, ee+47551, L, ee+1687)
	a = m.M
	Fn4537(m, g, b+48, b+52, b+56)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ge
	U = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if U == 0 {
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gf)+64))
	if ef != 0 {
		goto aC
	}
	gg = m.Env.PyObject_Call(m, n, U, int32(0))
	a = m.M
	bp = gg
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eh {
		goto ac
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ei
	if ei != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	ej = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ej {
		goto ad
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ek
	if ek != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		goto l
	}
	gn = m.G31
	if x == gn {
		goto ae
	}
	gp = m.G30
	if x == gp {
		goto ae
	}
	gq = m.G5
	if x != gq {
		goto aD
	}
ae:
	gr = m.G31
	bq = base.B2i32(x == gr)
aE:
	el = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < el {
		goto af
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = em
	if em != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = en
	if bq < en {
		goto l
	}
	if bq != 0 {
		goto aF
	}
	gt = m.Env.PyThreadState_Get(m)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4424(m, gt, gu, gv, gw)
	a = m.M
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
l:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = z
	if aN == 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ep {
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eq
	if eq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aO = 325
	if e == 0 {
		h = g
		i = aO
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		h = g
		i = aO
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		h = g
		i = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	i = aO
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn4537(m, o, b+36, b+40, b+44)
	a = m.M
	f4 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[0])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if dt == 0 {
		goto aG
	}
	f6 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, bm, ds)
	a = m.M
	l = f6
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	if l == 0 {
		goto ah
	}
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = du + 1
aI:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	ag = m.Env.PyObject_VectorcallMethod(m, f9, b, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if dw < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
o:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	if ag == dA {
		goto ah
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aj:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aA
	if aB == dF {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if q == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == 0 {
		goto ak
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if ga == S {
		goto ak
	}
	gb = m.Env.PyException_SetTraceback(m, aD, S)
	a = m.M
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = aD
	if aE == 0 {
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto s
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		goto t
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dQ
	if dQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto u
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	if dS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	g = o
	z = G
	n = H
	e = I
	L = bf
	f = J
	goto c
f:
	dr = 0
	q = dr
	r = dr
	aA = cY
	goto ag
v:
	h = l1
	i = 325
	goto a
aK:
	f2 = m.G4
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	m.Env.PyErr_SetObject(m, f3, bx)
	a = m.M
	goto v
w:
	bl = 325
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		h = l1
		i = bl
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq != 0 {
		h = l1
		i = bl
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = l1
	i = bl
	goto a
aL:
	f0 = m.G4
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetObject(m, f1, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto w
g:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c6
	if ac == c6 {
		g = l1
		z = t
		n = j
		e = u
		L = cv
		f = v
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
am:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = db
	if v == db {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if t == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		goto z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if j == 0 {
		goto b
	}
	fR = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[2])))
	fS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fS)+64))
	if dj != 0 {
		goto aM
	}
	fT = m.Env.PyObject_Call(m, j, di, int32(0))
	a = m.M
	R = fT
an:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if R == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto b
	}
	eL = R
	goto aa
aN:
	bj = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c4 = bj
aP:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto g
A:
	cI = *(*int32)(unsafe.Add(a, uint32(be)+92))
	av = *(*int32)(unsafe.Add(a, uint32(cI)))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cI))) = fP
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if av == 0 {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	if ax == 0 {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	if aw == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == K {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	if Q == cR {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cU
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az == cU {
		goto G
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto G
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	cX = *(*int32)(unsafe.Add(a, uint32(o)+92))
	w = *(*int32)(unsafe.Add(a, uint32(cX)))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(cX))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	if w == bg {
		goto aQ
	}
	fQ = m.G5
	if w != fQ {
		goto aR
	}
aQ:
	cY = 0
	if w == cY {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto f
H:
	ad = 0
	Fn4369(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	fx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4369(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	fy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4369(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	fz = m.G70
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = Fn4555(m, l1, fA)
	a = m.M
	if fB != 0 {
		goto aS
	}
	be = l1
	Q = ad
	G = aq
	H = ar
	I = as
	bf = 327
	J = at
	goto A
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	fn = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[3])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fo)+76))
	if ch == cf {
		goto aT
	}
	fp = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, ba, cg, ab)
	a = m.M
	ci = fp
aU:
	cj = 0
	if cj <= ci {
		goto aV
	}
	be = l1
	Q = cj
	G = t
	H = j
	I = u
	bf = 332
	J = v
	goto A
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bs
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cd
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bs
	fl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fl
	if l2 == cd {
		aq = a7
		ar = a6
		as = a8
		at = a5
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ce {
		ab = l2
		t = a7
		j = a6
		u = a8
		P = a9
		v = a5
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce + 1
	ab = l2
	t = a7
	j = a6
	u = a8
	P = a9
	v = a5
	goto I
az:
	eY = m.G5
	if l2 == eY {
		goto aW
	}
	bt = 322
	if l2 == 0 {
		h = l1
		i = bt
		goto a
	}
	eZ = m.G1
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+79133)
	a = m.M
	h = l1
	i = bt
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	e2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bv == 0 {
		goto aX
	}
	e4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, aW, bu)
	a = m.M
	p = e4
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if p != 0 {
		goto aZ
	}
	ai = l1
	aj = 325
	goto d
aX:
	e5 = m.Env.PyObject_GetAttr(m, aW, bu)
	a = m.M
	p = e5
	goto aY
aZ:
	e6 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[5])))
	A = m.Env.X_PyType_Lookup(m, bw, bx)
	a = m.M
	if A == 0 {
		goto aK
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e7)+136))
	if by != 0 {
		goto a0
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		s = A
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bz + 1
	s = A
ap:
	e8 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[6])))
	B = m.Env.X_PyType_Lookup(m, bB, bC)
	a = m.M
	if B == 0 {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+136))
	if bE != 0 {
		goto a1
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bF + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	C = B
	bG = bD
a3:
	fa = m.G43
	if bG == fa {
		goto a4
	}
	V = C
	N = 0
	bL = b + 4
	bM = -2147483648
a5:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	W = Fn4386(m, V, bL, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	if N == bN {
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto aq
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	if W == bS {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto ar
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bU
	if bU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto as
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = bX
a6:
	D = *(*int32)(unsafe.Add(a, uint32(aY)))
	if D == 0 {
		goto a7
	}
	fb = m.G5
	if D != fb {
		goto a8
	}
a7:
	bY = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if bY != 0 {
		aY = bY
		goto a6
	}
	aZ = 0
	b1 = bX
	X = aZ
	Y = aZ
	Z = aZ
a9:
	a1 = b1
ba:
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	if y == 0 {
		goto bb
	}
	fe = m.G5
	if y != fe {
		goto bc
	}
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if b2 != 0 {
		a1 = b2
		goto ba
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	b5 = aa
	a2 = aa
	a3 = aa
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	fg = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[7])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if b7 == 0 {
		goto be
	}
	fi = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, a4, b6)
	a = m.M
	O = fi
bf:
	if O == 0 {
		aq = X
		ar = s
		as = Y
		at = Z
		goto H
	}
	b8 = Fn4554(m, l0, O, b+60)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto at
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	if b8 == 1 {
		goto bg
	}
	if b8 != 0 {
		aq = X
		ar = s
		as = Y
		at = Z
		goto H
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ab = fk
	t = X
	j = s
	u = Y
	P = a2
	v = Z
	goto I
a0:
	bA = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, A, p, bw)
	a = m.M
	if bA == 0 {
		goto v
	}
	s = bA
	goto ap
a1:
	ak = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, B, p, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	if ak == 0 {
		goto w
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	C = ak
	bG = e9
	goto a3
a4:
	al = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bH {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bH + 1
bh:
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bI {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bI + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto au
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
au:
	V = al
	N = aX
	bL = b
	bM = 1
	goto a5
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ + 1
bj:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b0 + 1
bk:
	fc = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = fd
	X = D
	Y = fc
	Z = a0
	goto a9
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b3 + 1
bl:
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b4 + 1
bm:
	ff = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	b5 = y
	a2 = am
	a3 = ff
	goto bd
be:
	fj = m.Env.PyObject_GetAttr(m, a4, b6)
	a = m.M
	O = fj
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto Z
aT:
	fq = m.Env.PyObject_SetAttr(m, ba, cg, ab)
	a = m.M
	ci = fq
	goto aU
aV:
	if P == 0 {
		goto L
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao == cm {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cn {
		goto M
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = co
	if co != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
M:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ap == cp {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	fr = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[0])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cu == cs {
		goto bn
	}
	ft = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, bb, ct)
	a = m.M
	k = ft
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	cv = 334
	if k == 0 {
		g = l1
		z = t
		n = j
		e = u
		L = cv
		f = v
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cw + 1
bp:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	ac = m.Env.PyObject_VectorcallMethod(m, fw, b, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if cy < 1073741824 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto g
bn:
	fu = m.Env.PyObject_GetAttr(m, bb, ct)
	a = m.M
	k = fu
	goto bo
aS:
	cz = m.G1
	Fn4395(m, cz+47551, 327, cz+1687)
	a = m.M
	Fn4537(m, l1, b+56, b+52, b+48)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cA + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	fC = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[8])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fD)+76))
	if cC == 0 {
		goto br
	}
	fE = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, bc, cB, E)
	a = m.M
	cD = fE
bs:
	if 0 <= cD {
		goto bt
	}
	cE = E
	cF = 329
bu:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn4556(m, ae, b+20, b+16, b+12)
	a = m.M
	Fn4537(m, ae, b+32, b+28, b+24)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cG {
		goto av
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cH
	if cH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
av:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4538(m, ae, fJ, fK, fL)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4424(m, ae, fM, fN, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	be = ae
	Q = cE
	G = aq
	H = ar
	I = as
	bf = cF
	J = at
	goto A
br:
	fF = m.Env.PyObject_SetAttr(m, bc, cB, E)
	a = m.M
	cD = fF
	goto bs
bt:
	fG = m.Env.PyThreadState_Get(m)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4424(m, fG, fH, E, fI)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	cE = au
	cF = 330
	goto bu
aR:
	bh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1 + 1
bv:
	af = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if af != 0 {
		goto bw
	}
	bi = 0
aw:
	q = bi
	r = bh
	aA = w
	goto ag
bw:
	c2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c2 {
		bi = af
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c2 + 1
	bi = af
	goto aw
aO:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto g
	}
	c4 = c3
	goto aP
aM:
	fU = m.G1
	fV = m.Env.Py_EnterRecursiveCall(m, fU+19531)
	a = m.M
	if fV != 0 {
		goto ax
	}
	dk = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, j, di, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dk != 0 {
		R = dk
		goto an
	}
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW != 0 {
		goto ax
	}
	fX = m.G1
	fY = m.G12
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	m.Env.PyErr_SetString(m, fZ, fX+56327)
	a = m.M
ax:
	R = 0
	goto an
aG:
	f7 = m.Env.PyObject_GetAttr(m, bm, ds)
	a = m.M
	l = f7
	goto aH
ah:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aA
	if aF == 0 {
		goto O
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dU {
		goto O
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dV
	if dV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	if r == 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dW {
		goto P
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dX
	if dX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if q == 0 {
		goto Q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto Q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG == 0 {
		goto R
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d0 {
		goto R
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d2
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH == d2 {
		goto S
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d3 {
		goto S
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d4
	if d4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d5
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == d5 {
		goto T
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d6 {
		goto T
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d7
	if d7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	aJ = 334
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aK == ah {
		g = o
		z = G
		n = H
		e = I
		L = aJ
		f = J
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d8 {
		g = o
		z = G
		n = H
		e = I
		L = aJ
		f = J
		goto c
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d9
	if d9 != 0 {
		g = o
		z = G
		n = H
		e = I
		L = aJ
		f = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = o
	z = G
	n = H
	e = I
	L = aJ
	f = J
	goto c
aJ:
	bn = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dy = bn
by:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto o
bx:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx
	goto by
aF:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aP == 0 {
		goto U
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ev {
		goto U
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ew
	if ew != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ == ex {
		goto V
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ey {
		goto V
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ez
	if ez != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == eA {
		goto W
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eB {
		goto W
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eC
	if eC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = z
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eE
	if aS == eE {
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	if f == 0 {
		goto Y
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eH {
		goto Y
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eI
	if eI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if e == 0 {
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eJ {
		goto b
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eK
	if eK != 0 {
		goto b
	}
	eL = e
	goto aa
aC:
	gh = m.G1
	gi = m.Env.Py_EnterRecursiveCall(m, gh+19531)
	a = m.M
	if gi != 0 {
		goto ay
	}
	eg = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, n, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eg != 0 {
		bp = eg
		goto ab
	}
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj != 0 {
		goto ay
	}
	gk = m.G1
	gl = m.G12
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	m.Env.PyErr_SetString(m, gm, gk+56327)
	a = m.M
ay:
	bp = 0
	goto ab
aD:
	gs = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bq = gs
	goto aE
}
func Fn4993(m *base.Module, l0 int32) int32 {
	a := m.M
	var ec, i, ed, bf, ee, ef, eg, bg, bh, as, aG, bi, bj, bk, bl, bm int32
	var bn, aH, eh, ei, ej, ek, aI, bo, aJ, bp, el, bq, aK, em, br, en int32
	var bs, bt, bu, bv, bw, bx, by, aL, k, Y, bz, bA, aM, eo, ep, N int32
	var at, I, eq, er, bB, bC, es, bD, bE, aN, Z, et, eu, aO, au, aP int32
	var aQ, av, aw, aR, ax, aS, aT, ev, ew, bF, bG, ay, ex, az, bH, bI int32
	var ey, bJ, bK, ez, C, bL, eA, bM, eB, bN, eC, bO, eD, bP, eE, bQ int32
	var eF, bR, eG, bS, bT, bU, aU, eH, eI, eJ, bV, eK, bW, aa, bX, bY int32
	var bZ, b0, eL, eM, aV, eN, eO, eP, b1, b2, b3, b4, b5, b6, b7, eQ int32
	var eR, eS, eT, eU, aW, eV, eW, eX, eY, aX, eZ, e0, b8, e1, e2, e3 int32
	var e4, e5, e6, e7, b9, O, e8, ca, n, cb, cc, aA, cd, P, ce, e9 int32
	var fa, fb, cf, cg, Q, ch, fc, fd, fe, ci, cj, ck, cl, aY, ff, fg int32
	var aZ, fh, o, cm, cn, aB, co, R, cp, fi, fj, fk, cq, cr, S, cs int32
	var fl, fm, fn, ct, cu, cv, cw, a0, fo, fp, cx, fq, J, cy, fr, cz int32
	var T, cA, fs, ft, fu, cB, cC, cD, cE, a1, fv, fw, fx, b, fy, fz int32
	var cF, cG, cH, fA, fB, cI, a2, K, j, cJ, cK, fC, fD, fE, cL, cM int32
	var fF, fG, fH, cN, cO, fI, fJ, fK, cP, cQ, fL, fM, fN, a3, ab, fO int32
	var fP, fQ, fR, p, fS, ac, fT, fU, fV, cR, fW, fX, cS, cT, cU, cV int32
	var ad, l, cW, cX, fY, fZ, f0, cY, cZ, f1, f2, f3, a4, ae, f4, f5 int32
	var f6, f7, q, f8, af, f9, ga, gb, c0, gc, gd, c1, c2, c3, c4, aC int32
	var r, c5, c6, ge, gf, gg, a5, ag, gh, gi, gj, gk, s, gl, ah, gm int32
	var gn, gp, c7, gq, gr, c8, c9, da, db, aD, t, dc, dd, gs, gt, gu int32
	var a6, ai, gv, gw, gx, gy, u, gz, aj, gA, gB, gC, de, gD, gE, df int32
	var dg, dh, di, aE, v, dj, dk, gF, gG, gH, a7, ak, gI, gJ, gK, gL int32
	var w, gM, al, gN, gO, gP, dl, gQ, gR, dm, dn, do, dp, dq, dr, gS int32
	var gT, L, gU, ds, dt, gV, gW, gX, du, dv, dw, dx, x, dy, dz, dA int32
	var gY, gZ, g0, dB, am, g1, g2, g3, g4, D, g5, an, dC, g6, g7, g8 int32
	var dD, dE, y, dF, dG, g9, ha, hb, ao, dH, hc, hd, he, hf, E, hg int32
	var ap, dI, dJ, hh, hi, hj, dK, dL, z, a8, dM, dN, hk, hl, hm, aq int32
	var hn, ho, hp, hq, F, hr, ar, dO, hs, ht, hu, dP, dQ, U, dR, hv int32
	var hw, hx, dS, dT, A, B, V, W, X, c, e, f, d, dU, dV, dW int32
	var dX, G, H, dY, dZ, d0, a9, ba, d1, d2, hy, hz, hA, bb, bc, d3 int32
	var d4, d5, d6, g, h, hB, d7, hC, hD, bd, d8, aF, hE, d9, ea, hF int32
	var hG, hH, hI, hJ, hK, eb, be int32
	var hL int64
	_, _, _, _, _, _, _, _, _, _ = el, fS, f8, gl, gz, gM, gU, g5, hg, hr
	ec = m.G0
	i = ec - 256
	m.G0 = i
	ed = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[9])))
	if bf == 0 {
		goto R
	}
	if bf != l0 {
		goto S
	}
	be = 0
s:
	m.G0 = i + 256
	return be
R:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bg {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg + 1
T:
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[9]))) = l0
	as = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[10]))) = as
	aG = 0
	if as != 0 {
		goto U
	}
	g = aG
	h = 1
b:
	hB = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[9])))
	if d7 == 0 {
		goto V
	}
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[10])))
	if g^1|base.B2i32(hD == 0) != 0 {
		aF = d7
		goto W
	}
	bd = m.G1
	Fn5005(m, bd+62641, h, bd+2519)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[9])))
	if d8 == 0 {
		goto e
	}
	aF = d8
W:
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[9]))) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[9])))
	if hK != 0 {
		goto X
	}
	eb = -1
Y:
	be = eb
	goto s
S:
	ee = m.G1
	ef = m.G6
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+123456)
	a = m.M
	be = -1
	goto s
U:
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
Z:
	bj = m.G1
	bk = m.Env.PyImport_AddModuleRef(m, bj+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[11]))) = bk
	if bk == 0 {
		g = aG
		h = 1
		goto b
	}
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[12]))) = bm
	if bm == 0 {
		g = aG
		h = 1
		goto b
	}
	bn = 0
	aH = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9])))
	ei = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[11])))
	ej = m.Env.PyObject_SetAttrString(m, eh, aH+106005, ei)
	a = m.M
	if !(bn <= ej) {
		g = bn
		h = 1
		goto b
	}
	ek = m.G7
	aI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if aI&-65536 == 51314688 {
		goto aa
	}
	bo = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(aI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(aI)>>(uint(bo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aJ + 62646
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aJ + 61814
	bp = i + 48
	el = m.Env.PyOS_snprintf(m, bp, int32(200), aJ+92658, i+bo)
	a = m.M
	bq = 1
	aK = 0
	em = m.Env.PyErr_WarnEx(m, aK, bp, bq)
	a = m.M
	if em < aK {
		g = aK
		h = bq
		goto b
	}
aa:
	br = 0
	en = m.G1
	bs = m.Env.PyTuple_New(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[13]))) = bs
	if bs == 0 {
		g = br
		h = 1
		goto b
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, bu+125401, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[14]))) = bv
	if bv == 0 {
		g = bt
		h = 1
		goto b
	}
	bw = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+125401, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[15]))) = by
	if by == 0 {
		g = bw
		h = 1
		goto b
	}
	aL = 0
	k = m.Env.PyBytes_FromStringAndSize(m, aL, int32(1335))
	a = m.M
	if k == aL {
		g = aL
		h = 1
		goto b
	}
	Y = k + 16
	bz = 0
	bA = bz
	aM = bz
ab:
	eo = m.G1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+358816+aM))))
	N = bA
	at = ep | 65280
	I = aM + 1
ac:
	if at&1 == 0 {
		goto ad
	}
	eq = m.G1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+358816+I))))
	*(*uint8)(unsafe.Add(a, uint32(Y+N))) = uint8(er)
	bB = 1
	av = N + bB
	aw = I + bB
ae:
	if 1335 <= uint32(av) {
		goto af
	}
	if at&512 == 0 {
		bA = av
		aM = aw
		goto ab
	}
	N = av
	at = int32(uint32(at) >> 1)
	I = aw
	goto ac
af:
	if aw != 982 {
		goto ag
	}
	aR = 0
	ax = aR
	aS = aR
	aT = aR
ah:
	ev = m.G1
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ev+358496+ax))))
	bF = ew & 511
	bG = 0
	ay = m.Env.PyUnicode_DecodeUTF8(m, Y+aS, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ay
	if ay == bG {
		az = ay
		goto t
	}
	if uint32(aT) < 16 {
		az = ay
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(i)+48))
	az = ex
t:
	if az != 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	g = 0
	h = 1
	goto b
ad:
	bC = I + 2
	es = m.G1
	bD = es + 358816 + I
	bE = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	aN = bE & 255
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bD+1))))
	if bE <= -1 {
		goto aj
	}
	aO = bC
	au = Z
	aP = aN
u:
	aQ = au + 3
	if aQ == 0 {
		goto ak
	}
	base.MemoryCopy(m, Y+N, Y+(N-(aP+au))+-3, aQ)
ak:
	av = aQ + N
	aw = aO
	goto ae
aj:
	if !(base.I32_extend8_s(Z) < 0) {
		aO = bC
		au = Z & 31
		aP = Z<<2&384 + aN
		goto u
	}
	et = m.G1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+358816+I+2))))
	aO = I + 3
	au = eu
	aP = Z<<7&16256 + aN
	goto u
v:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = d5
	h = d6
	goto b
ag:
	hy = m.G1
	hz = m.G6
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+90949)
	a = m.M
	bb = 1
	bc = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		g = bc
		h = bb
		goto b
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d4
	if d4 != 0 {
		g = bc
		h = bb
		goto b
	}
	d5 = bc
	d6 = bb
	goto v
al:
	ez = m.G1
	C = Y + bJ
	bL = m.Env.PyBytes_FromStringAndSize(m, C, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[16]))) = bL
	if bL == 0 {
		goto f
	}
	eA = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, C+69, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[17]))) = bM
	if bM == 0 {
		goto f
	}
	eB = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, C+89, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[18]))) = bN
	if bN == 0 {
		goto f
	}
	eC = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, C+116, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[19]))) = bO
	if bO == 0 {
		goto f
	}
	eD = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, C+146, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[20]))) = bP
	if bP == 0 {
		goto f
	}
	eE = m.G1
	bQ = m.Env.PyBytes_FromStringAndSize(m, C+162, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[21]))) = bQ
	if bQ == 0 {
		goto f
	}
	eF = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, C+198, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[22]))) = bR
	if bR == 0 {
		goto f
	}
	eG = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, C+210, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[23]))) = bS
	if bS == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aU = 128
am:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH+953284+aU)))
	eJ = m.Env.PyObject_Hash(m, eI)
	a = m.M
	if eJ == -1 {
		goto i
	}
	bV = aU + 4
	if bV != 480 {
		aU = bV
		goto am
	}
	eK = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	bW = 1
	aa = m.Env.PyTuple_Pack(m, bW, i)
	a = m.M
	if aa == 0 {
		goto an
	}
	bX = m.G1
	bY = Fn4994(m, 0, bX+746720, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[24]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bZ {
		aV = bY
		goto ao
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0
	if b0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[24])))
	aV = eM
ao:
	if aV != 0 {
		b1 = aV
		goto x
	}
an:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto aq
	}
	g = bW
	h = 1
	goto b
ai:
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey+953284+ax+128))) = az
	bJ = aS + bF
	bK = aT + 1
	if bK != 80 {
		ax = ax + 4
		aS = bJ
		aT = bK
		goto ah
	}
	goto al
f:
	a9 = 1
	ba = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		g = ba
		h = a9
		goto b
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d2
	if d2 == 0 {
		d5 = ba
		d6 = a9
		goto v
	}
	g = ba
	h = a9
	goto b
x:
	b2 = m.G1
	b3 = 0
	b4 = Fn4994(m, b1, b2+746808, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[25]))) = b4
	if b4 == b3 {
		goto ar
	}
	b5 = m.G1
	b6 = 0
	b7 = Fn4994(m, b6, b5+746828, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[26]))) = b7
	if b7 != 0 {
		goto as
	}
ar:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto c
	}
as:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto c
	}
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		goto c
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[27])))
	if eU == 0 {
		goto at
	}
	aW = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
	eW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	eX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
	eY = m.Env.PyObject_SetAttr(m, eV, eW, eX)
	a = m.M
	if eY < 0 {
		goto c
	}
at:
	aX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aX == 0 {
		goto c
	}
	eZ = m.G1
	e0 = m.Env.PyDict_GetItemString(m, aX, eZ+62646)
	a = m.M
	if e0 != 0 {
		goto au
	}
	b8 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[9])))
	e2 = m.Env.PyDict_SetItemString(m, aX, b8+62646, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
au:
	e3 = Fn4995(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn4996(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn4997(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	e6 = Fn4998(m)
	a = m.M
	if e6 < 0 {
		goto c
	}
	e7 = Fn4999(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	b9 = m.G1
	hL = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = hL
	O = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[31])))
	ca = 0
	n = Fn5000(m, e8, i+48, 2, ca, ca)
	a = m.M
	if n != 0 {
		goto av
	}
	g = O
	h = 3
	goto b
aq:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[24])))
	b1 = eP
	goto x
c:
	d0 = 1
	g = d0
	h = d0
	goto b
av:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[32])))
	aA = 3
	cd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[30])))
	P = Fn5001(m, n, cd)
	a = m.M
	if P == 0 {
		A = aA
		B = n
		goto d
	}
	ce = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[10])))
	fb = m.Env.PyDict_SetItem(m, fa, cd, P)
	a = m.M
	if fb < ce {
		c = P
		e = aA
		f = ce
		d = n
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	Q = Fn5001(m, n, cc)
	a = m.M
	if Q == 0 {
		A = aA
		B = n
		goto d
	}
	ch = 0
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[10])))
	fe = m.Env.PyDict_SetItem(m, fd, cc, Q)
	a = m.M
	if fe < ch {
		c = Q
		e = aA
		f = ch
		d = n
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	aY = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = fg
	aZ = 0
	fh = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	o = Fn5000(m, fh, i+48, 2, aZ, aZ)
	a = m.M
	if o != 0 {
		goto aw
	}
	g = O
	h = 4
	goto b
g:
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		g = O
		h = G
		goto b
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dZ
	if dZ != 0 {
		g = O
		h = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	g = O
	h = G
	goto b
a:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		goto B
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if c == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		g = O
		h = e
		goto b
	}
	G = e
	H = f
	goto g
h:
	c = 0
	e = V
	f = W
	d = X
	goto a
d:
	V = A
	W = 0
	X = B
	goto h
aw:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[34])))
	aB = 4
	co = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[33])))
	R = Fn5001(m, o, co)
	a = m.M
	if R == 0 {
		V = aB
		W = aZ
		X = o
		goto h
	}
	cp = 0
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[10])))
	fk = m.Env.PyDict_SetItem(m, fj, co, R)
	a = m.M
	if fk < cp {
		c = R
		e = aB
		f = cp
		d = o
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	S = Fn5001(m, o, cn)
	a = m.M
	if S == 0 {
		A = aB
		B = o
		goto d
	}
	cs = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[10])))
	fn = m.Env.PyDict_SetItem(m, fm, cn, S)
	a = m.M
	if fn < cs {
		c = S
		e = aB
		f = cs
		d = o
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	a0 = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[37])))
	cx = 1
	fq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[38])))
	J = Fn5000(m, fp, i+48, cx, fq, cx)
	a = m.M
	if J == 0 {
		g = 1
		h = 6
		goto b
	}
	cy = 6
	fr = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[36])))
	T = Fn5001(m, J, cz)
	a = m.M
	if T == 0 {
		A = cy
		B = J
		goto d
	}
	cA = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[10])))
	fu = m.Env.PyDict_SetItem(m, ft, cz, T)
	a = m.M
	if fu < cA {
		c = T
		e = cy
		f = cA
		d = J
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto F
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	a1 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[39])))
	fw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[40])))
	fx = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	b = Fn5002(m, fv, fw, fx)
	a = m.M
	if b == 0 {
		g = 1
		h = 9
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fz = m.G9
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[42])))
	cH = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[43])))
	if fy != fz {
		goto ax
	}
	fA = m.Env.PyDict_SetItem(m, b, cH, cG)
	a = m.M
	cI = fA
ay:
	a2 = 0
	if a2 <= cI {
		goto az
	}
	V = 20
	W = a2
	X = b
	goto h
ax:
	fB = m.Env.PyObject_SetItem(m, b, cH, cG)
	a = m.M
	cI = fB
	goto ay
az:
	K = 22
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		V = K
		W = a2
		X = b
		goto h
	}
	cJ = 0
	cK = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[44])))
	fD = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[45])))
	fE = m.Env.PyDict_SetItem(m, j, fC, fD)
	a = m.M
	if fE < cJ {
		c = j
		e = K
		f = cJ
		d = b
		goto a
	}
	cL = 0
	cM = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[46])))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[47])))
	fH = m.Env.PyDict_SetItem(m, j, fF, fG)
	a = m.M
	if fH < cL {
		c = j
		e = K
		f = cL
		d = b
		goto a
	}
	cN = 0
	cO = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[48])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[49])))
	fK = m.Env.PyDict_SetItem(m, j, fI, fJ)
	a = m.M
	if fK < cN {
		c = j
		e = K
		f = cN
		d = b
		goto a
	}
	cP = 0
	cQ = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[50])))
	fM = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[51])))
	fN = m.Env.PyDict_SetItem(m, j, fL, fM)
	a = m.M
	if fN < cP {
		c = j
		e = K
		f = cP
		d = b
		goto a
	}
	a3 = 0
	ab = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[52])))
	fP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	fR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	p = Fn5003(m, ab+746592, a3, fO, fP, fQ, fR)
	a = m.M
	if p == a3 {
		c = j
		e = K
		f = a3
		d = b
		goto a
	}
	fS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	if ac == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fU = m.G9
	fV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[54])))
	if fT != fU {
		goto aA
	}
	fW = m.Env.PyDict_SetItem(m, b, cR, p)
	a = m.M
	cS = fW
aB:
	cT = 0
	if cT <= cS {
		goto aC
	}
	c = cT
	e = K
	f = p
	d = b
	goto a
aA:
	fX = m.Env.PyObject_SetItem(m, b, cR, p)
	a = m.M
	cS = fX
	goto aB
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ad = 36
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		A = ad
		B = b
		goto d
	}
	cW = 0
	cX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[55])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[56])))
	f0 = m.Env.PyDict_SetItem(m, l, fY, fZ)
	a = m.M
	if f0 < cW {
		c = cW
		e = ad
		f = l
		d = b
		goto a
	}
	cY = 0
	cZ = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[57])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58])))
	f3 = m.Env.PyDict_SetItem(m, l, f1, f2)
	a = m.M
	if f3 < cY {
		c = cY
		e = ad
		f = l
		d = b
		goto a
	}
	a4 = 0
	ae = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[60])))
	q = Fn5003(m, ae+746608, a4, f4, f5, f6, f7)
	a = m.M
	if q == a4 {
		c = a4
		e = ad
		f = l
		d = b
		goto a
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = l
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	if af == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = m.G9
	gb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[61])))
	if f9 != ga {
		goto aD
	}
	gc = m.Env.PyDict_SetItem(m, b, c0, q)
	a = m.M
	c1 = gc
aE:
	c2 = 0
	if c2 <= c1 {
		goto aF
	}
	c = q
	e = ad
	f = c2
	d = b
	goto a
aD:
	gd = m.Env.PyObject_SetItem(m, b, c0, q)
	a = m.M
	c1 = gd
	goto aE
aF:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	aC = 42
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		A = aC
		B = b
		goto d
	}
	c5 = 0
	c6 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[57])))
	gf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[45])))
	gg = m.Env.PyDict_SetItem(m, r, ge, gf)
	a = m.M
	if gg < c5 {
		c = r
		e = aC
		f = c5
		d = b
		goto a
	}
	a5 = 0
	ag = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[62])))
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	gj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	gk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[63])))
	s = Fn5003(m, ag+746624, a5, gh, gi, gj, gk)
	a = m.M
	if s == a5 {
		c = r
		e = aC
		f = a5
		d = b
		goto a
	}
	gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
	if ah == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = m.G9
	gp = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[64])))
	if gm != gn {
		goto aG
	}
	gq = m.Env.PyDict_SetItem(m, b, c7, s)
	a = m.M
	c8 = gq
aH:
	c9 = 0
	if c9 <= c8 {
		goto aI
	}
	c = c9
	e = aC
	f = s
	d = b
	goto a
aG:
	gr = m.Env.PyObject_SetItem(m, b, c7, s)
	a = m.M
	c8 = gr
	goto aH
aI:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	aD = 45
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		A = aD
		B = b
		goto d
	}
	dc = 0
	dd = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[57])))
	gt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[65])))
	gu = m.Env.PyDict_SetItem(m, t, gs, gt)
	a = m.M
	if gu < dc {
		c = dc
		e = aD
		f = t
		d = b
		goto a
	}
	a6 = 0
	ai = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	gw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	gx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	gy = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	u = Fn5003(m, ai+746640, a6, gv, gw, gx, gy)
	a = m.M
	if u == a6 {
		c = a6
		e = aD
		f = t
		d = b
		goto a
	}
	gz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	if aj == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gB = m.G9
	gC = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[68])))
	if gA != gB {
		goto aJ
	}
	gD = m.Env.PyDict_SetItem(m, b, de, u)
	a = m.M
	df = gD
aK:
	dg = 0
	if dg <= df {
		goto aL
	}
	c = u
	e = aD
	f = dg
	d = b
	goto a
aJ:
	gE = m.Env.PyObject_SetItem(m, b, de, u)
	a = m.M
	df = gE
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto K
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	aE = 48
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		A = aE
		B = b
		goto d
	}
	dj = 0
	dk = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[57])))
	gG = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	gH = m.Env.PyDict_SetItem(m, v, gF, gG)
	a = m.M
	if gH < dj {
		c = v
		e = aE
		f = dj
		d = b
		goto a
	}
	a7 = 0
	ak = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[69])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[40])))
	gK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	gL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[70])))
	w = Fn5003(m, ak+746656, a7, gI, gJ, gK, gL)
	a = m.M
	if w == a7 {
		c = v
		e = aE
		f = a7
		d = b
		goto a
	}
	gM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
	if al == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gO = m.G9
	gP = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[71])))
	if gN != gO {
		goto aM
	}
	gQ = m.Env.PyDict_SetItem(m, b, dl, w)
	a = m.M
	dm = gQ
aN:
	dn = 0
	if dn <= dm {
		goto aO
	}
	c = dn
	e = aE
	f = w
	d = b
	goto a
aM:
	gR = m.Env.PyObject_SetItem(m, b, dl, w)
	a = m.M
	dm = gR
	goto aN
aO:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto L
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	dq = 9
	dr = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[39])))
	gT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[13])))
	L = Fn5004(m, gS, gT, b)
	a = m.M
	if L == 0 {
		A = dq
		B = b
		goto d
	}
	gU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	ds = 0
	dt = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[10])))
	gW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[39])))
	gX = m.Env.PyDict_SetItem(m, gV, gW, L)
	a = m.M
	if gX < ds {
		c = ds
		e = dq
		f = L
		d = b
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		g = 1
		h = 56
		goto b
	}
	dy = 0
	dz = 56
	dA = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[57])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[39])))
	g0 = m.Env.PyDict_SetItem(m, x, gY, gZ)
	a = m.M
	if g0 < dy {
		V = dz
		W = dy
		X = x
		goto h
	}
	dB = 0
	am = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[72])))
	g2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	g4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
	D = Fn5003(m, am+746672, dB, g1, g2, g3, g4)
	a = m.M
	if D == 0 {
		c = dB
		e = dz
		f = 0
		d = x
		goto a
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = x
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
	if an == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	dC = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[10])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[72])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, D)
	a = m.M
	if !(0 <= g8) {
		G = 56
		H = D
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		goto O
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		g = 1
		h = 68
		goto b
	}
	dF = 68
	dG = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[57])))
	ha = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[74])))
	hb = m.Env.PyDict_SetItem(m, y, g9, ha)
	a = m.M
	if hb < 0 {
		G = dF
		H = y
		goto g
	}
	ao = m.G1
	dH = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[75])))
	hd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	he = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[10])))
	hf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	E = Fn5003(m, ao+746688, dH, hc, hd, he, hf)
	a = m.M
	if E == dH {
		G = dF
		H = y
		goto g
	}
	hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = y
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	if ap == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	dI = 0
	dJ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[10])))
	hi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[75])))
	hj = m.Env.PyDict_SetItem(m, hh, hi, E)
	a = m.M
	if !(dI <= hj) {
		V = 68
		W = dI
		X = E
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		g = 1
		h = 80
		goto b
	}
	a8 = 0
	dM = 80
	dN = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[57])))
	hl = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[77])))
	hm = m.Env.PyDict_SetItem(m, z, hk, hl)
	a = m.M
	if !(a8 <= hm) {
		c = a8
		e = dM
		f = 0
		d = z
		goto a
	}
	aq = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	ho = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[40])))
	hp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	hq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[79])))
	F = Fn5003(m, aq+746704, 8, hn, ho, hp, hq)
	a = m.M
	if F == 0 {
		c = a8
		e = dM
		f = 0
		d = z
		goto a
	}
	hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = z
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	if ar == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	dO = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[10])))
	ht = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[78])))
	hu = m.Env.PyDict_SetItem(m, hs, ht, F)
	a = m.M
	if !(0 <= hu) {
		G = 80
		H = F
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto Q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		goto c
	}
	dR = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[10])))
	hw = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[80])))
	hx = m.Env.PyDict_SetItem(m, hv, hw, U)
	a = m.M
	if !(0 <= hx) {
		G = 1
		H = U
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
V:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF != 0 {
		goto e
	}
	hG = m.G1
	hH = m.G3
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	m.Env.PyErr_SetString(m, hI, hG+62641)
	a = m.M
	goto e
X:
	eb = 0
	goto Y
}
func Fn5558(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, d, eR, bG, eS, eT, eU, bH, bI, aC, a5, bJ, bK, bL, bM, bN int32
	var bO, a6, eV, eW, eX, eY, a7, bP, a8, bQ, eZ, bR, a9, e0, bS, e1 int32
	var bT, bU, bV, bW, bX, bY, bZ, ba, g, an, b0, b1, bb, e2, e3, V int32
	var aD, s, e4, e5, b2, b3, e6, b4, b5, bc, ao, e7, e8, bd, aE, be int32
	var bf, aF, aG, bg, aH, bh, bi, e9, b6, b7, aI, fa, aJ, b8, b9, fb int32
	var ca, cb, fc, bj, cc, fd, cd, fe, ce, cf, cg, bk, bl, bm, ff, fg int32
	var fh, ch, fi, ci, fj, cj, fk, ck, ap, cl, cm, cn, co, fl, fm, bn int32
	var fn, fo, fp, cp, cq, cr, cs, ct, cu, cv, fq, fr, fs, ft, fu, bo int32
	var fv, fw, fx, fy, bp, fz, fA, cw, fB, fC, k, bq, fD, fE, fF, fG int32
	var fH, fI, W, aK, fJ, fK, X, cx, fL, fM, fN, cy, cz, br, fO, fP int32
	var fQ, j, cA, cB, aL, cC, Y, cD, fR, fS, fT, cE, cF, Z, cG, fU int32
	var fV, fW, cH, cI, cJ, cK, cL, fX, fY, t, cM, fZ, cN, aa, cO, f0 int32
	var f1, f2, cP, cQ, cR, cS, cT, f3, f4, u, cU, f5, cV, ab, cW, f6 int32
	var f7, f8, cX, cY, cZ, c0, f9, ga, p, gb, c1, gc, c2, gd, ge, v int32
	var c3, c4, aM, gf, gg, gh, c5, c6, c7, c8, gi, gj, w, gk, c9, ac int32
	var da, gl, gm, gn, db, dc, dd, de, df, gp, gq, x, gr, dg, ad, dh int32
	var gs, gt, gu, di, dj, dk, dl, dm, dn, gv, gw, aq, do, gx, gy, ae int32
	var dp, dq, aN, dr, gz, gA, gB, ds, dt, h, du, gC, gD, i, aO, gE int32
	var dv, gF, gG, e, gH, gI, dw, dx, dy, gJ, gK, dz, bs, aP, l, bt int32
	var dA, gL, gM, gN, ar, gO, gP, gQ, gR, n, gS, as, gT, gU, gV, dB int32
	var gW, gX, dC, dD, dE, dF, y, f, dG, dH, gY, gZ, g0, dI, dJ, g1 int32
	var g2, g3, dK, dL, g4, g5, g6, bu, dM, g7, g8, g9, at, ha, hb, hc int32
	var hd, o, he, au, hf, hg, hh, dN, hi, hj, dO, dP, dQ, dR, bv, av int32
	var hk, hl, z, q, dS, dT, hm, hn, ho, aw, hp, hq, hr, hs, A, ht int32
	var ax, dU, B, dV, dW, dX, dY, hu, hv, hw, dZ, hx, hy, d0, d1, d2 int32
	var d3, d4, d5, hz, hA, C, hB, d6, d7, hC, hD, hE, d8, d9, ea, eb int32
	var ec, ed, ee, ef, af, eg, eh, hF, hG, hH, ei, ej, ag, ah, ai, ek int32
	var bw, el, ay, az, aA, em, en, eo, aQ, aR, aS, ep, D, E, F, G int32
	var bx, by, bz, aj, ak, al, am, aT, aU, aV, aW, aB, r, H, I, J int32
	var K, L, N, O, eq, er, aX, aY, aZ, a0, a1, a2, a3, es, et, P int32
	var Q, R, S, T, U, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var bA, bB, eF, eG, hI, hJ, hK, bC, bD, eH, eI, eJ, eK, b, c, hL int32
	var eL, hM, hN, bE, eM, a4, hO, eN, eO, hP, hQ, hR, hS, hT, hU, eP int32
	var bF int32
	_, _, _, _, _ = eZ, gS, he, ht, hB
	eQ = m.G0
	d = eQ - 256
	m.G0 = d
	eR = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[81])))
	if bG == 0 {
		goto ae
	}
	if bG != l0 {
		goto af
	}
	bF = 0
w:
	m.G0 = d + 256
	return bF
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bH + 1
ag:
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[81]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[82]))) = aC
	a5 = 0
	if aC != 0 {
		goto ah
	}
	b = a5
	c = 1
a:
	hL = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[81])))
	if eL == 0 {
		goto ai
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[82])))
	if b^1|base.B2i32(hN == 0) != 0 {
		a4 = eL
		goto aj
	}
	bE = m.G1
	Fn5574(m, bE+29354, c, bE+2052)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[81])))
	if eM == 0 {
		goto c
	}
	a4 = eM
aj:
	hO = m.G1
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[81]))) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eN {
		goto c
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eO
	if eO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[81])))
	if hU != 0 {
		goto ak
	}
	eP = -1
al:
	bF = eP
	goto w
af:
	eS = m.G1
	eT = m.G6
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+122150)
	a = m.M
	bF = -1
	goto w
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
am:
	bK = m.G1
	bL = m.Env.PyImport_AddModuleRef(m, bK+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[83]))) = bL
	if bL == 0 {
		b = a5
		c = 1
		goto a
	}
	bM = m.G1
	bN = m.Env.PyImport_AddModuleRef(m, bM+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[84]))) = bN
	if bN == 0 {
		b = a5
		c = 1
		goto a
	}
	bO = 0
	a6 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[81])))
	eW = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[83])))
	eX = m.Env.PyObject_SetAttrString(m, eV, a6+106005, eW)
	a = m.M
	if !(bO <= eX) {
		b = bO
		c = 1
		goto a
	}
	eY = m.G7
	a7 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if a7&-65536 == 51314688 {
		goto an
	}
	bP = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(a7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(a7)>>(uint(bP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a8 + 29359
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a8 + 61814
	bQ = d + 48
	eZ = m.Env.PyOS_snprintf(m, bQ, int32(200), a8+92658, d+bP)
	a = m.M
	bR = 1
	a9 = 0
	e0 = m.Env.PyErr_WarnEx(m, a9, bQ, bR)
	a = m.M
	if e0 < a9 {
		b = a9
		c = bR
		goto a
	}
an:
	bS = 0
	e1 = m.G1
	bT = m.Env.PyTuple_New(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[85]))) = bT
	if bT == 0 {
		b = bS
		c = 1
		goto a
	}
	bU = 0
	bV = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, bV+125401, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[86]))) = bW
	if bW == 0 {
		b = bU
		c = 1
		goto a
	}
	bX = 0
	bY = m.G1
	bZ = m.Env.PyUnicode_FromStringAndSize(m, bY+125401, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[87]))) = bZ
	if bZ == 0 {
		b = bX
		c = 1
		goto a
	}
	ba = 0
	g = m.Env.PyBytes_FromStringAndSize(m, ba, int32(828))
	a = m.M
	if g == ba {
		b = ba
		c = 1
		goto a
	}
	an = g + 16
	b0 = 0
	b1 = b0
	bb = b0
ao:
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+369120+bb))))
	V = b1
	aD = e3 | 65280
	s = bb + 1
ap:
	if aD&1 == 0 {
		goto aq
	}
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+369120+s))))
	*(*uint8)(unsafe.Add(a, uint32(an+V))) = uint8(e5)
	b2 = 1
	aF = V + b2
	aG = s + b2
ar:
	if 828 <= uint32(aF) {
		goto as
	}
	if aD&512 == 0 {
		b1 = aF
		bb = aG
		goto ao
	}
	V = aF
	aD = int32(uint32(aD) >> 1)
	s = aG
	goto ap
as:
	if aG != 620 {
		goto at
	}
	bg = 0
	aH = bg
	bh = bg
	bi = bg
au:
	e9 = m.G1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+368864+aH))))
	b7 = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, an+bh, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aI
	if aI == b7 {
		aJ = aI
		goto x
	}
	if uint32(bi) < 11 {
		aJ = aI
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aJ = fa
x:
	if aJ != 0 {
		goto av
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	b = 0
	c = 1
	goto a
aq:
	b3 = s + 2
	e6 = m.G1
	b4 = e6 + 369120 + s
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	bc = b5 & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b4+1))))
	if b5 <= -1 {
		goto aw
	}
	bd = b3
	aE = ao
	be = bc
z:
	bf = aE + 3
	if bf == 0 {
		goto ax
	}
	base.MemoryCopy(m, an+V, an+(V-(be+aE))+-3, bf)
ax:
	aF = bf + V
	aG = bd
	goto ar
aw:
	if !(base.I32_extend8_s(ao) < 0) {
		bd = b3
		aE = ao & 31
		be = ao<<2&384 + bc
		goto z
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+369120+s+2))))
	bd = s + 3
	aE = e8
	be = ao<<7&16256 + bc
	goto z
A:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = eJ
	c = eK
	goto a
at:
	hI = m.G1
	hJ = m.G6
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, hI+90949)
	a = m.M
	bC = 1
	bD = 0
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eH {
		b = bD
		c = bC
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eI
	if eI != 0 {
		b = bD
		c = bC
		goto a
	}
	eJ = bD
	eK = bC
	goto A
ay:
	fc = m.G1
	bj = an + ca
	cc = m.Env.PyBytes_FromStringAndSize(m, bj, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[88]))) = cc
	if cc == 0 {
		goto j
	}
	fd = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, bj+5, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[89]))) = cd
	if cd == 0 {
		goto j
	}
	fe = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, bj+19, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[90]))) = ce
	if ce == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = 124
az:
	bl = 1
	bm = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff+957140+bk)))
	fh = m.Env.PyObject_Hash(m, fg)
	a = m.M
	if fh == -1 {
		b = bm
		c = bl
		goto a
	}
	ch = bk + 4
	if ch != 384 {
		bk = ch
		goto az
	}
	fi = m.G1
	ci = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[91]))) = ci
	if ci == 0 {
		b = bm
		c = bl
		goto a
	}
	fj = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[92]))) = cj
	if cj == 0 {
		b = bm
		c = bl
		goto a
	}
	fk = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = fk
	ck = 1
	ap = m.Env.PyTuple_Pack(m, ck, d)
	a = m.M
	if ap == 0 {
		goto aA
	}
	cl = m.G1
	cm = Fn5559(m, 0, cl+757520, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[93]))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cn {
		bn = cm
		goto aB
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = co
	if co != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[93])))
	bn = fm
aB:
	if bn != 0 {
		cp = bn
		goto C
	}
aA:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aD
	}
	b = ck
	c = 1
	goto a
av:
	fb = m.G1
	*(*int32)(unsafe.Add(a, uint32(fb+957140+aH+124))) = aJ
	ca = bh + b6
	cb = bi + 1
	if cb != 62 {
		aH = aH + 4
		bh = ca
		bi = cb
		goto au
	}
	goto ay
j:
	bA = 1
	bB = 0
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		b = bB
		c = bA
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eG
	if eG == 0 {
		eJ = bB
		eK = bA
		goto A
	}
	b = bB
	c = bA
	goto a
C:
	cq = m.G1
	cr = 0
	cs = Fn5559(m, cp, cq+757608, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[94]))) = cs
	if cs == cr {
		goto aE
	}
	ct = m.G1
	cu = 0
	cv = Fn5559(m, cu, ct+757628, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[95]))) = cv
	if cv != 0 {
		goto aF
	}
aE:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		goto b
	}
aF:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto b
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto b
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[96])))
	if fu == 0 {
		goto aG
	}
	bo = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[81])))
	fw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[97])))
	fx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[98])))
	fy = m.Env.PyObject_SetAttr(m, fv, fw, fx)
	a = m.M
	if fy < 0 {
		goto b
	}
aG:
	bp = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bp == 0 {
		goto b
	}
	fz = m.G1
	fA = m.Env.PyDict_GetItemString(m, bp, fz+29359)
	a = m.M
	if fA != 0 {
		goto aH
	}
	cw = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[81])))
	fC = m.Env.PyDict_SetItemString(m, bp, cw+29359, fB)
	a = m.M
	if fC < 0 {
		goto b
	}
aH:
	k = m.G1
	bq = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = bq
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = bq
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101]))) = bq
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102]))) = k + 957504
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103]))) = k + 957460
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104]))) = k + 957452
	fD = Fn5560(m)
	a = m.M
	if fD < 0 {
		goto b
	}
	fE = Fn5561(m)
	a = m.M
	if fE < 0 {
		goto b
	}
	fF = Fn5562(m)
	a = m.M
	if fF < 0 {
		goto b
	}
	fG = Fn5563(m)
	a = m.M
	if fG < 0 {
		goto b
	}
	fH = Fn5564(m)
	a = m.M
	if fH < 0 {
		goto b
	}
	fI = Fn5565(m)
	a = m.M
	if fI < 0 {
		goto b
	}
	W = 1
	aK = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[105])))
	X = Fn5566(m, fK, aK, aK)
	a = m.M
	if X != 0 {
		goto aI
	}
	b = W
	c = 3
	goto a
aD:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[93])))
	cp = fp
	goto C
b:
	eE = 1
	b = eE
	c = eE
	goto a
aI:
	cx = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[82])))
	fM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[105])))
	fN = m.Env.PyDict_SetItem(m, fL, fM, X)
	a = m.M
	if 0 <= fN {
		goto aJ
	}
	aU = X
	aV = 3
	aW = aK
k:
	aB = 0
	r = aU
	H = aV
	I = aB
	J = aW
	K = aB
	L = aB
	N = aB
	O = aB
g:
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eq {
		goto D
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	if er != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if L == 0 {
		P = H
		Q = I
		R = J
		S = K
		T = N
		U = O
		goto l
	}
	aX = H
	aY = I
	aZ = J
	a0 = K
	a1 = L
	a2 = N
	a3 = O
aK:
	es = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < es {
		P = aX
		Q = aY
		R = aZ
		S = a0
		T = a2
		U = a3
		goto l
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	if et != 0 {
		P = aX
		Q = aY
		R = aZ
		S = a0
		T = a2
		U = a3
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	P = aX
	Q = aY
	R = aZ
	S = a0
	T = a2
	U = a3
l:
	if T == 0 {
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto m
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ew {
		goto n
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ex
	if ex != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if S == 0 {
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto o
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if R == 0 {
		b = W
		c = P
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		b = W
		c = P
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD != 0 {
		b = W
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b = W
	c = P
	goto a
aJ:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	br = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
	j = Fn5566(m, fQ, d+48, 2)
	a = m.M
	if j == 0 {
		b = W
		c = 4
		goto a
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	aL = 4
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[106])))
	Y = Fn5567(m, j, cC)
	a = m.M
	if Y == 0 {
		aU = j
		aV = aL
		aW = aK
		goto k
	}
	cD = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[82])))
	fT = m.Env.PyDict_SetItem(m, fS, cC, Y)
	a = m.M
	if fT < cD {
		aj = j
		ak = aL
		al = cD
		am = Y
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	Z = Fn5567(m, j, cB)
	a = m.M
	if Z == 0 {
		by = j
		bz = aL
		goto q
	}
	cG = 0
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[82])))
	fW = m.Env.PyDict_SetItem(m, fV, cB, Z)
	a = m.M
	if fW < cG {
		aj = j
		ak = aL
		al = cG
		am = Z
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	cL = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[110])))
	t = Fn5566(m, fY, d+48, 1)
	a = m.M
	if t != 0 {
		goto aL
	}
	b = 1
	c = 5
	goto a
d:
	aT = 0
	r = aj
	H = ak
	I = aT
	J = al
	K = aT
	L = am
	N = aT
	O = aT
	goto g
q:
	aU = by
	aV = bz
	aW = 0
	goto k
aL:
	cM = 5
	fZ = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[109])))
	aa = Fn5567(m, t, cN)
	a = m.M
	if aa == 0 {
		by = t
		bz = cM
		goto q
	}
	cO = 0
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[82])))
	f2 = m.Env.PyDict_SetItem(m, f1, cN, aa)
	a = m.M
	if f2 < cO {
		aj = t
		ak = cM
		al = cO
		am = aa
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	cT = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[112])))
	u = Fn5566(m, f4, d+48, 1)
	a = m.M
	if u == 0 {
		b = 1
		c = 6
		goto a
	}
	cU = 6
	f5 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[111])))
	ab = Fn5567(m, u, cV)
	a = m.M
	if ab == 0 {
		by = u
		bz = cU
		goto q
	}
	cW = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[82])))
	f8 = m.Env.PyDict_SetItem(m, f7, cV, ab)
	a = m.M
	if f8 < cW {
		aj = u
		ak = cU
		al = cW
		am = ab
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cZ {
		goto L
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c0
	if c0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[105])))
	p = Fn5568(m, ga)
	a = m.M
	if p == 0 {
		b = 1
		c = 8
		goto a
	}
	gb = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[113])))
	gc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if c2 == 0 {
		goto aM
	}
	gd = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, p, c1)
	a = m.M
	v = gd
aN:
	if v != 0 {
		goto aO
	}
	aU = p
	aV = 8
	aW = 0
	goto k
aM:
	ge = m.Env.PyObject_GetAttr(m, p, c1)
	a = m.M
	v = ge
	goto aN
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aM = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[114])))
	gh = m.Env.PyObject_RichCompare(m, v, gg, int32(5))
	a = m.M
	c5 = Fn5569(m, gh)
	a = m.M
	if aM <= c5 {
		goto aP
	}
	D = 8
	E = v
	F = aM
	G = 0
e:
	bx = 0
	aX = D
	aY = bx
	aZ = bx
	a0 = bx
	a1 = E
	a2 = F
	a3 = G
	goto aK
aP:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if c5 == 0 {
		goto aQ
	}
	c8 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[112])))
	w = Fn5566(m, gj, d+48, 1)
	a = m.M
	if w != 0 {
		goto aR
	}
	b = 1
	c = 9
	goto a
h:
	dn = 13
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[111])))
	aq = Fn5568(m, gw)
	a = m.M
	if aq != 0 {
		goto aS
	}
	b = 1
	c = dn
	goto a
O:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto h
aQ:
	df = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[116])))
	x = Fn5566(m, gq, d+48, 1)
	a = m.M
	if x != 0 {
		goto aT
	}
	b = 1
	c = 11
	goto a
aR:
	gk = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[115])))
	ac = Fn5567(m, w, c9)
	a = m.M
	if ac == 0 {
		D = 9
		E = w
		F = aM
		G = 0
		goto e
	}
	da = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[82])))
	gn = m.Env.PyDict_SetItem(m, gm, c9, ac)
	a = m.M
	if !(da <= gn) {
		aj = ac
		ak = 9
		al = da
		am = w
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de == 0 {
		dm = w
		goto O
	}
	goto h
aT:
	gr = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[115])))
	ad = Fn5567(m, x, dg)
	a = m.M
	if ad == 0 {
		D = 11
		E = x
		F = aM
		G = 0
		goto e
	}
	dh = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[82])))
	gu = m.Env.PyDict_SetItem(m, gt, dg, ad)
	a = m.M
	if !(dh <= gu) {
		aj = ad
		ak = 11
		al = dh
		am = x
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto h
	}
	dm = x
	goto O
aS:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = do
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gy
	ae = Fn5570(m, aq, d+52, -2147483647, do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	if ae == 0 {
		b = 1
		c = dn
		goto a
	}
	aN = 0
	dr = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[82])))
	gA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[117])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, ae)
	a = m.M
	if !(aN <= gB) {
		D = 13
		E = ae
		F = 0
		G = aN
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto S
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b = 1
		c = 16
		goto a
	}
	du = 16
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[106])))
	i = Fn5568(m, gD)
	a = m.M
	if i == 0 {
		D = du
		E = h
		F = 0
		G = aN
		goto e
	}
	aO = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[85])))
	dv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[118])))
	gF = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[119])))
	gG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	e = Fn5571(m, i, gE, dv, dv, h, gF, gG)
	a = m.M
	if e == 0 {
		D = du
		E = h
		F = i
		G = aN
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gI = m.G9
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[85])))
	dy = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[121])))
	if gH != gI {
		goto aU
	}
	gJ = m.Env.PyDict_SetItem(m, e, dy, dx)
	a = m.M
	dz = gJ
aV:
	bs = 0
	if bs <= dz {
		goto aW
	}
	aQ = 24
	aR = 0
	aS = bs
r:
	ep = 0
	r = e
	H = aQ
	I = aR
	J = aS
	K = ep
	L = h
	N = i
	O = ep
	goto g
aU:
	gK = m.Env.PyObject_SetItem(m, e, dy, dx)
	a = m.M
	dz = gK
	goto aV
aW:
	aP = 26
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		en = aP
		eo = bs
		goto T
	}
	bt = 0
	dA = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[122])))
	gM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[115])))
	gN = m.Env.PyDict_SetItem(m, l, gL, gM)
	a = m.M
	if gN < bt {
		ay = aP
		az = bt
		aA = l
		goto i
	}
	ar = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[123])))
	gP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[119])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	gR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[124])))
	n = Fn5572(m, ar+757472, gO, gP, gQ, gR)
	a = m.M
	if n == 0 {
		ay = aP
		az = bt
		aA = l
		goto i
	}
	gS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	if as == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = m.G9
	gV = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[125])))
	if gT != gU {
		goto aX
	}
	gW = m.Env.PyDict_SetItem(m, e, dB, n)
	a = m.M
	dC = gW
aY:
	dD = 0
	if dC < dD {
		ag = aP
		ah = dD
		ai = n
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	y = 29
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		bw = y
		goto t
	}
	dG = 0
	dH = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[126])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[127])))
	g0 = m.Env.PyDict_SetItem(m, f, gY, gZ)
	a = m.M
	if g0 < dG {
		ag = y
		ah = dG
		ai = f
		goto f
	}
	dI = 0
	dJ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[128])))
	g2 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[129])))
	g3 = m.Env.PyDict_SetItem(m, f, g1, g2)
	a = m.M
	if g3 < dI {
		ag = y
		ah = dI
		ai = f
		goto f
	}
	dK = 0
	dL = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[130])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[131])))
	g6 = m.Env.PyDict_SetItem(m, f, g4, g5)
	a = m.M
	if g6 < dK {
		ag = y
		ah = dK
		ai = f
		goto f
	}
	bu = 0
	dM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[122])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[132])))
	g9 = m.Env.PyDict_SetItem(m, f, g7, g8)
	a = m.M
	if g9 < bu {
		ag = y
		ah = bu
		ai = f
		goto f
	}
	at = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[133])))
	hb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	hc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	hd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[134])))
	o = Fn5572(m, at+757488, ha, hb, hc, hd)
	a = m.M
	if o == 0 {
		ag = y
		ah = bu
		ai = f
		goto f
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = f
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
	if au == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	hf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hg = m.G9
	hh = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[135])))
	if hf != hg {
		goto aZ
	}
	hi = m.Env.PyDict_SetItem(m, e, dN, o)
	a = m.M
	dO = hi
a0:
	dP = 0
	if dO < dP {
		ay = y
		az = dP
		aA = o
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bv = 0
	av = 37
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[107])))
	z = Fn5568(m, hl)
	a = m.M
	if z == bv {
		en = av
		eo = bv
		goto T
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		aQ = av
		aR = z
		aS = bv
		goto r
	}
	dS = 0
	dT = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[122])))
	hn = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[132])))
	ho = m.Env.PyDict_SetItem(m, q, hm, hn)
	a = m.M
	if ho < dS {
		goto W
	}
	aw = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[136])))
	hq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[119])))
	hr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[82])))
	hs = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137])))
	A = Fn5572(m, aw+757504, hp, hq, hr, hs)
	a = m.M
	if A == 0 {
		goto W
	}
	ht = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = q
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	if ax == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dU
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = A
	B = Fn5570(m, z, d+52, -2147483647, dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto X
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	if B == 0 {
		bw = av
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hv = m.G9
	hw = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[138])))
	if hu != hv {
		goto a1
	}
	hx = m.Env.PyDict_SetItem(m, e, dZ, B)
	a = m.M
	d0 = hx
a2:
	d1 = 0
	if d0 < d1 {
		ay = av
		az = d1
		aA = B
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	d4 = 16
	d5 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	hA = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[85])))
	C = Fn5573(m, i, hz, hA, e, h)
	a = m.M
	if C == 0 {
		bw = d4
		goto t
	}
	hB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	d6 = 0
	d7 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[82])))
	hD = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[118])))
	hE = m.Env.PyDict_SetItem(m, hC, hD, C)
	a = m.M
	if hE < d6 {
		ay = d4
		az = d6
		aA = C
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		goto aa
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		goto ab
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto ac
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto ad
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	if ef != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto b
	}
	eg = 0
	eh = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[82])))
	hG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[139])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, af)
	a = m.M
	if eg <= hH {
		goto a3
	}
	D = 1
	E = af
	F = eg
	G = 0
	goto e
T:
	aQ = en
	aR = 0
	aS = eo
	goto r
i:
	em = 0
	r = e
	H = ay
	I = em
	J = az
	K = em
	L = h
	N = i
	O = aA
	goto g
aX:
	gX = m.Env.PyObject_SetItem(m, e, dB, n)
	a = m.M
	dC = gX
	goto aY
t:
	el = 0
	aQ = bw
	aR = el
	aS = el
	goto r
f:
	ek = 0
	r = e
	H = ag
	I = ek
	J = ah
	K = ai
	L = h
	N = i
	O = ek
	goto g
aZ:
	hj = m.Env.PyObject_SetItem(m, e, dN, o)
	a = m.M
	dO = hj
	goto a0
W:
	r = e
	H = av
	I = z
	J = q
	K = dS
	L = h
	N = i
	O = 0
	goto g
a1:
	hy = m.Env.PyObject_SetItem(m, e, dZ, B)
	a = m.M
	d0 = hy
	goto a2
a3:
	ei = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ei {
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ej
	if ej != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
ai:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP != 0 {
		goto c
	}
	hQ = m.G1
	hR = m.G3
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.Env.PyErr_SetString(m, hS, hQ+29354)
	a = m.M
	goto c
ak:
	eP = 0
	goto al
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, fa, b, fb, a9, ba, bG, fc, fd, S, aV, fe, ff, fg, aW, bH int32
	var aq, bI, aX, bJ, fh, bK, bL, ak, fi, aY, fj, fk, fl, bM, bN, fm int32
	var bO, bP, bQ, bR, bS, bT, c, bU, bb, fn, fo, fp, al, bc, fq, fr int32
	var T, bV, bW, bX, bY, bZ, b0, d, b1, fs, bd, ft, ar, b2, b3, fu int32
	var fv, fw, b4, k, fx, b5, fy, b6, fz, fA, H, b7, b8, b9, as, fB int32
	var fC, fD, fE, am, ca, fF, cb, cc, cd, ce, cf, fG, be, fH, at, cg int32
	var ch, fI, fJ, fK, ci, l, fL, cj, fM, ck, fN, fO, I, cl, cm, cn int32
	var bf, au, fP, fQ, fR, fS, an, co, fT, cp, cq, cr, cs, ct, fU, bg int32
	var fV, av, cu, cv, fW, fX, fY, cw, n, fZ, cx, f0, cy, f1, f2, J int32
	var cz, cA, cB, bh, aw, f3, f4, f5, f6, ao, cC, f7, cD, cE, cF, cG int32
	var U, f8, bi, V, f9, cH, bj, cI, bk, cJ, ga, W, i, o, bl, cK int32
	var gb, f, gc, cL, bm, gd, cM, ge, gf, g, cN, cO, gg, gh, ax, cP int32
	var bn, cQ, cR, cS, gi, gj, bo, bp, cT, cU, cV, cW, ap, ay, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, az int32
	var gk, X, K, gl, de, gm, gn, gp, gq, gr, bq, df, br, dg, gs, dh int32
	var bs, di, gt, gu, bt, gv, aZ, dj, a0, dk, dl, gw, dm, gx, a1, gy int32
	var dn, do, dp, a2, dq, dr, ds, dt, du, dv, gz, gA, aA, gB, gC, gD int32
	var gE, L, dw, gF, bu, gG, aB, dx, dy, gH, gI, gJ, dz, p, gK, dA int32
	var gL, dB, gM, gN, Y, dC, dD, dE, dF, dG, gO, dH, dI, dJ, dK, gP int32
	var dL, bv, gQ, dM, gR, gS, q, gT, dN, gU, dO, gV, gW, e, dP, dQ int32
	var dR, dS, dT, dU, gX, bw, gY, aC, dV, dW, gZ, g0, g1, dX, r, g2 int32
	var dY, g3, dZ, g4, g5, Z, d0, d1, d2, d3, d4, g6, g7, N, g8, d5 int32
	var g9, d6, ha, hb, aa, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, aD int32
	var hc, hd, he, hf, s, eh, hg, bx, hh, aE, ei, ej, hi, hj, hk, ek int32
	var t, hl, el, hm, em, hn, ho, ab, en, eo, hp, ep, eq, er, es, et int32
	var hq, eu, aF, hr, hs, ht, hu, O, hv, hw, P, hx, ev, hy, ew, hz int32
	var hA, ac, ex, ey, ez, hB, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, by, bz, bA, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, u, h, j, v, w, x, eR, eS, eT, eU, ad, ae, af, ag int32
	var ah, ai, eV, eW, aO, aP, aQ, aR, aS, y, z, A, B, C, eX, eY int32
	var D, E, F, Q, eZ, e0, e1, bB, hC, bC, a3, a4, a5, bD, e2, a6 int32
	var a7, e3, e4, e5, aj, R, G, e6, e7, a8, e8, e9, aT, aU int32
	var hD, bE int64
	_, _, _ = fg, fi, fl
	bF = 0
	fa = m.G0
	b = fa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	fb = m.G1
	hD = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hD
	if l3 == bF {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto c
	}
	if a9 == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 27864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 125401
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aY+124823, b)
	a = m.M
c:
	bT = m.G1
	Fn5725(m, bT+27539, 143, bT+1056)
	a = m.M
	aT = 0
	aU = b
j:
	m.G0 = aU + 64
	return aT
f:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if a8 == 0 {
		aT = R
		aU = G
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e8 {
		aT = R
		aU = G
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e9
	if e9 != 0 {
		aT = R
		aU = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aT = R
	aU = G
	goto j
H:
	aj = e4
	R = 0
	G = e5
	goto f
k:
	e3 = m.G1
	Fn5725(m, e3+27539, a7, e3+1056)
	a = m.M
	e4 = a6
	e5 = b
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU + 1
aH:
	bb = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[142])))
	fp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[143])))
	al = Fn5712(m, fo, b+56, 1, fp, 2)
	a = m.M
	if al != 0 {
		goto aI
	}
	a6 = c
	a7 = 145
	goto k
J:
	fm = *(*int32)(unsafe.Add(a, uint32(aX)+152))
	bO = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, aX, 0)
	a = m.M
	if bO != 0 {
		c = bO
		goto I
	}
	bP = 143
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		a6 = bQ
		a7 = bP
		goto k
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	a6 = bS
	a7 = bP
	goto k
aJ:
	if S == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
r:
	bI = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[144])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[145])))
	if bJ < 1 {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if fh != 24 {
		goto J
	}
	bK = m.G1
	bL = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[145]))) = bL
	ak = *(*int32)(unsafe.Add(a, uint32(bK+957700+bL<<2)+1220))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(ak))) = bE
	fi = m.Env.PyObject_Init(m, ak, aX)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
	goto I
E:
	if l2 != 1 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aq = aW
	goto r
F:
	fc = m.G1
	fd = Fn5896(m, l3, l1+l2<<2, b+56, b+52, l2, a9, fc+27864)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fd < 0 {
		goto aJ
	}
	if l2 != 0 {
		aq = S
		goto r
	}
	if S != 0 {
		aq = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV + 27864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV + 125401
	fe = m.G10
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, aV+124823, b+32)
	a = m.M
	goto c
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bG + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	goto F
aI:
	bc = 0
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[141])))
	T = Fn5713(m, al, fr)
	a = m.M
	if T != 0 {
		goto aM
	}
	bV = 0
	aJ = bV
	aK = bV
	aL = al
	aM = bc
	aN = 145
l:
	u = aJ
	h = aK
	j = aL
	v = aM
	w = 0
	x = aN
a:
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eR {
		goto K
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eS
	if eS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if h == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if u == 0 {
		aO = c
		aP = b
		aQ = v
		aR = w
		aS = x
		goto t
	}
	ad = u
	ae = c
	af = b
	ag = v
	ah = w
	ai = x
m:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		aO = ae
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		aO = ae
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aO = ae
	aP = af
	aQ = ag
	aR = ah
	aS = ai
t:
	if aQ == 0 {
		D = aO
		E = aP
		F = aR
		Q = aS
		goto b
	}
	y = aO
	z = aP
	A = aQ
	B = aR
	C = aS
d:
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		D = y
		E = z
		F = B
		Q = C
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		D = y
		E = z
		F = B
		Q = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = y
	E = z
	F = B
	Q = C
b:
	eZ = m.G1
	Fn5725(m, eZ+27539, Q, eZ+1056)
	a = m.M
	if F == 0 {
		e4 = D
		e5 = E
		goto H
	}
	e0 = D
	e1 = E
	bB = F
aN:
	hC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = hC
	a3 = e0
	a4 = 0
	a5 = e1
	bD = bB
aO:
	if 1073741823 < bC {
		aj = a3
		R = a4
		G = a5
		goto f
	}
	e2 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = e2
	if e2 != 0 {
		aj = a3
		R = a4
		G = a5
		goto f
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aj = a3
	R = a4
	G = a5
	goto f
aM:
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto L
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		a6 = c
		a7 = 148
		goto k
	}
	b1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[146])))
	bd = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[147])))
	ft = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bd, ft)
	a = m.M
	if ar == 0 {
		goto aQ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b2 {
		k = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2 + 1
	k = ar
N:
	fx = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[148])))
	fy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b6 == 0 {
		goto aR
	}
	fz = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, k, b5)
	a = m.M
	H = fz
aS:
	if H != 0 {
		goto aT
	}
	aJ = 0
	aK = k
	aL = d
	aM = bc
	aN = 148
	goto l
g:
	aJ = aG
	aK = 0
	aL = d
	aM = aH
	aN = aI
	goto l
O:
	aG = 0
	aH = bc
	aI = 148
	goto g
aQ:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aU
	}
	fu = m.G11
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, b3, fv)
	a = m.M
	if fw == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b4 = Fn5728(m, bd)
	a = m.M
	if b4 == 0 {
		goto O
	}
	k = b4
	goto N
aR:
	fA = m.Env.PyObject_GetAttr(m, k, b5)
	a = m.M
	H = fA
	goto aS
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	b9 = 0
	as = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[149])))
	fC = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[150])))
	fD = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[146])))
	fE = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[151])))
	am = Fn5718(m, as+764376, b9, fB, c, fC, fD, fE)
	a = m.M
	if am == 0 {
		aG = H
		aH = b9
		aI = 148
		goto g
	}
	ca = 0
	fF = m.Env.PyDict_SetItem(m, d, H, am)
	a = m.M
	if fF < ca {
		by = H
		bz = am
		bA = ca
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
R:
	cf = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[146])))
	be = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[147])))
	fH = *(*int32)(unsafe.Add(a, uint32(be)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fG, be, fH)
	a = m.M
	if at == 0 {
		goto aV
	}
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cg {
		l = at
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cg + 1
	l = at
S:
	fL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[152])))
	fM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if ck == 0 {
		goto aW
	}
	fN = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, l, cj)
	a = m.M
	I = fN
aX:
	cl = 149
	if I == 0 {
		eM = l
		eN = cl
		goto T
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bf = 0
	au = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	fQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[150])))
	fR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[146])))
	fS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[153])))
	an = Fn5718(m, au+764392, bf, fP, c, fQ, fR, fS)
	a = m.M
	if an == bf {
		aG = I
		aH = bf
		aI = cl
		goto g
	}
	co = 0
	fT = m.Env.PyDict_SetItem(m, d, I, an)
	a = m.M
	if fT < co {
		by = I
		bz = an
		bA = co
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	ct = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[146])))
	bg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[147])))
	fV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bg, fV)
	a = m.M
	if av == 0 {
		goto aY
	}
	cu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cu {
		n = av
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cu + 1
	n = av
X:
	fZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[154])))
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cy == 0 {
		goto aZ
	}
	f1 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, n, cx)
	a = m.M
	J = f1
a0:
	cz = 152
	if J == 0 {
		eM = n
		eN = cz
		goto T
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	bh = 0
	aw = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[149])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[150])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[146])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[155])))
	ao = Fn5718(m, aw+764408, bh, f3, c, f4, f5, f6)
	a = m.M
	if ao == bh {
		aG = J
		aH = bh
		aI = cz
		goto g
	}
	cC = 0
	f7 = m.Env.PyDict_SetItem(m, d, J, ao)
	a = m.M
	if f7 < cC {
		by = J
		bz = ao
		bA = cC
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bi = f8
a1:
	V = *(*int32)(unsafe.Add(a, uint32(bi)))
	if V == 0 {
		goto a2
	}
	f9 = m.G5
	if V != f9 {
		goto a3
	}
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cH != 0 {
		bi = cH
		goto a1
	}
	bj = 0
	W = bj
	i = bj
	o = bj
a4:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cK {
		f = bl
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cK + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = gb
a5:
	gc = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[156])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cM == 0 {
		goto a6
	}
	ge = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, bm, cL)
	a = m.M
	g = ge
a7:
	if g == 0 {
		goto ab
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + 1
a8:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, gh, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		goto v
	}
	bn = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		cR = bn
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ
a9:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if ax == 0 {
		goto ab
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G43
	if gi == gj {
		goto ba
	}
	ap = 0
	ay = f
	cX = b + 60
	cY = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	cZ = Fn5717(m, ay, cX, cY)
	a = m.M
	if ap == 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c0 {
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c1
	if c1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	if cZ == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	if i == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if W == 0 {
		goto y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c8 {
		goto y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c9
	if c9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if o == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db == 0 {
		goto ae
	}
e:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gA = m.G5
	if gz == gA {
		goto n
	}
	aA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[149])))
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[150])))
	gD = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[146])))
	gE = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[158])))
	L = Fn5718(m, aA+764424, 0, gB, c, gC, gD, gE)
	a = m.M
	if L != 0 {
		goto bc
	}
	D = c
	E = b
	F = d
	Q = 161
	goto b
u:
	aJ = by
	aK = bz
	aL = d
	aM = bA
	aN = 148
	goto l
af:
	eQ = 0
	aG = eQ
	aH = eQ
	aI = eP
	goto g
ag:
	eP = 149
	goto af
aV:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bd
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, ch, fJ)
	a = m.M
	if fK == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	ci = Fn5728(m, be)
	a = m.M
	if ci == 0 {
		goto ag
	}
	l = ci
	goto S
aW:
	fO = m.Env.PyObject_GetAttr(m, l, cj)
	a = m.M
	I = fO
	goto aX
T:
	eO = 0
	aJ = eO
	aK = eM
	aL = d
	aM = eO
	aN = eN
	goto l
ah:
	eP = 152
	goto af
aY:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto be
	}
	fW = m.G11
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, cv, fX)
	a = m.M
	if fY == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cw = Fn5728(m, bg)
	a = m.M
	if cw == 0 {
		goto ah
	}
	n = cw
	goto X
aZ:
	f2 = m.Env.PyObject_GetAttr(m, n, cx)
	a = m.M
	J = f2
	goto a0
a3:
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cI + 1
bf:
	bk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cJ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cJ + 1
bg:
	ga = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	i = bk
	o = ga
	goto a4
a6:
	gf = m.Env.PyObject_GetAttr(m, bm, cL)
	a = m.M
	g = gf
	goto a7
ai:
	eL = 0
	u = eL
	h = eL
	j = eI
	v = eJ
	w = d
	x = eK
	goto a
aj:
	eI = L
	eJ = 0
	eK = 161
	goto ai
z:
	g2 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[159])))
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dZ == 0 {
		goto bh
	}
	g4 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, r, dY)
	a = m.M
	Z = g4
bi:
	if Z != 0 {
		goto bj
	}
	u = 0
	h = dQ
	j = r
	v = e
	w = d
	x = dP
	goto a
o:
	Fn5911(m, U, i, W, o)
	a = m.M
	D = c
	E = b
	F = d
	Q = 155
	goto b
ae:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
h:
	az = *(*int32)(unsafe.Add(a, uint32(U)+88))
	gk = m.G67
	if az == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(az)+4))
	K = *(*int32)(unsafe.Add(a, uint32(gk)))
	if X != K {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = 0
	a0 = az
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dk {
		goto A
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dl
	if dl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
A:
	gw = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < dm {
		goto bm
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = dm + 1
bm:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gy
	if a1 == 0 {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = do
	if do != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	dp = *(*int32)(unsafe.Add(a, uint32(U)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = W
	if a2 == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if o == 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dv
	if dv != 0 {
		goto e
	}
	goto ae
ab:
	if f == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
ba:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cT {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cT + 1
bn:
	cU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cU + 1
bo:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto ak
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	ap = bp
	ay = bo
	cX = b + 56
	cY = 2
	goto bb
bk:
	gl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if de&67108864 == 0 {
		goto bp
	}
	gm = Fn5901(m, X, K)
	a = m.M
	bt = gm
al:
	if bt == 0 {
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(U)+88))
	aZ = gv
am:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = dj
	if aZ == dj {
		goto A
	}
	a0 = aZ
	goto bl
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if -1 < gp {
		goto p
	}
	if -1 < de {
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if gq&1073741824 == 0 {
		goto p
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if gr&64 == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)+172))
	if bq == 0 {
		goto bq
	}
	df = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if df < 1 {
		goto o
	}
	br = bq + 16
	dg = df
br:
	gs = *(*int32)(unsafe.Add(a, uint32(br)))
	if gs == K {
		aZ = az
		goto am
	}
	dh = dg + -1
	if dh == 0 {
		goto o
	}
	br = br + 4
	dg = dh
	goto br
p:
	gu = m.Env.PyErr_GivenExceptionMatches(m, X, K)
	a = m.M
	bt = gu
	goto al
bq:
	bs = X
bs:
	if bs == 0 {
		goto bt
	}
	di = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if di != K {
		bs = di
		goto bs
	}
	aZ = az
	goto am
bt:
	gt = m.G14
	bt = base.B2i32(K == gt)
	goto al
n:
	gP = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[156])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dM == 0 {
		goto bu
	}
	gR = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, bv, dL)
	a = m.M
	q = gR
bv:
	if q != 0 {
		goto bw
	}
	D = c
	E = b
	F = d
	Q = 164
	goto b
bc:
	dw = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[146])))
	bu = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[147])))
	gG = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bu, gG)
	a = m.M
	if aB == 0 {
		goto bx
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dx {
		p = aB
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx + 1
	p = aB
an:
	gK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[160])))
	gL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dB == 0 {
		goto by
	}
	gM = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, p, dA)
	a = m.M
	Y = gM
bz:
	dC = 161
	if Y != 0 {
		goto bA
	}
	dD = 0
	u = p
	h = dD
	j = L
	v = dD
	w = d
	x = dC
	goto a
bx:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bB
	}
	gH = m.G11
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, dy, gI)
	a = m.M
	if gJ == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	dz = Fn5728(m, bu)
	a = m.M
	if dz == 0 {
		goto aj
	}
	p = dz
	goto an
by:
	gN = m.Env.PyObject_GetAttr(m, p, dA)
	a = m.M
	Y = gN
	goto bz
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	dG = 0
	gO = m.Env.PyDict_SetItem(m, d, Y, L)
	a = m.M
	if !(dG <= gO) {
		u = dG
		h = 0
		j = L
		v = Y
		w = d
		x = dC
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto n
bu:
	gS = m.Env.PyObject_GetAttr(m, bv, dL)
	a = m.M
	q = gS
	goto bv
bw:
	gT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[148])))
	gU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dO == 0 {
		goto bC
	}
	gV = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, q, dN)
	a = m.M
	e = gV
bD:
	dP = 164
	dQ = 0
	if e != 0 {
		goto bE
	}
	dR = 0
	u = dR
	h = dQ
	j = q
	v = dR
	w = d
	x = dP
	goto a
bC:
	gW = m.Env.PyObject_GetAttr(m, q, dN)
	a = m.M
	e = gW
	goto bD
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	dU = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[146])))
	bw = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[161])))
	gY = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bw, gY)
	a = m.M
	if aC == 0 {
		goto bF
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dV {
		r = aC
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dV + 1
	r = aC
	goto z
bF:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto ar
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, dW, g0)
	a = m.M
	if g1 != 0 {
		goto bG
	}
	y = c
	z = b
	A = e
	B = d
	C = 164
	goto d
ar:
	dX = Fn5728(m, bw)
	a = m.M
	if dX != 0 {
		r = dX
		goto z
	}
	y = c
	z = b
	A = e
	B = d
	C = 164
	goto d
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bh:
	g5 = m.Env.PyObject_GetAttr(m, r, dY)
	a = m.M
	Z = g5
	goto bi
bj:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	d2 = Fn5903(m, e, Z)
	a = m.M
	if !(0 <= d2) {
		ad = Z
		ae = c
		af = b
		ag = e
		ah = d
		ai = 164
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	if d2 != 0 {
		goto bH
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[161])))
	N = Fn5714(m, g7)
	a = m.M
	if N != 0 {
		goto bI
	}
	y = c
	z = b
	A = e
	B = d
	C = 164
	goto d
au:
	eH = m.G1
	Fn5725(m, eH+27539, eG, eH+1056)
	a = m.M
	e0 = c
	e1 = b
	bB = d
	goto aN
i:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if eE <= 1073741823 {
		goto bJ
	}
	aj = c
	R = d
	G = b
	goto f
q:
	aD = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[149])))
	hd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[150])))
	he = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[146])))
	hf = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[162])))
	s = Fn5718(m, aD+764440, 0, hc, c, hd, he, hf)
	a = m.M
	if s != 0 {
		goto bK
	}
	D = c
	E = b
	F = d
	Q = 165
	goto b
bH:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto q
bI:
	g8 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[163])))
	g9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if d6 == 0 {
		goto bL
	}
	ha = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, N, d5)
	a = m.M
	aa = ha
bM:
	if aa != 0 {
		goto bN
	}
	ad = N
	ae = c
	af = b
	ag = e
	ah = d
	ai = 164
	goto m
bL:
	hb = m.Env.PyObject_GetAttr(m, N, d5)
	a = m.M
	aa = hb
	goto bM
bN:
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	d9 = 0
	ea = Fn5903(m, e, aa)
	a = m.M
	if !(d9 <= ea) {
		u = d9
		h = 0
		j = aa
		v = e
		w = d
		x = 164
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto ax
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	if ea != 0 {
		goto q
	}
	goto i
bK:
	eh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[146])))
	bx = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[147])))
	hh = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bx, hh)
	a = m.M
	if aE == 0 {
		goto bO
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ei {
		t = aE
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ei + 1
	t = aE
ay:
	hl = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[164])))
	hm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if em == 0 {
		goto bP
	}
	hn = m.T0[em].(func(*base.Module, int32, int32) int32)(m, t, el)
	a = m.M
	ab = hn
bQ:
	if ab != 0 {
		goto bR
	}
	eI = t
	eJ = s
	eK = 165
	goto ai
bO:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto az
	}
	hi = m.G11
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, ej, hj)
	a = m.M
	if hk != 0 {
		goto bS
	}
	y = c
	z = b
	A = s
	B = d
	C = 165
	goto d
az:
	ek = Fn5728(m, bx)
	a = m.M
	if ek != 0 {
		t = ek
		goto ay
	}
	y = c
	z = b
	A = s
	B = d
	C = 165
	goto d
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bP:
	ho = m.Env.PyObject_GetAttr(m, t, el)
	a = m.M
	ab = ho
	goto bQ
bR:
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	hp = m.Env.PyDict_SetItem(m, d, ab, s)
	a = m.M
	if !(0 <= hp) {
		ad = ab
		ae = c
		af = b
		ag = s
		ah = d
		ai = 165
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hq = m.G5
	if et == hq {
		goto i
	}
	eu = Fn5891(m, et, 1, 0)
	a = m.M
	if eu == 0 {
		eG = 169
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eu
	aF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[149])))
	hs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[150])))
	ht = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[146])))
	hu = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[165])))
	O = Fn5718(m, aF+764456, 0, hr, c, hs, ht, hu)
	a = m.M
	if O == 0 {
		eG = 170
		goto au
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[147])))
	P = Fn5714(m, hw)
	a = m.M
	if P == 0 {
		y = c
		z = b
		A = O
		B = d
		C = 170
		goto d
	}
	hx = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[166])))
	hy = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ew == 0 {
		goto bT
	}
	hz = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, P, ev)
	a = m.M
	ac = hz
bU:
	if ac != 0 {
		goto bV
	}
	ad = P
	ae = c
	af = b
	ag = O
	ah = d
	ai = 170
	goto m
bT:
	hA = m.Env.PyObject_GetAttr(m, P, ev)
	a = m.M
	ac = hA
	goto bU
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	ez = 0
	hB = m.Env.PyDict_SetItem(m, d, ac, O)
	a = m.M
	if !(ez <= hB) {
		u = ez
		h = 0
		j = ac
		v = O
		w = d
		x = 170
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eC {
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eD
	if eD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto i
bJ:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	bC = eF
	a3 = c
	a4 = d
	a5 = b
	bD = d
	goto aO
}
func Fn8739(m *base.Module, l0 int32) int32 {
	a := m.M
	var dZ, d, d0, aZ, d1, d2, d3, a0, a1, af, at, a2, a3, a4, a5, a6 int32
	var a7, au, d4, d5, d6, d7, av, a8, aw, a9, d8, ba, ax, d9, bb, ea int32
	var bc, bd, be, bf, bg, bh, bi, ay, l, V, bj, bk, az, eb, ec, E int32
	var ag, w, ed, ee, bl, bm, ef, bn, bo, aA, W, eg, eh, aB, ah, aC int32
	var aD, ai, aj, aE, ak, aF, aG, ei, bp, bq, al, ej, am, br, bs, ek int32
	var bt, bu, el, bv, bw, em, bx, by, bz, aH, an, ao, en, eo, ep, bA int32
	var eq, bB, er, bC, es, bD, et, bE, X, bF, bG, bH, bI, eu, ev, aI int32
	var ew, ex, ey, bJ, bK, bL, bM, bN, bO, bP, ez, eA, eB, eC, eD, aJ int32
	var eE, eF, eG, eH, aK, eI, eJ, bQ, eK, eL, r, aL, eM, eN, eO, eP int32
	var F, aM, eQ, eR, eS, eT, eU, eV, ap, G, bR, bS, eW, eX, eY, bT int32
	var bU, bV, eZ, aN, e0, x, bW, e1, bX, H, e2, e3, e4, bY, bZ, b0 int32
	var b1, aO, e5, e6, aP, e7, n, b2, b3, aq, b4, I, e8, e9, fa, b5 int32
	var b6, J, fb, fc, fd, b7, b8, b9, ca, cb, fe, aQ, ff, y, cc, fg int32
	var cd, K, fh, fi, fj, ce, cf, cg, ch, aR, fk, fl, ci, fm, z, cj int32
	var fn, ck, L, fo, fp, fq, cl, cm, cn, co, fr, fs, o, ft, fu, fv int32
	var fw, cp, cq, cr, cs, ct, aS, fx, fy, cu, fz, A, cv, fA, cw, N int32
	var fB, fC, fD, cx, cy, cz, cA, fE, fF, u, fG, cB, fH, cC, fI, fJ int32
	var B, cD, cE, fK, fL, fM, cF, cG, cH, cI, fN, cJ, p, cK, cL, cM int32
	var O, fO, fP, fQ, cN, cO, P, fR, fS, fT, cP, cQ, cR, cS, cT, fU int32
	var cU, q, cV, cW, cX, Q, fV, fW, fX, cY, cZ, R, fY, fZ, f0, c0 int32
	var c1, c2, c3, c4, c5, f1, f2, Y, f3, f4, S, c6, c7, c8, f5, f6 int32
	var f7, c9, da, db, f8, f9, Z, ga, gb, T, dc, dd, de, gc, gd, ge int32
	var df, dg, h, ar, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var i, C, dh, gs, gt, gu, di, gv, gw, gx, dj, gy, gz, gA, dk, gB int32
	var gC, gD, dl, gE, gF, gG, dm, gH, gI, gJ, aa, gK, gL, gM, gN, s int32
	var gO, dn, do, dp, dq, dr, ds, dt, gP, gQ, gR, du, dv, t, dw, dx int32
	var gS, gT, gU, ab, dy, gV, gW, gX, gY, v, gZ, ac, dz, dA, g0, g1 int32
	var g2, dB, dC, U, dD, dE, g3, g4, g5, dF, dG, ad, ae, dH, dI, D int32
	var e, f, g, dJ, dK, j, k, dL, dM, dN, aT, aU, dO, dP, g6, g7 int32
	var g8, aV, aW, dQ, dR, dS, dT, b, c, g9, dU, ha, hb, aX, dV, as int32
	var hc, dW, dX, hd, he, hf, hg, hh, hi, dY, aY int32
	var hj, hk int64
	_, _, _ = d8, gO, gZ
	dZ = m.G0
	d = dZ - 256
	m.G0 = d
	d0 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[167])))
	if aZ == 0 {
		goto V
	}
	if aZ != l0 {
		goto W
	}
	aY = 0
j:
	m.G0 = d + 256
	return aY
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0 + 1
X:
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[167]))) = l0
	af = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[168]))) = af
	at = 0
	if af != 0 {
		goto Y
	}
	b = at
	c = 1
a:
	g9 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[167])))
	if dU == 0 {
		goto Z
	}
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[168])))
	if b^1|base.B2i32(hb == 0) != 0 {
		as = dU
		goto aa
	}
	aX = m.G1
	Fn8751(m, aX+92025, c, aX+2773)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[167])))
	if dV == 0 {
		goto e
	}
	as = dV
aa:
	hc = m.G1
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[167]))) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
e:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[167])))
	if hi != 0 {
		goto ab
	}
	dY = -1
ac:
	aY = dY
	goto j
W:
	d1 = m.G1
	d2 = m.G6
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+124106)
	a = m.M
	aY = -1
	goto j
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
ad:
	a3 = m.G1
	a4 = m.Env.PyImport_AddModuleRef(m, a3+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[169]))) = a4
	if a4 == 0 {
		b = at
		c = 1
		goto a
	}
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[170]))) = a6
	if a6 == 0 {
		b = at
		c = 1
		goto a
	}
	a7 = 0
	au = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	d5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[169])))
	d6 = m.Env.PyObject_SetAttrString(m, d4, au+106005, d5)
	a = m.M
	if !(a7 <= d6) {
		b = a7
		c = 1
		goto a
	}
	d7 = m.G7
	av = *(*int32)(unsafe.Add(a, uint32(d7)))
	if av&-65536 == 51314688 {
		goto ae
	}
	a8 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(av) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(av)>>(uint(a8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw + 92030
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw + 61814
	a9 = d + 48
	d8 = m.Env.PyOS_snprintf(m, a9, int32(200), aw+92658, d+a8)
	a = m.M
	ba = 1
	ax = 0
	d9 = m.Env.PyErr_WarnEx(m, ax, a9, ba)
	a = m.M
	if d9 < ax {
		b = ax
		c = ba
		goto a
	}
ae:
	bb = 0
	ea = m.G1
	bc = m.Env.PyTuple_New(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[171]))) = bc
	if bc == 0 {
		b = bb
		c = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, be+125401, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[172]))) = bf
	if bf == 0 {
		b = bd
		c = 1
		goto a
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyUnicode_FromStringAndSize(m, bh+125401, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[173]))) = bi
	if bi == 0 {
		b = bg
		c = 1
		goto a
	}
	ay = 0
	l = m.Env.PyBytes_FromStringAndSize(m, ay, int32(898))
	a = m.M
	if l == ay {
		b = ay
		c = 1
		goto a
	}
	V = l + 16
	bj = 0
	bk = bj
	az = bj
af:
	eb = m.G1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+437760+az))))
	E = bk
	ag = ec | 65280
	w = az + 1
ag:
	if ag&1 == 0 {
		goto ah
	}
	ed = m.G1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+437760+w))))
	*(*uint8)(unsafe.Add(a, uint32(V+E))) = uint8(ee)
	bl = 1
	ai = E + bl
	aj = w + bl
ai:
	if 898 <= uint32(ai) {
		goto aj
	}
	if ag&512 == 0 {
		bk = ai
		az = aj
		goto af
	}
	E = ai
	ag = int32(uint32(ag) >> 1)
	w = aj
	goto ag
aj:
	if aj != 677 {
		goto ak
	}
	aE = 0
	ak = aE
	aF = aE
	aG = aE
al:
	ei = m.G1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ei+437488+ak))))
	bq = 0
	al = m.Env.PyUnicode_DecodeUTF8(m, V+aF, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	if al == bq {
		am = al
		goto k
	}
	if uint32(aG) < 14 {
		am = al
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(d)+48))
	am = ej
k:
	if am != 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	b = 0
	c = 1
	goto a
ah:
	bm = w + 2
	ef = m.G1
	bn = ef + 437760 + w
	bo = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	aA = bo & 255
	W = int32(*(*uint8)(unsafe.Add(a, uint32(bn+1))))
	if bo <= -1 {
		goto an
	}
	aB = bm
	ah = W
	aC = aA
m:
	aD = ah + 3
	if aD == 0 {
		goto ao
	}
	base.MemoryCopy(m, V+E, V+(E-(aC+ah))+-3, aD)
ao:
	ai = aD + E
	aj = aB
	goto ai
an:
	if !(base.I32_extend8_s(W) < 0) {
		aB = bm
		ah = W & 31
		aC = W<<2&384 + aA
		goto m
	}
	eg = m.G1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg+437760+w+2))))
	aB = w + 3
	ah = eh
	aC = W<<7&16256 + aA
	goto m
n:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = dS
	c = dT
	goto a
ak:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+90949)
	a = m.M
	aV = 1
	aW = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dQ {
		b = aW
		c = aV
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	if dR != 0 {
		b = aW
		c = aV
		goto a
	}
	dS = aW
	dT = aV
	goto n
ap:
	el = m.G1
	bv = V + bt
	bw = m.Env.PyBytes_FromStringAndSize(m, bv, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[174]))) = bw
	if bw == 0 {
		goto o
	}
	em = m.G1
	bx = m.Env.PyBytes_FromStringAndSize(m, bv+23, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[175]))) = bx
	if bx == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aH = 116
aq:
	an = 1
	ao = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en+978260+aH)))
	ep = m.Env.PyObject_Hash(m, eo)
	a = m.M
	if ep == -1 {
		b = ao
		c = an
		goto a
	}
	bA = aH + 4
	if bA != 388 {
		aH = bA
		goto aq
	}
	eq = m.G1
	bB = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[176]))) = bB
	if bB == 0 {
		b = ao
		c = an
		goto a
	}
	er = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[177]))) = bC
	if bC == 0 {
		b = ao
		c = an
		goto a
	}
	es = m.G1
	bD = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[178]))) = bD
	if bD == 0 {
		b = ao
		c = an
		goto a
	}
	et = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	bE = 1
	X = m.Env.PyTuple_Pack(m, bE, d)
	a = m.M
	if X == 0 {
		goto ar
	}
	bF = m.G1
	bG = Fn8740(m, 0, bF+814016, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[179]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		aI = bG
		goto as
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[179])))
	aI = ev
as:
	if aI != 0 {
		bJ = aI
		goto q
	}
ar:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto au
	}
	b = bE
	c = 1
	goto a
am:
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(ek+978260+ak+116))) = am
	bt = aF + bp
	bu = aG + 1
	if bu != 66 {
		ak = ak + 4
		aF = bt
		aG = bu
		goto al
	}
	goto ap
o:
	aT = 1
	aU = 0
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		b = aU
		c = aT
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP == 0 {
		dS = aU
		dT = aT
		goto n
	}
	b = aU
	c = aT
	goto a
q:
	bK = m.G1
	bL = 0
	bM = Fn8740(m, bJ, bK+814104, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[180]))) = bM
	if bM == bL {
		goto av
	}
	bN = m.G1
	bO = 0
	bP = Fn8740(m, bO, bN+814124, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[181]))) = bP
	if bP != 0 {
		goto aw
	}
av:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez != 0 {
		goto c
	}
aw:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA != 0 {
		goto c
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto c
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[182])))
	if eD == 0 {
		goto ax
	}
	aJ = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[167])))
	eF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[183])))
	eG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[184])))
	eH = m.Env.PyObject_SetAttr(m, eE, eF, eG)
	a = m.M
	if eH < 0 {
		goto c
	}
ax:
	aK = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aK == 0 {
		goto c
	}
	eI = m.G1
	eJ = m.Env.PyDict_GetItemString(m, aK, eI+92030)
	a = m.M
	if eJ != 0 {
		goto ay
	}
	bQ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[167])))
	eL = m.Env.PyDict_SetItemString(m, aK, bQ+92030, eK)
	a = m.M
	if eL < 0 {
		goto c
	}
ay:
	r = m.G1
	aL = m.G9
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185]))) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186]))) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187]))) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188]))) = r + 978624
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189]))) = r + 978576
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190]))) = r + 978564
	eM = Fn8741(m)
	a = m.M
	if eM < 0 {
		goto c
	}
	eN = Fn8742(m)
	a = m.M
	if eN < 0 {
		goto c
	}
	eO = Fn8743(m)
	a = m.M
	if eO < 0 {
		goto c
	}
	eP = Fn8744(m)
	a = m.M
	if eP < 0 {
		goto c
	}
	F = 1
	aM = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[168])))
	eR = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[191])))
	eS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[192])))
	eT = m.Env.PyDict_SetItem(m, eQ, eR, eS)
	a = m.M
	if 0 <= eT {
		goto az
	}
	b = F
	c = 3
	goto a
au:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[179])))
	bJ = ey
	goto q
c:
	dN = 1
	b = dN
	c = dN
	goto a
az:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[193])))
	ap = 0
	G = Fn8745(m, eV, ap, ap, ap, ap)
	a = m.M
	if G == 0 {
		b = F
		c = 8
		goto a
	}
	bR = 0
	bS = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[168])))
	eX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[193])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, G)
	a = m.M
	if bR <= eY {
		goto aA
	}
	e = G
	f = 8
	g = bR
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if g == 0 {
		b = F
		c = f
		goto a
	}
	j = f
	k = g
d:
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dL {
		b = F
		c = j
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	if dM != 0 {
		b = F
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = F
	c = j
	goto a
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	bV = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eZ
	aN = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[195])))
	x = Fn8745(m, e0, d+48, 1, aN, aN)
	a = m.M
	if x == 0 {
		b = 1
		c = 9
		goto a
	}
	bW = 9
	e1 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[194])))
	H = Fn8746(m, x, bX)
	a = m.M
	if H == 0 {
		e = x
		f = bW
		g = aN
		goto b
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[168])))
	e4 = m.Env.PyDict_SetItem(m, e3, bX, H)
	a = m.M
	if !(0 <= e4) {
		e = x
		f = bW
		g = H
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aO = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e6
	aP = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[198])))
	n = Fn8745(m, e7, d+48, 2, aP, aP)
	a = m.M
	if n == 0 {
		b = 1
		c = 10
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[197])))
	aq = 10
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[196])))
	I = Fn8746(m, n, b4)
	a = m.M
	if I == 0 {
		e = n
		f = aq
		g = aP
		goto b
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[168])))
	fa = m.Env.PyDict_SetItem(m, e9, b4, I)
	a = m.M
	if !(0 <= fa) {
		e = n
		f = aq
		g = I
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	J = Fn8746(m, n, b3)
	a = m.M
	if J == 0 {
		e = n
		f = aq
		g = 0
		goto b
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[168])))
	fd = m.Env.PyDict_SetItem(m, fc, b3, J)
	a = m.M
	if fd < 0 {
		e = n
		f = aq
		g = J
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	cb = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fe
	aQ = 0
	ff = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[200])))
	y = Fn8745(m, ff, d+48, 1, aQ, aQ)
	a = m.M
	if y == 0 {
		b = 1
		c = 11
		goto a
	}
	cc = 11
	fg = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[199])))
	K = Fn8746(m, y, cd)
	a = m.M
	if K == 0 {
		e = y
		f = cc
		g = aQ
		goto b
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[168])))
	fj = m.Env.PyDict_SetItem(m, fi, cd, K)
	a = m.M
	if !(0 <= fj) {
		e = y
		f = cc
		g = K
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aR = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[202])))
	ci = 1
	fm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[203])))
	z = Fn8745(m, fl, d+48, ci, fm, ci)
	a = m.M
	if z == 0 {
		b = 1
		c = 13
		goto a
	}
	cj = 13
	fn = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[201])))
	L = Fn8746(m, z, ck)
	a = m.M
	if L == 0 {
		e = z
		f = cj
		g = 0
		goto b
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[168])))
	fq = m.Env.PyDict_SetItem(m, fp, ck, L)
	a = m.M
	if fq < 0 {
		e = z
		f = cj
		g = L
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto B
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[196])))
	o = Fn8747(m, fs)
	a = m.M
	if o == 0 {
		b = 1
		c = 15
		goto a
	}
	ft = m.G31
	if o == ft {
		goto C
	}
	fu = m.G30
	if o == fu {
		goto C
	}
	fv = m.G5
	if o != fv {
		goto aB
	}
C:
	fw = m.G31
	cr = base.B2i32(o == fw)
aC:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto D
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if cr == 0 {
		goto h
	}
	aS = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[205])))
	cu = 1
	fz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[206])))
	A = Fn8745(m, fy, d+48, cu, fz, cu)
	a = m.M
	if A != 0 {
		goto aD
	}
	b = 1
	c = 16
	goto a
aB:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cp <= cq {
		cr = cq
		goto aC
	}
	e = o
	f = 15
	g = cp
	goto b
h:
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[193])))
	u = Fn8747(m, fF)
	a = m.M
	if u != 0 {
		goto aE
	}
	b = 1
	c = 18
	goto a
aD:
	cv = 16
	fA = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[204])))
	N = Fn8746(m, A, cw)
	a = m.M
	if N == 0 {
		e = A
		f = cv
		g = 0
		goto b
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[168])))
	fD = m.Env.PyDict_SetItem(m, fC, cw, N)
	a = m.M
	if fD < 0 {
		e = A
		f = cv
		g = N
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto h
aE:
	fG = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[207])))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cC == 0 {
		goto aF
	}
	fI = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, u, cB)
	a = m.M
	B = fI
aG:
	if B != 0 {
		goto aH
	}
	e = u
	f = 18
	g = 0
	goto b
aF:
	fJ = m.Env.PyObject_GetAttr(m, u, cB)
	a = m.M
	B = fJ
	goto aG
aH:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[208])))
	fM = m.Env.PyObject_RichCompare(m, B, fL, int32(5))
	a = m.M
	cF = Fn8748(m, fM)
	a = m.M
	if !(0 <= cF) {
		j = 18
		k = B
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if cF == 0 {
		goto aI
	}
	cI = m.G1
	hj = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hj
	fN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[198])))
	cJ = 0
	p = Fn8745(m, fN, d+48, 2, cJ, cJ)
	a = m.M
	if p != 0 {
		goto aJ
	}
	b = 1
	c = 19
	goto a
g:
	c5 = 23
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[197])))
	Y = Fn8747(m, f2)
	a = m.M
	if Y == 0 {
		D = c5
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f4
	S = Fn8749(m, Y, d+52, -2147483647)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c6 {
		goto H
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7
	if c7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	if S == 0 {
		D = c5
		goto f
	}
	c8 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[168])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[210])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, S)
	a = m.M
	if 0 <= f7 {
		goto aK
	}
	j = 23
	k = S
	goto d
I:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto g
aI:
	cT = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hk
	fU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[211])))
	cU = 0
	q = Fn8745(m, fU, d+48, 2, cU, cU)
	a = m.M
	if q != 0 {
		goto aL
	}
	b = 1
	c = 21
	goto a
aJ:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[212])))
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[209])))
	O = Fn8746(m, p, cM)
	a = m.M
	if O == 0 {
		j = 19
		k = p
		goto d
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[168])))
	fQ = m.Env.PyDict_SetItem(m, fP, cM, O)
	a = m.M
	if !(0 <= fQ) {
		e = O
		f = 19
		g = p
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	P = Fn8746(m, p, cL)
	a = m.M
	if P == 0 {
		j = 19
		k = p
		goto d
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[168])))
	fT = m.Env.PyDict_SetItem(m, fS, cL, P)
	a = m.M
	if !(0 <= fT) {
		e = P
		f = 19
		g = p
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		goto K
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS == 0 {
		c4 = p
		goto I
	}
	goto g
aL:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[212])))
	cX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[209])))
	Q = Fn8746(m, q, cX)
	a = m.M
	if Q == 0 {
		j = 21
		k = q
		goto d
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[168])))
	fX = m.Env.PyDict_SetItem(m, fW, cX, Q)
	a = m.M
	if !(0 <= fX) {
		e = Q
		f = 21
		g = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	R = Fn8746(m, q, cW)
	a = m.M
	if R == 0 {
		j = 21
		k = q
		goto d
	}
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[168])))
	f0 = m.Env.PyDict_SetItem(m, fZ, cW, R)
	a = m.M
	if !(0 <= f0) {
		e = R
		f = 21
		g = q
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto g
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto g
	}
	c4 = q
	goto I
f:
	b = 1
	c = D
	goto a
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
N:
	db = 24
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[209])))
	Z = Fn8747(m, f9)
	a = m.M
	if Z == 0 {
		D = db
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gb
	T = Fn8749(m, Z, d+52, -2147483647)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if T == 0 {
		D = db
		goto f
	}
	de = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[168])))
	gd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[213])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, T)
	a = m.M
	if !(0 <= ge) {
		j = 24
		k = T
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b = 1
		c = 27
		goto a
	}
	ar = 27
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[214])))
	gh = m.G30
	gi = m.Env.PyDict_SetItem(m, h, gg, gh)
	a = m.M
	if gi < 0 {
		j = ar
		k = h
		goto d
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[215])))
	gl = m.G5
	gm = m.Env.PyDict_SetItem(m, h, gk, gl)
	a = m.M
	if gm < 0 {
		j = ar
		k = h
		goto d
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[216])))
	gq = m.G5
	gr = m.Env.PyDict_SetItem(m, h, gp, gq)
	a = m.M
	if gr < 0 {
		j = ar
		k = h
		goto d
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		j = ar
		k = h
		goto d
	}
	C = 27
	dh = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[217])))
	gt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[218])))
	gu = m.Env.PyDict_SetItem(m, i, gs, gt)
	a = m.M
	if gu < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	di = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[214])))
	gw = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[219])))
	gx = m.Env.PyDict_SetItem(m, i, gv, gw)
	a = m.M
	if gx < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dj = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[215])))
	gz = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[220])))
	gA = m.Env.PyDict_SetItem(m, i, gy, gz)
	a = m.M
	if gA < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dk = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[216])))
	gC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[221])))
	gD = m.Env.PyDict_SetItem(m, i, gB, gC)
	a = m.M
	if gD < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dl = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[222])))
	gF = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[223])))
	gG = m.Env.PyDict_SetItem(m, i, gE, gF)
	a = m.M
	if gG < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dm = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[224])))
	gI = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[210])))
	gJ = m.Env.PyDict_SetItem(m, i, gH, gI)
	a = m.M
	if gJ < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	aa = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[225])))
	gL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[226])))
	gM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[168])))
	gN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[227])))
	s = Fn8750(m, aa+813984, 8, gK, gL, gM, gN)
	a = m.M
	if s == 0 {
		e = i
		f = C
		g = h
		goto b
	}
	gO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = h
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dn + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = i
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = do + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto Q
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto R
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	dt = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[168])))
	gQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[225])))
	gR = m.Env.PyDict_SetItem(m, gP, gQ, s)
	a = m.M
	if 0 <= gR {
		goto aO
	}
	ad = 27
	ae = s
S:
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		D = ad
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		D = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	D = ad
	goto f
aO:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		b = 1
		c = 70
		goto a
	}
	dw = 70
	dx = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[224])))
	gT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[204])))
	gU = m.Env.PyDict_SetItem(m, t, gS, gT)
	a = m.M
	if gU < 0 {
		ad = dw
		ae = t
		goto S
	}
	ab = m.G1
	dy = 0
	gV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[228])))
	gW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[226])))
	gX = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[168])))
	gY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[229])))
	v = Fn8750(m, ab+814000, dy, gV, gW, gX, gY)
	a = m.M
	if v == dy {
		ad = dw
		ae = t
		goto S
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
	if ac == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	dz = 0
	dA = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[168])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[228])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, v)
	a = m.M
	if !(dz <= g2) {
		e = v
		f = 70
		g = dz
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		goto c
	}
	dD = 0
	dE = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[168])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[230])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, U)
	a = m.M
	if !(dD <= g5) {
		e = U
		f = 1
		g = dD
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
Z:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto e
	}
	he = m.G1
	hf = m.G3
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+92025)
	a = m.M
	goto e
ab:
	dY = 0
	goto ac
}
func Fn9703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, cC, c, d, cD, cE, aH, cF, cG, cH, r, cI, cJ, cK, cL, aI int32
	var aJ, aK, aa, cM, cN, H, cO, cP, s, ab, aL, aM, t, cQ, cR, cS int32
	var cT, aN, aO, ac, cU, cV, I, cW, cX, u, ad, aP, aQ, cY, v, aR int32
	var aS, cZ, c0, c1, c2, aT, ae, af, c3, c4, J, c5, c6, w, ag, aU int32
	var aV, x, c7, c8, c9, da, aW, aX, ah, db, dc, K, dd, de, y, ai int32
	var aY, aZ, df, dg, aj, dh, di, L, dj, dk, z, ak, a0, a1, dl, dm int32
	var al, dn, do, N, dp, dq, A, am, a2, a3, k, an, a4, dr, a5, ds int32
	var a6, a7, a8, ao, a9, dt, j, du, dv, ap, aq, ba, bb, bc, bd, l int32
	var B, be, bf, ar, bg, bh, bi, bj, bk, dw, bl, dx, dy, dz, bm, as int32
	var dA, bn, dB, dC, f, dD, dE, dF, dG, bo, bp, bq, br, dH, bs, dI int32
	var O, dJ, dK, dL, bt, n, dM, dN, bu, P, Q, bv, bw, bx, by, at int32
	var bz, bA, o, bB, dO, dP, dQ, dR, R, bC, bD, bE, bF, dS, bG, au int32
	var dT, bH, dU, dV, g, av, dW, C, dX, dY, aw, ax, bI, bJ, bK, bL int32
	var p, D, bM, bN, dZ, d0, d1, d2, d3, E, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, d4, S, bX, bY, ay, d5, bZ, az, d6, b0, d7, d8, e int32
	var T, d9, ea, eb, ec, b1, b2, b3, b4, ed, ee, b5, ef, aA, eg, F int32
	var b6, b7, eh, ei, ej, b8, b9, ca, h, ek, cb, el, cc, em, en, i int32
	var U, cd, eo, ep, aB, aC, ce, cf, cg, ch, G, q, ci, cj, eq, er int32
	var es, et, ck, V, cl, cm, cn, co, cp, cq, W, aD, cr, eu, cs, aE int32
	var ct, ev, cu, X, cv, cw, aF, cx, Y, Z, cy, cz, b, ew, cA, ex int32
	var cB int32
	var ey float64
	var ez, eA int64
	aG = 0
	cC = m.G0
	c = cC - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cD {
	case 0:
		goto K
	case 1:
		goto L
	default:
		cB = aG
	}
M:
	m.G0 = c + 48
	return cB
j:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cB = ex
	goto M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto j
a:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ew == 0 {
		goto b
	}
	cA = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, cA+93568, b, cA+967)
	a = m.M
	goto b
k:
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cy {
		b = Z
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cz
	if cz != 0 {
		b = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = Z
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ay
	d5 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[232])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if b0 == 0 {
		goto N
	}
	d7 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, az, bZ)
	a = m.M
	e = d7
O:
	T = 1825
	if e == 0 {
		b = T
		goto a
	}
	d9 = m.G31
	if e == d9 {
		goto l
	}
	ea = m.G30
	if e == ea {
		goto l
	}
	eb = m.G5
	if e != eb {
		goto P
	}
l:
	ec = m.G31
	b2 = base.B2i32(e == ec)
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if b2 == 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ee = m.G5
	if ed == ee {
		goto c
	}
	b5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[234])))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[235])))
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aA, eg)
	a = m.M
	if F == 0 {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		h = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b6 + 1
	h = F
n:
	ek = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[236])))
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cc == 0 {
		goto S
	}
	em = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	i = em
T:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto U
	}
	if 1073741823 < U {
		goto o
	}
	cd = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ep = m.G43
	if eo == ep {
		goto V
	}
	G = i
	q = 0
	ci = c | 4
	cj = -2147483645
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = er
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = et
	ck = 0
	V = Fn9203(m, G, ci, cj, ck)
	a = m.M
	if q == ck {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if V != 0 {
		goto X
	}
	b = 1826
	goto a
q:
	if aK == 0 {
		goto Y
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cN
	H = 1802
	cO = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	s = Fn9203(m, cP, c+4, -2147483647, aa)
	a = m.M
	if s == aa {
		b = H
		goto a
	}
	ab = 0
	Fn9242(m, s, ab, ab, ab)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		b = H
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = H
	goto a
L:
	if l2 != 0 {
		goto Z
	}
	b = 1822
	goto a
K:
	cE = m.G5
	if l2 == cE {
		goto aa
	}
	aH = 1795
	if l2 == 0 {
		b = aH
		goto a
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+79133)
	a = m.M
	b = aH
	goto a
aa:
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cI = m.G31
	if r == cI {
		goto r
	}
	cJ = m.G30
	if r == cJ {
		goto r
	}
	cK = m.G5
	if r != cK {
		goto ab
	}
r:
	cL = m.G31
	aK = base.B2i32(r == cL)
	goto q
ab:
	aI = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= aI {
		aK = aI
		goto q
	}
	b = 1801
	goto a
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aJ {
		ay = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + 1
	ay = l2
	goto e
Y:
	t = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cQ = m.G31
	if t == cQ {
		goto s
	}
	cR = m.G30
	if t == cR {
		goto s
	}
	cS = m.G5
	if t != cS {
		goto ac
	}
s:
	cT = m.G31
	aO = base.B2i32(t == cT)
ad:
	if aO == 0 {
		goto ae
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cV
	I = 1804
	cW = m.G25
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	u = Fn9203(m, cX, c+4, -2147483647, ac)
	a = m.M
	if u == ac {
		b = I
		goto a
	}
	ad = 0
	Fn9242(m, u, ad, ad, ad)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		b = I
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = I
	goto a
ac:
	aN = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto ad
	}
	b = 1803
	goto a
ae:
	cY = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[231])))
	if v == aR {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = m.G36
	if aS != cZ {
		goto af
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = (c0 ^ -1) & 1
u:
	if ae == 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c4
	J = 1806
	c5 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	w = Fn9203(m, c6, c+4, -2147483647, af)
	a = m.M
	if w == af {
		b = J
		goto a
	}
	ag = 0
	Fn9242(m, w, ag, ag, ag)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		b = J
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b = J
	goto a
t:
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c7 = m.G31
	if x == c7 {
		goto v
	}
	c8 = m.G30
	if x == c8 {
		goto v
	}
	c9 = m.G5
	if x != c9 {
		goto ag
	}
v:
	da = m.G31
	aX = base.B2i32(x == da)
ah:
	if aX == 0 {
		goto ai
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dc
	K = 1808
	dd = m.G25
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	y = Fn9203(m, de, c+4, -2147483647, ah)
	a = m.M
	if y == ah {
		b = K
		goto a
	}
	ai = 0
	Fn9242(m, y, ai, ai, ai)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		b = K
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		b = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b = K
	goto a
af:
	c1 = m.G35
	if aS == c1 {
		ey = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ae = base.F64_ne(ey, float64(0))
		goto u
	}
	c2 = m.Env.PyObject_RichCompare(m, v, aR, int32(3))
	a = m.M
	aT = Fn9505(m, c2)
	a = m.M
	if 0 <= aT {
		ae = aT
		goto u
	}
	b = 1805
	goto a
ag:
	aW = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= aW {
		aX = aW
		goto ah
	}
	b = 1807
	goto a
ai:
	df = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dg = m.G5
	if df == dg {
		goto aj
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	L = 1810
	dj = m.G25
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	z = Fn9203(m, dk, c+4, -2147483647, aj)
	a = m.M
	if z == aj {
		b = L
		goto a
	}
	ak = 0
	Fn9242(m, z, ak, ak, ak)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		b = L
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	b = L
	goto a
aj:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dm = m.G5
	if dl == dm {
		goto ak
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do
	N = 1812
	dp = m.G25
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	A = Fn9203(m, dq, c+4, -2147483647, al)
	a = m.M
	if A == al {
		b = N
		goto a
	}
	am = 0
	Fn9242(m, A, am, am, am)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		b = N
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = N
	goto a
ak:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		b = 1814
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		a5 = an
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
	dr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = dr
al:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a5
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = m.Env.PyNumber_Add(m, k, ds)
	a = m.M
	if a6 == 0 {
		Y = k
		Z = 1814
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		j = ao
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j = dt
am:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G43
	if du == dv {
		goto an
	}
	l = 0
	B = j
	be = c + 4
	bf = -2147483648
ao:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	bg = Fn9203(m, B, be, bf, ar)
	a = m.M
	if l == ar {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if bg != 0 {
		goto ap
	}
	b = 1815
	goto a
an:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba + 1
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	l = aq
	B = ap
	be = c
	bf = 1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bg
	dw = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bl {
		goto as
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bl + 1
as:
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
	dz = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[232])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bn == 0 {
		goto at
	}
	dB = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, as, bm)
	a = m.M
	f = dB
au:
	if f != 0 {
		goto av
	}
	b = 1817
	goto a
at:
	dC = m.Env.PyObject_GetAttr(m, as, bm)
	a = m.M
	f = dC
	goto au
av:
	dD = m.G31
	if f == dD {
		goto z
	}
	dE = m.G30
	if f == dE {
		goto z
	}
	dF = m.G5
	if f != dF {
		goto aw
	}
z:
	dG = m.G31
	bp = base.B2i32(f == dG)
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if bp == 0 {
		goto d
	}
	dH = m.G1
	bs = 1820
	dI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = m.Env.PyObject_Repr(m, dI)
	a = m.M
	if O == 0 {
		b = bs
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[244])))
	dK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dL = m.G17
	if dK == dL {
		n = O
		goto ay
	}
	bt = Fn9546(m, O, dJ)
	a = m.M
	if bt == 0 {
		b = bs
		goto a
	}
	n = bt
ay:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[245])))
	bu = m.Env.PyUnicode_Concat(m, dN, n)
	a = m.M
	if bu != 0 {
		goto az
	}
	P = n
	Q = 1820
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		b = Q
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = Q
	goto a
d:
	dS = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[233])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bH == 0 {
		goto aB
	}
	dU = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, au, bG)
	a = m.M
	g = dU
aC:
	av = 1822
	if g == 0 {
		b = av
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = m.Env.PyDict_Copy(m, dW)
	a = m.M
	if C != 0 {
		goto aD
	}
	Y = g
	Z = 1824
	goto k
az:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bu
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bB + 1
aE:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dO
	ez = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	R = m.Env.PyObject_VectorcallMethod(m, dR, c, int32(-2147483643), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if R != 0 {
		goto aF
	}
	b = 1821
	goto a
aw:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bo {
		bp = bo
		goto ax
	}
	P = f
	Q = 1817
	goto aA
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
aB:
	dV = m.Env.PyObject_GetAttr(m, au, bG)
	a = m.M
	g = dV
	goto aC
aD:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = m.G43
	if dX == dY {
		goto aG
	}
	p = 0
	D = g
	bM = c | 4
	bN = -2147483641
aH:
	dZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dZ
	eA = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eA
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d3
	E = m.Env.PyObject_VectorcallDict(m, D, bM, bN, C)
	a = m.M
	if p == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto E
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if E == 0 {
		b = av
		goto a
	}
	bU = Fn9534(m, l0, E, c+44)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto G
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if bU == 1 {
		goto aI
	}
	if bU != 0 {
		b = av
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ay = d4
	goto e
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	p = ax
	D = aw
	bM = c
	bN = 8
	goto aH
aI:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
N:
	d8 = m.Env.PyObject_GetAttr(m, az, bZ)
	a = m.M
	e = d8
	goto O
U:
	aF = 1826
	if 1073741823 < U {
		b = aF
		goto a
	}
	cx = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		b = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aF
	goto a
c:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W != 0 {
		goto aL
	}
	b = 1827
	goto a
aM:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		b = T
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		b = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = T
	goto a
P:
	b1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if b1 < 0 {
		goto aM
	}
	b2 = b1
	goto Q
R:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto I
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, b7, ei)
	a = m.M
	if ej != 0 {
		goto aN
	}
	b = 1826
	goto a
I:
	b8 = Fn9213(m, aA)
	a = m.M
	if b8 != 0 {
		h = b8
		goto n
	}
	b = 1826
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
S:
	en = m.Env.PyObject_GetAttr(m, h, cb)
	a = m.M
	i = en
	goto T
V:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cf + 1
aP:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	G = aB
	q = aC
	ci = c
	cj = 4
	goto W
X:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
aL:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cr {
		cs = aD
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cr + 1
	eu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cs = eu
aQ:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cs
	aE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ct {
		cu = aE
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ct + 1
	ev = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cu = ev
aR:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cu
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	if X == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cw
	if cw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto b
}
func Fn11239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f3
	hP = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[249])))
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
	f5 = Fn11199(m, l3, l1+l2<<2, b+128, b+112, co, bz, f4+42147)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt + 42147
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt + 30796
	hM = m.G10
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, bt+124823, b+80)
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
	Fn11032(m, f0+42101, 281, f0+933)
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
	Fn11032(m, fF+42101, cg, fF+933)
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
	gl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[250])))
	bL = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[251])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[252])))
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
	Fn11032(m, fm+42101, bo, fm+933)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 42147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30796
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, aX+124823, b)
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
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[253])))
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
	cJ = Fn11053(m, bL)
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
	x = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[254])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[255])))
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
	Fn11032(m, fd+42101, fa, fd+933)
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[256])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[257])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[255])))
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
	gM = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[250])))
	bS = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[258])))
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
	do = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[259])))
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
	hH = Fn11214(m)
	a = m.M
	if hH != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	eY = m.G1
	if u != 0 {
		goto bx
	}
	eZ = 30796
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY + eZ
	hI = m.G25
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, eY+60307, b+64)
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
	dE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[251])))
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
	dn = Fn11053(m, bS)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[260])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[261])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[255])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[250])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[258])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[259])))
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
	L = Fn11240(m, i, C)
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
	hj = m.Env.PyErr_Format(m, hi, hg+124907, b+32)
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
	dR = 30796
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ + dR
	hk = m.G25
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, dQ+60307, b+48)
	a = m.M
	b1 = dP
	b2 = bW
	goto C
bY:
	dR = 125401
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
	hp = Fn11213(m, ho, 2)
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
	ed = Fn11053(m, b0)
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
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[262])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[263])))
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
	eZ = 125401
	goto by
}
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eN, b, bi, eO, aA, bj, aQ, bk, aR, bl, eP, eQ, aS, bm, aT, bn int32
	var aB, eR, eS, eT, eU, eV, bo, aU, aV, bp, eW, bq, br, aW, W, X int32
	var eX, eY, eZ, e0, bs, e1, bt, u, c, e2, bu, e3, e4, p, d, e5 int32
	var e6, e7, e8, bv, bw, bx, by, bz, aX, e9, fa, bA, fb, fc, aj, aC int32
	var bB, bC, bD, bE, fd, bF, fe, bG, ff, fg, Y, bH, bI, fh, aY, fi int32
	var fj, bJ, fk, fl, ak, aD, bK, bL, aZ, bM, fm, fn, fo, fp, bN, bO int32
	var bP, bQ, bR, bS, fq, bT, fr, bU, fs, ft, q, fu, fv, fw, fx, bV int32
	var bW, bX, bY, bZ, fy, b0, fz, b1, fA, fB, x, b2, fC, a0, fD, al int32
	var b3, b4, fE, fF, fG, b5, y, fH, b6, fI, b7, fJ, fK, J, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, fL, a1, fM, am, cj, ck, fN int32
	var fO, fP, cl, z, fQ, cm, fR, cn, fS, fT, A, a2, co, cp, fU, fV int32
	var a3, a4, cq, cr, cs, ct, Z, an, cu, cv, fW, fX, aE, cw, cx, cy int32
	var cz, cA, cB, fY, cC, fZ, cD, f0, f1, l, cE, f2, f3, aa, a5, cF int32
	var cG, cH, f4, f5, f6, f7, f8, f9, ga, gb, cI, gc, gd, cJ, cK, aF int32
	var ge, cL, cM, cN, gf, k, cO, a6, i, v, gg, gh, cP, gi, a7, cQ int32
	var a8, cR, a9, cS, ba, cT, cU, gj, gk, gl, cV, cW, gm, cX, gn, cY int32
	var gp, gq, r, gr, gs, gt, gu, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var gv, gw, aG, c8, c9, da, db, gx, dc, gy, dd, gz, gA, s, gB, gC int32
	var gD, gE, de, df, dg, dh, di, gF, dj, gG, dk, gH, gI, K, dl, dm int32
	var gJ, dn, gK, do, gL, gM, ab, gN, gO, aH, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, gP, gQ, aI, dz, dA, dB, dC, dD, dE, dF, j, ao int32
	var dG, dH, gR, gS, gT, gU, dI, dJ, gV, dK, gW, dL, gX, gY, n, w int32
	var gZ, g0, dM, aJ, dN, g1, dO, g2, g3, g4, bb, aK, dP, dQ, dR, dS int32
	var dT, dU, g5, dV, g6, dW, g7, g8, E, dX, dY, ac, L, dZ, d0, d1 int32
	var d2, g9, d3, ha, d4, hb, hc, d5, d6, d7, d8, d9, ad, ea, F, eb int32
	var ec, hd, ed, he, ee, hf, hg, ef, eg, eh, ei, ej, ek, el, bc, bd int32
	var be, em, en, eo, ep, eq, N, ae, af, ag, ah, ai, er, es, O, P int32
	var Q, R, S, et, eu, ap, aq, ar, as, at, au, av, aw, ev, ew, T int32
	var U, V, B, C, D, ex, ey, bf, bg, bh, e, f, g, h, ez, G int32
	var H, I, eA, eB, o, t, aL, eC, eD, aM, eE, eF, ax, aN, hh, hi int32
	var hj, aO, eG, eH, aP, eI, eJ, eK, ay, az int32
	var hk, hl, hm, eL, eM int64
	var hn float64
	_, _ = eT, hj
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bi = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	hk = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hk
	if l3 == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto i
	}
	if aA == 0 {
		goto B
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto C
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 28963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + 30796
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, aB+124823, b)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eI {
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eJ
	if eJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	eK = m.G1
	Fn11032(m, eK+28724, 1189, eK+933)
	a = m.M
	ay = b
	az = 0
k:
	m.G0 = ay + 80
	return az
i:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto j
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto j
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 28963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30796
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aN+124823, b+32)
	a = m.M
	goto i
ay:
	ax = W + 2
	goto e
az:
	ax = W + 3
	goto e
l:
	e1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[266])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bu == 0 {
		goto aA
	}
	e3 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	p = e3
aB:
	d = 0
	if p != 0 {
		goto aC
	}
	e = b
	f = 0
	g = d
	h = 1190
a:
	ez = m.G1
	Fn11032(m, ez+28724, h, ez+933)
	a = m.M
	G = e
	H = f
	I = g
m:
	if H == 0 {
		o = G
		t = I
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		o = G
		t = I
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		o = G
		t = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = G
	t = I
b:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if aL == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if aM == 0 {
		ay = o
		az = t
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		ay = o
		az = t
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		ay = o
		az = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ay = o
	az = t
	goto k
D:
	bo = (2 - l2) & 3
	if bo == 0 {
		aW = l2
		goto aD
	}
	aU = l2
	aV = b + 56 + l2<<2
	bp = bo
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eW == 0 {
		ax = aU
		goto e
	}
	bq = aU + 1
	br = bp + -1
	if br != 0 {
		aU = bq
		aV = aV + 4
		bp = br
		goto aE
	}
	aW = bq
aD:
	if uint32(l2+1) < 3 {
		goto l
	}
	W = aW
	X = b + 56 + aW<<2
aF:
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if eX == 0 {
		ax = W
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if eY != 0 {
		goto aG
	}
	ax = W + 1
	goto e
av:
	eU = m.G1
	eV = Fn11199(m, l3, bj, b+64, b+56, l2, aA, eU+28963)
	a = m.M
	if eV < 0 {
		goto i
	}
	goto D
B:
	if l2 != 2 {
		goto ax
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto l
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	eP = m.G1
	eQ = Fn11199(m, l3, bj, b+64, b+56, l2, aA, eP+28963)
	a = m.M
	if eQ < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto D
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	goto C
aG:
	eZ = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if eZ == 0 {
		goto ay
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if e0 == 0 {
		goto az
	}
	bs = W + 4
	if bs != 2 {
		W = bs
		X = X + 16
		goto aF
	}
	goto l
aA:
	e4 = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	p = e4
	goto aB
aC:
	e5 = m.G31
	if p == e5 {
		goto E
	}
	e6 = m.G30
	if p == e6 {
		goto E
	}
	e7 = m.G5
	if p != e7 {
		goto aL
	}
E:
	e8 = m.G31
	bx = base.B2i32(p == e8)
aM:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto F
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if bx == 0 {
		goto aN
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa
	bA = 1191
	fb = m.G6
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aj = Fn11037(m, fc, b+68, -2147483647)
	a = m.M
	if aj == aX {
		e = b
		f = aX
		g = d
		h = bA
		goto a
	}
	aC = 0
	Fn11082(m, aj, aC, aC, aC)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		e = b
		f = aC
		g = d
		h = bA
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bC
	bD = 0
	bE = 1191
	if bC != 0 {
		e = b
		f = bD
		g = d
		h = bE
		goto a
	}
	bf = aj
	bg = bD
	bh = bE
G:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = b
	f = bg
	g = d
	h = bh
	goto a
c:
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ex {
		e = b
		f = C
		g = d
		h = D
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ey
	if ey != 0 {
		e = b
		f = C
		g = d
		h = D
		goto a
	}
	bf = B
	bg = C
	bh = D
	goto G
d:
	if T == 0 {
		e = b
		f = U
		g = d
		h = V
		goto a
	}
	B = T
	C = U
	D = V
	goto c
v:
	ev = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ev {
		T = au
		U = av
		V = aw
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ew
	if ew != 0 {
		T = au
		U = av
		V = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	T = au
	U = av
	V = aw
	goto d
n:
	if ap == 0 {
		T = aq
		U = ar
		V = as
		goto d
	}
	at = ap
	au = aq
	av = ar
	aw = as
	goto v
f:
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < et {
		ap = O
		aq = P
		ar = Q
		as = R
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eu
	if eu != 0 {
		ap = O
		aq = P
		ar = Q
		as = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ap = O
	aq = P
	ar = Q
	as = R
	goto n
g:
	er = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if ai == 0 {
		ap = ae
		aq = af
		ar = ag
		as = ah
		goto n
	}
	O = ae
	P = af
	Q = ag
	R = ah
	S = ai
	goto f
I:
	eq = 0
	N = em
	ae = eq
	af = eq
	ag = en
	ah = eo
	ai = ep
	goto g
w:
	em = bc
	en = bd
	eo = be
	ep = 0
	goto I
aL:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aM
	}
	bc = p
	bd = bv
	be = 1190
	goto w
aN:
	fd = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[268])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if bG == 0 {
		goto aO
	}
	ff = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	Y = ff
aP:
	if Y != 0 {
		goto aQ
	}
	e = b
	f = 0
	g = d
	h = 1192
	goto a
aO:
	fg = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	Y = fg
	goto aP
aQ:
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	fh = m.G5
	if Y == fh {
		goto aR
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	bJ = 1193
	fk = m.G6
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	ak = Fn11037(m, fl, b+68, -2147483647)
	a = m.M
	if ak == aY {
		e = b
		f = aY
		g = d
		h = bJ
		goto a
	}
	aD = 0
	Fn11082(m, ak, aD, aD, aD)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		e = b
		f = aD
		g = d
		h = bJ
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	aZ = 0
	bM = 1193
	if bL == aZ {
		bf = ak
		bg = aZ
		bh = bM
		goto G
	}
	e = b
	f = aZ
	g = d
	h = bM
	goto a
aR:
	fm = m.G31
	if u == fm {
		goto K
	}
	fn = m.G30
	if u == fn {
		goto K
	}
	fo = m.G5
	if u != fo {
		goto aS
	}
K:
	fp = m.G31
	bP = base.B2i32(u == fp)
aT:
	if bP != 0 {
		goto aU
	}
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		o = b
		t = bQ
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	o = b
	t = bS
	goto b
aS:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bN <= bO {
		bP = bO
		goto aT
	}
	e = b
	f = bN
	g = d
	h = 1194
	goto a
aU:
	fq = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[270])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bU == 0 {
		goto aV
	}
	fs = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	q = fs
aW:
	if q != 0 {
		goto aX
	}
	e = b
	f = 0
	g = d
	h = 1197
	goto a
aV:
	ft = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	q = ft
	goto aW
aX:
	fu = m.G31
	if q == fu {
		goto L
	}
	fv = m.G30
	if q == fv {
		goto L
	}
	fw = m.G5
	if q != fw {
		goto aY
	}
L:
	fx = m.G31
	bX = base.B2i32(q == fx)
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if bX == 0 {
		goto a0
	}
	fy = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[270])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if b1 == 0 {
		goto a1
	}
	fA = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	x = fA
a2:
	if x != 0 {
		goto a3
	}
	e = b
	f = 0
	g = d
	h = 1198
	goto a
aY:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bV <= bW {
		bX = bW
		goto aZ
	}
	bc = q
	bd = bV
	be = 1197
	goto w
N:
	bc = x
	bd = 0
	be = 1198
	goto w
x:
	e = b
	f = 0
	g = d
	h = 1199
	goto a
y:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	hd = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[270])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if ee == 0 {
		goto a4
	}
	hf = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, c, ed, F)
	a = m.M
	ef = hf
a5:
	eg = 0
	if eg <= ef {
		goto a6
	}
	B = F
	C = eg
	D = 1200
	goto c
h:
	if ad != 0 {
		F = ad
		goto y
	}
	ea = 0
	at = l
	au = ea
	av = ea
	aw = 1200
	goto v
P:
	i = 0
	v = cO
o:
	if a6 != 0 {
		goto a7
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gh = m.G20
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg != gh {
		goto a8
	}
	if cP <= v {
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(gi+v<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cQ < 1073741824 {
		a9 = a7
		cS = cQ
		goto Q
	}
	ba = a7
R:
	j = ba
	ao = v + 1
a9:
	if i == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	gR = m.G31
	if j == gR {
		goto S
	}
	gS = m.G30
	if j == gS {
		goto S
	}
	gT = m.G5
	if j != gT {
		goto ba
	}
S:
	gU = m.G31
	dJ = base.B2i32(j == gU)
bb:
	if dJ == 0 {
		i = j
		v = ao
		goto o
	}
	gV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[271])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dL == 0 {
		goto bc
	}
	gX = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	n = gX
bd:
	if n != 0 {
		goto be
	}
	B = k
	C = j
	D = 1207
	goto c
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 0 {
		goto bg
	}
	cN = cM
bh:
	gf = m.Env.PyLong_FromLong(m, cN+1)
	a = m.M
	ad = gf
	goto h
a0:
	cI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gc = m.G20
	if cI == gc {
		goto bi
	}
	gd = m.G21
	if cI != gd {
		goto bj
	}
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		cK = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ + 1
	cK = 0
bk:
	k = u
	cO = 0
	a6 = cK
	goto P
a1:
	fB = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	x = fB
	goto a2
a3:
	b2 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[250])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[272])))
	fD = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a0, fD)
	a = m.M
	if al == 0 {
		goto bl
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b3 {
		y = al
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b3 + 1
	y = al
T:
	fH = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[273])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if b7 == 0 {
		goto bm
	}
	fJ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, y, b6)
	a = m.M
	J = fJ
bn:
	b8 = 1198
	if J != 0 {
		goto bo
	}
	em = x
	en = 0
	eo = b8
	ep = y
	goto I
bl:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bp
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, b4, fF)
	a = m.M
	if fG == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	b5 = Fn11053(m, a0)
	a = m.M
	if b5 == 0 {
		goto N
	}
	y = b5
	goto T
bm:
	fK = m.Env.PyObject_GetAttr(m, y, b6)
	a = m.M
	J = fK
	goto bn
bo:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	cb = 0
	cc = Fn11310(m, x, J)
	a = m.M
	if !(cb <= cc) {
		cd = 0
		N = x
		ae = J
		af = cd
		ag = cb
		ah = b8
		ai = cd
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	if cc == 0 {
		goto q
	}
	ci = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[250])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[274])))
	fM = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a1, fM)
	a = m.M
	if am == 0 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		z = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cj + 1
	z = am
X:
	fQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[275])))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cn == 0 {
		goto br
	}
	fS = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	A = fS
bs:
	if A != 0 {
		goto bt
	}
	a2 = 0
	O = a2
	P = a2
	Q = a2
	R = 1199
	S = z
	goto f
q:
	fY = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[270])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cD == 0 {
		goto bu
	}
	f0 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	l = f0
bv:
	if l != 0 {
		goto bw
	}
	e = b
	f = 0
	g = d
	h = 1200
	goto a
bq:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bx
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, ck, fO)
	a = m.M
	if fP == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cl = Fn11053(m, a1)
	a = m.M
	if cl == 0 {
		goto x
	}
	z = cl
	goto X
br:
	fT = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	A = fT
	goto bs
bt:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	fU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fV = m.G43
	if fU == fV {
		goto by
	}
	Z = 0
	an = A
	cu = b + 68
	cv = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	aE = Fn11037(m, an, cu, cv)
	a = m.M
	if Z == 0 {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	if aE == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto q
by:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cq {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cq + 1
bA:
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cr + 1
bB:
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	Z = a4
	an = a3
	cu = b + 64
	cv = 2
	goto bz
bu:
	f1 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	l = f1
	goto bv
bw:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f2 = m.G36
	f3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[277])))
	if cE != f2 {
		goto bC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a5&1 == 0 {
		goto bD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		F = aa
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cF + 1
	F = aa
	goto y
bC:
	f9 = m.G35
	if cE != f9 {
		goto bE
	}
	hn = *(*float64)(unsafe.Add(a, uint32(l)+8))
	ga = m.Env.PyFloat_FromDouble(m, base.F64_add(hn, float64(1)))
	a = m.M
	ad = ga
	goto h
bD:
	cG = a5 & 2
	cH = int32(uint32(a5) >> 3)
	if cH == 1 {
		goto bf
	}
	if cH != 2 {
		goto bF
	}
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	hm = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eL = hl<<30 | hm
	if cG != 0 {
		goto bG
	}
	eM = eL
bH:
	f4 = m.Env.PyLong_FromLongLong(m, eM+1)
	a = m.M
	ad = f4
	goto h
bF:
	f5 = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+48))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, l, aa)
	a = m.M
	ad = f8
	goto h
bG:
	eM = 0 - eL
	goto bH
bE:
	gb = m.Env.PyNumber_InPlaceAdd(m, l, aa)
	a = m.M
	ad = gb
	goto h
bj:
	aF = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aF == 0 {
		e = b
		f = 0
		g = d
		h = 1203
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+112))
	if cL != 0 {
		k = aF
		cO = -1
		a6 = cL
		goto P
	}
	B = aF
	C = 0
	D = 1203
	goto c
bg:
	cN = 0 - cM
	goto bh
ab:
	N = w
	ae = n
	af = k
	ag = j
	ah = 1207
	ai = d9
	goto g
bI:
	N = E
	ae = 0
	af = k
	ag = j
	ah = dX
	ai = 0
	goto g
p:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	gm = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[271])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cY == 0 {
		goto bJ
	}
	gp = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	r = gp
bK:
	if r != 0 {
		goto bL
	}
	e = b
	f = i
	g = d
	h = 1209
	goto a
a7:
	cT = m.T0[a6].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cT != 0 {
		j = cT
		ao = v
		goto a9
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto p
	}
	gj = m.G22
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = Fn11083(m, cU, gk)
	a = m.M
	if gl != 0 {
		goto bM
	}
	B = k
	C = i
	D = 1203
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cS + 1
	ba = a9
	goto R
a8:
	if cP <= v {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+16+v<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cR {
		ba = a8
		goto R
	}
	a9 = a8
	cS = cR
	goto Q
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bJ:
	gq = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	r = gq
	goto bK
bL:
	gr = m.G31
	if r == gr {
		goto ad
	}
	gs = m.G30
	if r == gs {
		goto ad
	}
	gt = m.G5
	if r != gt {
		goto bN
	}
ad:
	gu = m.G31
	c0 = base.B2i32(r == gu)
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if c0 != 0 {
		goto bP
	}
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		G = b
		H = i
		I = c3
		goto m
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	G = b
	H = i
	I = c5
	goto m
bN:
	cZ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cZ {
		c0 = cZ
		goto bO
	}
	T = r
	U = i
	V = 1209
	goto d
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
bQ:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, gw, b+64, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aG == 0 {
		e = b
		f = i
		g = d
		h = 1211
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	gx = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[271])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dd == 0 {
		goto bR
	}
	gz = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	s = gz
bS:
	if s != 0 {
		goto bT
	}
	e = b
	f = i
	g = d
	h = 1213
	goto a
bR:
	gA = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	s = gA
	goto bS
bT:
	gB = m.G31
	if s == gB {
		goto ah
	}
	gC = m.G30
	if s == gC {
		goto ah
	}
	gD = m.G5
	if s != gD {
		goto bU
	}
ah:
	gE = m.G31
	df = base.B2i32(s == gE)
bV:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if df == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 1
bW:
	gF = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[279])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dk == 0 {
		goto bX
	}
	gH = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	K = gH
bY:
	dl = 0
	dm = 1214
	if K != 0 {
		goto bZ
	}
	O = 0
	P = dl
	Q = i
	R = dm
	S = c
	goto f
bU:
	de = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= de {
		df = de
		goto bV
	}
	T = s
	U = i
	V = 1213
	goto d
r:
	dD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < dE {
		G = b
		H = i
		I = dD
		goto m
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE + 1
	G = b
	H = i
	I = dF
	goto m
bX:
	gI = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	K = gI
	goto bY
bZ:
	gJ = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[278])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if do == 0 {
		goto b0
	}
	gL = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	ab = gL
b1:
	if ab != 0 {
		goto b2
	}
	O = K
	P = dl
	Q = i
	R = dm
	S = c
	goto f
b0:
	gM = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	ab = gM
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483645), int32(0))
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	if aH == 0 {
		e = b
		f = i
		g = d
		h = 1214
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
b3:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, gQ, b+64, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto an
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aI == 0 {
		e = b
		f = i
		g = d
		h = 1215
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto r
ba:
	dI = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto bb
	}
	B = k
	C = j
	D = 1205
	goto c
bc:
	gY = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	n = gY
	goto bd
be:
	w = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	if w == 0 {
		at = n
		au = k
		av = j
		aw = 1207
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g0 = m.G20
	if gZ != g0 {
		goto b4
	}
	dM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dM <= aJ {
		goto ao
	}
	if aJ <= dM>>1 {
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dN + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(g1+aJ<<2))) = w
s:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto ap
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	g5 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[282])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dW == 0 {
		goto b6
	}
	g7 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	E = g7
b7:
	if E != 0 {
		goto b8
	}
	B = k
	C = j
	D = 1208
	goto c
b4:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bb = 0
	aK = m.Env.PyObject_VectorcallMethod(m, g4, b+64, int32(-2147483646), bb)
	a = m.M
	if aK == bb {
		d9 = bb
		goto ab
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dP {
		goto s
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dQ
	if dQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto s
ao:
	dO = 0
	g2 = m.Env.PyList_Append(m, n, w)
	a = m.M
	if dO <= g2 {
		goto s
	}
	d9 = dO
	goto ab
b6:
	g8 = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	E = g8
	goto b7
b8:
	dX = 1208
	dY = m.Env.PyObject_Size(m, j)
	a = m.M
	if dY == -1 {
		goto ar
	}
	ac = m.Env.PyLong_FromSsize_t(m, dY)
	a = m.M
	if ac == 0 {
		goto ar
	}
	L = Fn11312(m, E, ac)
	a = m.M
	if L != 0 {
		goto b9
	}
	N = E
	ae = ac
	af = k
	ag = j
	ah = dX
	ai = 0
	goto g
ar:
	goto bI
b9:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	g9 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[282])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if d4 == 0 {
		goto ca
	}
	hb = m.T0[d4].(func(*base.Module, int32, int32, int32) int32)(m, c, d3, L)
	a = m.M
	d5 = hb
cb:
	d6 = 0
	if d6 <= d5 {
		goto cc
	}
	O = d6
	P = k
	Q = j
	R = 1208
	S = L
	goto f
ca:
	hc = m.Env.PyObject_SetAttr(m, c, d3, L)
	a = m.M
	d5 = hc
	goto cb
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d7 {
		i = j
		v = ao
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d8
	if d8 != 0 {
		i = j
		v = ao
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = j
	v = ao
	goto o
a4:
	hg = m.Env.PyObject_SetAttr(m, c, ed, F)
	a = m.M
	ef = hg
	goto a5
a6:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto au
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	ej = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ek {
		o = b
		t = ej
		goto b
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	o = b
	t = el
	goto b
}
func Fn11908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eg
	gr = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[285])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 58895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 30796
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ab+124823, b)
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
	Fn11780(m, ee+58781, 206, ee+1262)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 58895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 30796
	gn = m.G10
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, at+124823, b+32)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[286])))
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
	Fn11780(m, dS+58781, e, dS+1262)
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
	en = Fn11882(m, l3, aT, b+80, n, b+64, l2, aa, em+58895, 1)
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
	ei = Fn11882(m, l3, aT, b+80, n, b+64, l2, aa, eh+58895, 1)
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
	Fn11780(m, dZ+58781, C, dZ+1262)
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[287])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[288])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[289])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[287])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[290])))
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eG = m.G17
	if eF == eG {
		u = ad
		goto aY
	}
	bh = Fn11893(m, ad, eE)
	a = m.M
	if bh == 0 {
		e = bg
		goto a
	}
	u = bh
aY:
	bi = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = 31
	bk = *(*int32)(unsafe.Add(a, uint32(u)+16))
	N = Fn11889(m, b+80, 3, eJ+bj, bk<<25>>(uint(bj)%32)+int32(uint32(bk)>>2)&7)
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
	O = Fn11806(m, eL, b+76, -2147483647, bn)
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
	Fn11812(m, O, aE, aE, aE)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[293])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[290])))
	e6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e7 = m.G17
	if e6 == e7 {
		v = af
		goto a2
	}
	bQ = Fn11893(m, af, e5)
	a = m.M
	if bQ == 0 {
		e = bP
		goto a
	}
	v = bQ
a2:
	bR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = Fn11889(m, b+80, 3, fa+22, bS<<25>>31+int32(uint32(bS)>>2)&7)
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
	Q = Fn11806(m, fc, b+76, -2147483647, bV)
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
	Fn11812(m, Q, aF, aF, aF)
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[287])))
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
	Fn11780(m, dR+58781, dO, dR+1262)
	a = m.M
	t = 0
	goto d
a5:
	fw = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[295])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[290])))
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fq = m.G17
	if fp == fq {
		w = ah
		goto bb
	}
	cg = Fn11893(m, ah, fo)
	a = m.M
	if cg == 0 {
		e = cf
		goto a
	}
	w = cg
bb:
	ch = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ft = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = Fn11889(m, b+80, 3, ft+27, ci<<25>>31+int32(uint32(ci)>>2)&7)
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
	S = Fn11806(m, fv, b+76, -2147483647, cl)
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
	Fn11812(m, S, aG, aG, aG)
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
	cu = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[297])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[298])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[299])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[300])))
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
	Fn11780(m, dN+58781, B, dN+1262)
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
	cN = Fn11823(m, aJ)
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
	cS = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[301])))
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
	ai = Fn11806(m, W, cY, cZ, c0)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[289])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[302])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[303])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[304])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[293])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[305])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[306])))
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
func Fn14560(m *base.Module, l0 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[307])))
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
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[307]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[308]))) = al
	ay = 0
	if al != 0 {
		goto U
	}
	b = 1
	c = ay
a:
	g9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[307])))
	if dw == 0 {
		goto V
	}
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[308])))
	if c^1|base.B2i32(hb == 0) != 0 {
		ax = dw
		goto W
	}
	aW = m.G1
	Fn14569(m, aW+65466, b, aW+2579)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[307])))
	if dx == 0 {
		goto d
	}
	ax = dx
W:
	hc = m.G1
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[307]))) = 0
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[307])))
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
	m.Env.PyErr_SetString(m, dF, dD+123537)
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
	a3 = m.Env.PyImport_AddModuleRef(m, a2+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[309]))) = a3
	if a3 == 0 {
		b = 1
		c = ay
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[310]))) = a5
	if a5 == 0 {
		b = 1
		c = ay
		goto a
	}
	a6 = 0
	az = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[307])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[309])))
	dI = m.Env.PyObject_SetAttrString(m, dG, az+106005, dH)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aB + 65471
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aB + 61814
	a8 = e + 48
	dK = m.Env.PyOS_snprintf(m, a8, int32(200), aB+92658, e+a7)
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
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[311]))) = bb
	if bb == 0 {
		b = 1
		c = ba
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+125401, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[312]))) = be
	if be == 0 {
		b = 1
		c = bc
		goto a
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyUnicode_FromStringAndSize(m, bg+125401, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[313]))) = bh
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
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+651728+aE))))
	C = bj
	am = dO | 65280
	o = aE + 1
ac:
	if am&1 == 0 {
		goto ad
	}
	dP = m.G1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+651728+o))))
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
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+651248+aq))))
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
	bm = dR + 651728 + o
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
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+651728+o+2))))
	aG = o + 3
	an = dT
	aH = K<<7&16256 + aF
	goto j
ag:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+90949)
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
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bu+651664+at+52))))
	bv = dY & 511
	bw = m.Env.PyBytes_FromStringAndSize(m, J+aM, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu+1023764+at+600))) = bw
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
	*(*int32)(unsafe.Add(a, uint32(dX+1023764+aq+140))) = as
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+1023764+aP)))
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
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[314]))) = bD
	if bD == 0 {
		b = N
		c = L
		goto a
	}
	d3 = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[315]))) = bE
	if bE == 0 {
		b = N
		c = L
		goto a
	}
	d4 = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[316]))) = bF
	if bF == 0 {
		b = N
		c = L
		goto a
	}
	d5 = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[317]))) = bG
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
	O = m.Env.PyUnicode_FromStringAndSize(m, d6+114226, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[318]))) = bK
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
	bQ = Fn14561(m, 0, bP+911184, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[319]))) = bQ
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[319])))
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
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[318]))) = bN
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[320])))
	if eh == 0 {
		goto aw
	}
	aQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[307])))
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[321])))
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[322])))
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
	en = m.Env.PyDict_GetItemString(m, aR, em+65471)
	a = m.M
	if en != 0 {
		goto ax
	}
	bU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[307])))
	ep = m.Env.PyDict_SetItemString(m, aR, bU+65471, eo)
	a = m.M
	if ep < 0 {
		goto c
	}
ax:
	eq = Fn14562(m)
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
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[323]))) = bW
	if bW == 0 {
		b = 1
		c = bV
		goto a
	}
	et = Fn14563(m)
	a = m.M
	if et < 0 {
		goto c
	}
	eu = Fn14564(m)
	a = m.M
	if eu < 0 {
		goto c
	}
	R = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ez
	d = 1
	D = Fn14565(m, e+48)
	a = m.M
	if D == 0 {
		b = 7
		c = d
		goto a
	}
	bX = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[308])))
	eB = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[329])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[308])))
	eE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[330])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[324])))
	eH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[331])))
	eI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[308])))
	eJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[332])))
	i = Fn14566(m, S+910976, eG, eH, eI, eJ)
	a = m.M
	if i == 0 {
		b = 12
		c = d
		goto a
	}
	eK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	eL = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aS
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b3 + 1
az:
	b4 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[308])))
	eN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[324])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[325])))
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[331])))
	eR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[308])))
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[333])))
	p = Fn14566(m, T+910992, eP, eQ, eR, eS)
	a = m.M
	if p == 0 {
		b = 22
		c = d
		goto a
	}
	eT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	b7 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[308])))
	eV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[325])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[334])))
	eY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[331])))
	eZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[308])))
	e0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[335])))
	q = Fn14566(m, U+911008, eX, eY, eZ, e0)
	a = m.M
	if q == 0 {
		b = 28
		c = d
		goto a
	}
	e1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	ca = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[308])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[334])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[324])))
	j = Fn14567(m, e6)
	a = m.M
	if j == 0 {
		b = V
		c = d
		goto a
	}
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[334])))
	W = Fn14567(m, e8)
	a = m.M
	if W == 0 {
		goto aA
	}
	cd = m.G52
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = W
	au = Fn14568(m, j, e+48|4, -2147483645)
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
	e9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[336])))
	fa = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[331])))
	fb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[308])))
	fc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[337])))
	r = Fn14566(m, X+911024, e9, fa, fb, fc)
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
	fe = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[308])))
	ff = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[336])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[324])))
	k = Fn14567(m, fi)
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[336])))
	Z = Fn14567(m, fm)
	a = m.M
	if Z == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Z
	fn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fn
	av = Fn14568(m, k, e+52, -2147483646)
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
	fo = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[338])))
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[331])))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[308])))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[339])))
	s = Fn14566(m, aa+911040, fo, fp, fq, fr)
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
	ft = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[308])))
	fu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[338])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[324])))
	n = Fn14567(m, fx)
	a = m.M
	if n == 0 {
		b = ab
		c = d
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[338])))
	ac = Fn14567(m, fz)
	a = m.M
	if ac == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fB
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ac
	aw = Fn14568(m, n, e+52, -2147483646)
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
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[341])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[331])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[308])))
	fF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[342])))
	t = Fn14566(m, ad+911056, fC, fD, fE, fF)
	a = m.M
	if t == 0 {
		b = 46
		c = d
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cE = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[308])))
	fI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[341])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[308])))
	fL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[343])))
	fM = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[316])))
	fN = m.Env.PyDict_SetItem(m, fK, fL, fM)
	a = m.M
	if !(0 <= fN) {
		b = 55
		c = d
		goto a
	}
	fO = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[344])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[308])))
	fW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[345])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[346])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[331])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[308])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[347])))
	v = Fn14566(m, ae+911072, fZ, f0, f1, f2)
	a = m.M
	if v == 0 {
		b = 60
		c = d
		goto a
	}
	f3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cM = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[308])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[346])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[348])))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[331])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[308])))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[349])))
	w = Fn14566(m, af+911088, f7, f8, f9, ga)
	a = m.M
	if w == 0 {
		b = 103
		c = d
		goto a
	}
	gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[308])))
	gd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[348])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[350])))
	gg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[331])))
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[308])))
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[351])))
	x = Fn14566(m, ag+911104, gf, gg, gh, gi)
	a = m.M
	if x == 0 {
		b = 106
		c = d
		goto a
	}
	gj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cS = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[308])))
	gl = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[350])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[352])))
	gp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[331])))
	gq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[308])))
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[353])))
	y = Fn14566(m, ah+911120, gn, gp, gq, gr)
	a = m.M
	if y == 0 {
		b = 112
		c = d
		goto a
	}
	gs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cV = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[308])))
	gu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[352])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[308])))
	gx = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[354])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[308])))
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[355])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[308])))
	gD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[356])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[326])))
	gG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[331])))
	gH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[308])))
	gI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[357])))
	z = Fn14566(m, ai+911136, gF, gG, gH, gI)
	a = m.M
	if z == 0 {
		b = 178
		c = d
		goto a
	}
	gJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	c7 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[308])))
	gL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[326])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[327])))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[331])))
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[308])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[358])))
	A = Fn14566(m, aj+911152, gN, gO, gP, gQ)
	a = m.M
	if A == 0 {
		b = 196
		c = d
		goto a
	}
	gR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	da = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[308])))
	gT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[327])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[328])))
	gW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[331])))
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[308])))
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[359])))
	B = Fn14566(m, ak+911168, gV, gW, gX, gY)
	a = m.M
	if B == 0 {
		b = 208
		c = d
		goto a
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	dd = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[308])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[328])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[308])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[360])))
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
	m.Env.PyErr_SetString(m, hg, he+65466)
	a = m.M
	goto d
X:
	dA = 0
	goto Y
}
